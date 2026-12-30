package tui

import "math"

// FlexItem configures a child inside a Flex container.
type FlexItem struct {
	Component  Component
	FlexGrow   float64
	FlexShrink float64
	// FlexBasis sets the initial main-axis size in cells (<= 0 uses natural size).
	FlexBasis int
	// FlexBasisPct sets the initial main-axis size as a percentage (0..100).
	FlexBasisPct float64
	AlignSelf    AlignItems
	MinSize      int
	MaxSize      int // 0 means unbounded
}

// FlexOptions configures a Flex container.
type FlexOptions struct {
	BoxOptions
	Direction      FlexDirection
	JustifyContent JustifyContent
	AlignItems     AlignItems
	FlexWrap       FlexWrap
	Gap            int
	RowGap         int
	ColumnGap      int
}

// Flex lays out child components along a horizontal or vertical axis with
// grow/shrink, alignment, justification, and gap support.
type Flex struct {
	*Box
	flexOptions  FlexOptions
	items        []FlexItem
	naturalSizes map[Component]Size
}

// NewFlex creates a Flex container.
func NewFlex(id string, opts ...FlexOptions) *Flex {
	var cfg FlexOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.Direction == "" {
		cfg.Direction = FlexRow
	}
	if cfg.JustifyContent == "" {
		cfg.JustifyContent = JustifyStart
	}
	if cfg.AlignItems == "" {
		cfg.AlignItems = AlignItemsStretch
	}
	if cfg.FlexWrap == "" {
		cfg.FlexWrap = FlexNoWrap
	}
	f := &Flex{
		Box:          NewBox(id, cfg.BoxOptions),
		flexOptions:  cfg,
		naturalSizes: make(map[Component]Size),
	}
	f.layoutFn = f.UpdateLayout
	return f
}

// AddFlexItem registers a FlexItem and re-computes layout.
func (f *Flex) AddFlexItem(item FlexItem) {
	if item.Component == nil {
		return
	}
	f.items = append(f.items, item)
	f.naturalSizes[item.Component] = item.Component.Size()
	f.children = append(f.children, item.Component)
	f.runLayout()
	f.MarkDirty()
}

// RemoveFlexItem removes the FlexItem matching id.
func (f *Flex) RemoveFlexItem(id string) bool {
	for i, item := range f.items {
		if item.Component.ID() == id {
			delete(f.naturalSizes, item.Component)
			f.items = append(f.items[:i], f.items[i+1:]...)
			return f.RemoveChild(id)
		}
	}
	return false
}

// FlexItems returns a copy of the registered flex items.
func (f *Flex) FlexItems() []FlexItem {
	out := make([]FlexItem, len(f.items))
	copy(out, f.items)
	return out
}

func (f *Flex) baseSize(item FlexItem, isRow bool, mainAvail int) int {
	if item.FlexBasis > 0 {
		return item.FlexBasis
	}
	if item.FlexBasisPct > 0 {
		return int(math.Floor(float64(mainAvail) * item.FlexBasisPct / 100.0))
	}
	nat, ok := f.naturalSizes[item.Component]
	if !ok {
		nat = item.Component.Size()
	}
	if isRow {
		return nat.Width
	}
	return nat.Height
}

func clampFlexSize(item FlexItem, v int) int {
	if v < item.MinSize {
		v = item.MinSize
	}
	if item.MaxSize > 0 && v > item.MaxSize {
		v = item.MaxSize
	}
	if v < 0 {
		v = 0
	}
	return v
}

