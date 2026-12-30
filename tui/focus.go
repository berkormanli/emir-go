package tui

// FocusManager tracks keyboard focus and routes key, paste, and mouse events
// across top-level components and nested layout Containers.
type FocusManager struct {
	components    []Component
	focused       Component
	onFocusChange func(Component)
}

// NewFocusManager creates an empty FocusManager.
func NewFocusManager() *FocusManager {
	return &FocusManager{}
}

// SetComponents replaces the managed component list (in draw order; later
// components render on top).
func (fm *FocusManager) SetComponents(components []Component) {
	fm.components = components
	if fm.focused != nil && !containsComponent(collectAllComponents(components), fm.focused) {
		fm.focused = nil
	}
}

// SetOnFocusChange registers a callback invoked whenever focus moves.
func (fm *FocusManager) SetOnFocusChange(cb func(Component)) {
	fm.onFocusChange = cb
}

// Focused returns the currently focused component, syncing with any direct
// Focus/Blur calls made on components.
func (fm *FocusManager) Focused() Component {
	all := collectAllComponents(fm.components)
	if fm.focused != nil && !fm.focused.Focused() {
		fm.focused = nil
		for _, c := range all {
			if c.Focused() {
				fm.focused = c
				break
			}
		}
	}
	if fm.focused == nil {
		for _, c := range all {
			if c.Focused() && c.Visible() {
				fm.focused = c
				break
			}
		}
	}
	return fm.focused
}

// FocusableComponents returns all visible focusable components in traversal order.
func (fm *FocusManager) FocusableComponents() []Component {
	return collectFocusableComponents(fm.components)
}

// Focus moves focus to component (or clears focus when nil).
func (fm *FocusManager) Focus(component Component) {
	current := fm.Focused()
	if current == component {
		if component != nil && !component.Focused() {
			component.Focus()
		}
		return
	}
	if current != nil {
		current.Blur()
	}
	fm.focused = component
	if component != nil {
		component.Focus()
	}
	if fm.onFocusChange != nil {
		fm.onFocusChange(component)
	}
}

// FocusByID focuses the component matching id. Returns false if not found.
func (fm *FocusManager) FocusByID(id string) bool {
	for _, c := range collectAllComponents(fm.components) {
		if c.ID() == id {
			fm.Focus(c)
			return true
		}
	}
	return false
}

// FocusFirst focuses the first focusable component if nothing has focus yet.
func (fm *FocusManager) FocusFirst() Component {
	if current := fm.Focused(); current != nil {
		return current
	}
	list := fm.FocusableComponents()
	if len(list) == 0 {
		return nil
	}
	fm.Focus(list[0])
	return list[0]
}

// FocusNext moves focus forward (wrapping around).
func (fm *FocusManager) FocusNext() Component {
	return fm.moveFocus(1)
}

// FocusPrevious moves focus backward (wrapping around).
func (fm *FocusManager) FocusPrevious() Component {
	return fm.moveFocus(-1)
}

func (fm *FocusManager) moveFocus(step int) Component {
	list := fm.FocusableComponents()
	if len(list) == 0 {
		return nil
	}
	current := fm.Focused()
	idx := -1
	for i, c := range list {
		if c == current {
			idx = i
			break
		}
	}
	var nextIdx int
	if idx == -1 {
		if step > 0 {
			nextIdx = 0
		} else {
			nextIdx = len(list) - 1
		}
	} else {
		nextIdx = (idx + step + len(list)) % len(list)
	}
	next := list[nextIdx]
	fm.Focus(next)
	return next
}

// ComponentAt returns the topmost visible component at screen coordinate (x, y).
func (fm *FocusManager) ComponentAt(x, y int) Component {
	return findComponentAt(fm.components, x, y, 0, 0)
}

// HandleInput routes an InputEvent to the appropriate component. Returns true
// if a component handled the event or focus moved on Tab/Shift+Tab.
func (fm *FocusManager) HandleInput(event InputEvent) bool {
	if event.Type == EventMouse {
		return fm.handleMouse(event)
	}

	focused := fm.Focused()
	if focused != nil && focused.Visible() {
		if focused.HandleInput(event) {
			return true
		}
	} else {
		for _, c := range fm.components {
			if c.Visible() && c.HandleInput(event) {
				return true
			}
		}
	}

	if event.Type == EventKey && event.Key == "tab" && !event.Ctrl && !event.Alt {
		list := fm.FocusableComponents()
		if len(list) > 1 || (len(list) == 1 && list[0] != focused) {
			if event.Shift {
				fm.FocusPrevious()
			} else {
				fm.FocusNext()
			}
			return true
		}
	}
	return false
}

func (fm *FocusManager) handleMouse(event InputEvent) bool {
	mouse := event.Mouse
	if mouse == nil {
		return false
	}

	focused := fm.Focused()
	if (mouse.Action == MouseDrag || mouse.Action == MouseRelease) && focused != nil && focused.Visible() {
		if focused.HandleInput(event) {
			return true
		}
	}

	target := fm.ComponentAt(mouse.X, mouse.Y)
	if target == nil {
		return false
	}
	if mouse.Action == MousePress && target.Focusable() && target != focused {
		fm.Focus(target)
	}
	return target.HandleInput(event)
}

func collectAllComponents(list []Component) []Component {
	out := make([]Component, 0, len(list))
	for _, c := range list {
		out = append(out, c)
		if container, ok := c.(Container); ok {
			out = append(out, collectAllComponents(container.Children())...)
		}
	}
	return out
}

func collectFocusableComponents(list []Component) []Component {
	var out []Component
	for _, c := range list {
		if !c.Visible() {
			continue
		}
		if container, ok := c.(Container); ok {
			nested := collectFocusableComponents(container.Children())
			if len(nested) > 0 {
				out = append(out, nested...)
				continue
			}
		}
		if c.Focusable() {
			out = append(out, c)
		}
	}
	return out
}

func findComponentAt(list []Component, x, y, offsetX, offsetY int) Component {
	for i := len(list) - 1; i >= 0; i-- {
		c := list[i]
		if !c.Visible() {
			continue
		}
		pos := c.Position()
		size := c.Size()
		absX := offsetX + pos.X
		absY := offsetY + pos.Y
		if x >= absX && x < absX+size.Width && y >= absY && y < absY+size.Height {
			if container, ok := c.(Container); ok {
				var margin Position
				if mp, ok := c.(MarginProvider); ok {
					margin = mp.MarginOffset()
				}
				if child := findComponentAt(container.Children(), x, y, absX+margin.X, absY+margin.Y); child != nil {
					return child
				}
			}
			return c
		}
	}
	return nil
}

func containsComponent(list []Component, target Component) bool {
	for _, c := range list {
		if c == target {
			return true
		}
	}
	return false
}