// UpdateLayout recomputes child positions and sizes according to FlexOptions.
func (f *Flex) UpdateLayout() {
	n := len(f.items)
	if n == 0 {
		return
	}

	cs := f.computeContentArea()
	bi := f.borderInset()
	p := f.options.Padding
	originX := bi + p.Left
	originY := bi + p.Top

	isRow := f.flexOptions.Direction == FlexRow || f.flexOptions.Direction == FlexRowReverse
	isReverse := f.flexOptions.Direction == FlexRowReverse || f.flexOptions.Direction == FlexColumnReverse

	gap := f.flexOptions.Gap
	if isRow && f.flexOptions.ColumnGap > 0 {
		gap = f.flexOptions.ColumnGap
	} else if !isRow && f.flexOptions.RowGap > 0 {
		gap = f.flexOptions.RowGap
	}

	mainAvail := cs.Width
	crossAvail := cs.Height
	if !isRow {
		mainAvail = cs.Height
		crossAvail = cs.Width
	}

	// Build visible list in order.
	visible := make([]FlexItem, 0, n)
	for _, it := range f.items {
		if it.Component.Visible() {
			visible = append(visible, it)
		}
	}
	if len(visible) == 0 {
		return
	}
	if isReverse {
		for i, j := 0, len(visible)-1; i < j; i, j = i+1, j-1 {
			visible[i], visible[j] = visible[j], visible[i]
		}
	}

	totalGaps := gap * max(0, len(visible)-1)
	sizes := make([]int, len(visible))
	used := 0
	totalGrow := 0.0
	totalShrink := 0.0
	for i, it := range visible {
		base := clampFlexSize(it, f.baseSize(it, isRow, mainAvail))
		sizes[i] = base
		used += base
		totalGrow += it.FlexGrow
		totalShrink += it.FlexShrink
	}

	freeSpace := mainAvail - totalGaps - used
	if freeSpace > 0 && totalGrow > 0 {
		distributed := 0
		lastGrow := -1
		for i, it := range visible {
			if it.FlexGrow > 0 {
				add := int(math.Floor(float64(freeSpace) * (it.FlexGrow / totalGrow)))
				sizes[i] = clampFlexSize(it, sizes[i]+add)
				distributed += add
				lastGrow = i
			}
		}
		if rem := freeSpace - distributed; rem > 0 && lastGrow >= 0 {
			sizes[lastGrow] = clampFlexSize(visible[lastGrow], sizes[lastGrow]+rem)
		}
	} else if freeSpace < 0 && totalShrink > 0 {
		deficit := -freeSpace
		for i, it := range visible {
			if it.FlexShrink > 0 {
				sub := int(math.Round(float64(deficit) * (it.FlexShrink / totalShrink)))
				sizes[i] = clampFlexSize(it, sizes[i]-sub)
			}
		}
	}

	finalUsed := totalGaps
	for _, s := range sizes {
		finalUsed += s
	}
	leftover := max(0, mainAvail-finalUsed)

	offset := 0
	between := gap
	switch f.flexOptions.JustifyContent {
	case JustifyCenter:
		offset = leftover / 2
	case JustifyEnd:
		offset = leftover
	case JustifySpaceBetween:
		if len(visible) > 1 {
			between = gap + leftover/(len(visible)-1)
		}
	case JustifySpaceAround:
		per := leftover / len(visible)
		offset = per / 2
		between = gap + per
	case JustifySpaceEvenly:
		per := leftover / (len(visible) + 1)
		offset = per
		between = gap + per
	}

	cursor := offset
	for i, it := range visible {
		align := f.flexOptions.AlignItems
		if it.AlignSelf != "" && it.AlignSelf != AlignItemsAuto {
			align = it.AlignSelf
		}

		nat, ok := f.naturalSizes[it.Component]
		if !ok {
			nat = it.Component.Size()
		}
		crossSize := nat.Height
		if !isRow {
			crossSize = nat.Width
		}
		crossPos := 0
		switch align {
		case AlignItemsStretch:
			crossSize = crossAvail
		case AlignItemsCenter:
			crossPos = max(0, (crossAvail-crossSize)/2)
		case AlignItemsEnd:
			crossPos = max(0, crossAvail-crossSize)
		}

		if isRow {
			it.Component.SetSize(Size{Width: sizes[i], Height: crossSize})
			it.Component.SetPosition(Position{X: originX + cursor, Y: originY + crossPos})
		} else {
			it.Component.SetSize(Size{Width: crossSize, Height: sizes[i]})
			it.Component.SetPosition(Position{X: originX + crossPos, Y: originY + cursor})
		}
		cursor += sizes[i] + between
	}
}
