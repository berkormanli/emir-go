package tui

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// TaskStatus identifies a task's current lifecycle state.
type TaskStatus string

const (
	TaskPending TaskStatus = "pending"
	TaskRunning TaskStatus = "running"
	TaskSuccess TaskStatus = "success"
	TaskError   TaskStatus = "error"
	TaskSkipped TaskStatus = "skipped"
)

// TaskItem describes a single task (optionally with nested subtasks).
type TaskItem struct {
	ID         string
	Title      string
	Status     TaskStatus
	Detail     string
	StartedAt  time.Time
	FinishedAt time.Time
	Subtasks   []*TaskItem
}

// TaskListOptions configures a TaskList component.
type TaskListOptions struct {
	Tasks        []*TaskItem
	Title        string
	ShowBorder   bool
	ShowElapsed  bool
	ShowSummary  *bool
	SpinnerStyle SpinnerStyle
	Interval     time.Duration
	AutoAnimate  bool
	OnTick       func()
}

type flatTask struct {
	task  *TaskItem
	depth int
}

// TaskList is a race-safe multi-step checklist supporting nested subtasks,
// elapsed timings, summary counts, and animated running spinners. Call Destroy
// to stop its background animation ticker if started.
type TaskList struct {
	BaseComponent
	mu           sync.Mutex
	tasks        []*TaskItem
	title        string
	showBorder   bool
	showElapsed  bool
	showSummary  bool
	spinnerStyle SpinnerStyle
	interval     time.Duration
	frameIndex   int
	stopCh       chan struct{}
	onTick       func()
	theme        *ThemeManager
}

// NewTaskList creates a TaskList component.
func NewTaskList(id string, opts ...TaskListOptions) *TaskList {
	var cfg TaskListOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.SpinnerStyle == "" {
		cfg.SpinnerStyle = SpinnerDots
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 80 * time.Millisecond
	}
	if cfg.Interval < 16*time.Millisecond {
		cfg.Interval = 16 * time.Millisecond
	}
	tl := &TaskList{
		BaseComponent: NewBaseComponent(id, Position{}, Size{Width: 50, Height: max(6, len(cfg.Tasks)+4)}),
		tasks:         slices.Clone(cfg.Tasks),
		title:         cfg.Title,
		showBorder:    cfg.ShowBorder,
		showElapsed:   cfg.ShowElapsed,
		showSummary:   boolOr(cfg.ShowSummary, true),
		spinnerStyle:  cfg.SpinnerStyle,
		interval:      cfg.Interval,
		onTick:        cfg.OnTick,
		theme:         DefaultThemeManager(),
	}
	tl.SetFocusable(false)
	for _, t := range tl.tasks {
		if t.Status == "" {
			t.Status = TaskPending
		}
	}
	if cfg.AutoAnimate {
		tl.startTickerLocked()
	}
	return tl
}

func (tl *TaskList) findLocked(tasks []*TaskItem, id string) *TaskItem {
	for _, t := range tasks {
		if t.ID == id {
			return t
		}
		if found := tl.findLocked(t.Subtasks, id); found != nil {
			return found
		}
	}
	return nil
}

func (tl *TaskList) startTickerLocked() {
	if tl.stopCh != nil {
		return
	}
	stopCh := make(chan struct{})
	tl.stopCh = stopCh
	interval := tl.interval
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				tl.Tick()
			}
		}
	}()
}

func (tl *TaskList) stopTickerLocked() {
	if tl.stopCh != nil {
		close(tl.stopCh)
		tl.stopCh = nil
	}
}

func (tl *TaskList) AddTask(task *TaskItem) {
	if task == nil {
		return
	}
	if task.Status == "" {
		task.Status = TaskPending
	}
	tl.mu.Lock()
	tl.tasks = append(tl.tasks, task)
	tl.dirty = true
	tl.mu.Unlock()
}

func (tl *TaskList) SetStatus(id string, status TaskStatus, detail string) bool {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	t := tl.findLocked(tl.tasks, id)
	if t == nil {
		return false
	}
	t.Status = status
	if detail != "" {
		t.Detail = detail
	}
	switch status {
	case TaskRunning:
		if t.StartedAt.IsZero() {
			t.StartedAt = time.Now()
		}
		t.FinishedAt = time.Time{}
	case TaskSuccess, TaskError, TaskSkipped:
		if t.StartedAt.IsZero() {
			t.StartedAt = time.Now()
		}
		t.FinishedAt = time.Now()
	}
	tl.dirty = true
	return true
}

func (tl *TaskList) StartTask(id, detail string) bool   { return tl.SetStatus(id, TaskRunning, detail) }
func (tl *TaskList) SucceedTask(id, detail string) bool { return tl.SetStatus(id, TaskSuccess, detail) }
func (tl *TaskList) FailTask(id, detail string) bool    { return tl.SetStatus(id, TaskError, detail) }
func (tl *TaskList) SkipTask(id, detail string) bool    { return tl.SetStatus(id, TaskSkipped, detail) }

func (tl *TaskList) Tasks() []*TaskItem {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return slices.Clone(tl.tasks)
}

func (tl *TaskList) Tick() {
	tl.mu.Lock()
	tl.frameIndex++
	tl.dirty = true
	cb := tl.onTick
	tl.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (tl *TaskList) Destroy() {
	tl.mu.Lock()
	tl.stopTickerLocked()
	tl.mu.Unlock()
	tl.BaseComponent.Destroy()
}

func (tl *TaskList) IsDirty() bool {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return tl.dirty
}

func flattenTaskItems(tasks []*TaskItem, depth int) []flatTask {
	var out []flatTask
	for _, t := range tasks {
		out = append(out, flatTask{task: t, depth: depth})
		if len(t.Subtasks) > 0 {
			out = append(out, flattenTaskItems(t.Subtasks, depth+1)...)
		}
	}
	return out
}

func (tl *TaskList) Render() string {
	tl.mu.Lock()
	flat := flattenTaskItems(tl.tasks, 0)
	// Snapshot task fields while holding the lock.
	type snap struct {
		title      string
		status     TaskStatus
		detail     string
		depth      int
		startedAt  time.Time
		finishedAt time.Time
	}
	snaps := make([]snap, len(flat))
	for i, ft := range flat {
		snaps[i] = snap{
			title:      ft.task.Title,
			status:     ft.task.Status,
			detail:     ft.task.Detail,
			depth:      ft.depth,
			startedAt:  ft.task.StartedAt,
			finishedAt: ft.task.FinishedAt,
		}
	}
	frameIdx := tl.frameIndex
	style := tl.spinnerStyle
	showElapsed := tl.showElapsed
	showSummary := tl.showSummary
	showBorder := tl.showBorder
	title := tl.title
	w, h := tl.size.Width, tl.size.Height
	tl.dirty = false
	tl.mu.Unlock()

	if w <= 0 || h <= 0 {
		return FitFrame(nil, w, h)
	}

	caps := tl.theme.ColorCapabilities()
	colors := tl.theme.CurrentTheme().Colors
	uni := tl.theme.UnicodeEnabled()
	frames := SpinnerFrames[style]
	if !uni || len(frames) == 0 {
		frames = SpinnerFrames[SpinnerLine]
	}

	border := showBorder && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}

	var body []string
	var done, failed, skipped, running int
	for _, s := range snaps {
		var icon string
		col := colors.TextSecondary
		switch s.status {
		case TaskRunning:
			icon = frames[frameIdx%len(frames)]
			col = colors.Primary
			running++
		case TaskSuccess:
			icon = "✔"
			if !uni {
				icon = "+"
			}
			col = colors.Success
			done++
		case TaskError:
			icon = "✖"
			if !uni {
				icon = "x"
			}
			col = colors.Error
			failed++
		case TaskSkipped:
			icon = "⊘"
			if !uni {
				icon = "-"
			}
			col = colors.Warning
			skipped++
		default:
			icon = "○"
			if !uni {
				icon = "."
			}
		}
		if caps > 0 {
			icon = SetForegroundColor(col) + icon + Reset()
		}
		line := strings.Repeat("  ", s.depth) + icon + " " + s.title
		if s.detail != "" {
			det := " — " + s.detail
			if caps > 0 {
				det = Dim() + det + Reset()
			}
			line += det
		}
		if showElapsed && !s.startedAt.IsZero() {
			end := s.finishedAt
			if end.IsZero() {
				end = time.Now()
			}
			el := " (" + FormatElapsed(end.Sub(s.startedAt)) + ")"
			if caps > 0 {
				el = Dim() + el + Reset()
			}
			line += el
		}
		body = append(body, Fit(line, innerW))
	}

	if showSummary && len(snaps) > 0 {
		summary := fmt.Sprintf("%d/%d done", done, len(snaps))
		if running > 0 {
			summary += fmt.Sprintf(", %d running", running)
		}
		if failed > 0 {
			summary += fmt.Sprintf(", %d failed", failed)
		}
		if skipped > 0 {
			summary += fmt.Sprintf(", %d skipped", skipped)
		}
		if caps > 0 {
			summary = Dim() + summary + Reset()
		}
		body = append(body, Fit(summary, innerW))
	}

	var lines []string
	if border {
		chars := tl.theme.EffectiveBorderChars(BorderSingle)
		bStart, bEnd := "", ""
		if caps > 0 {
			bStart = SetForegroundColor(colors.Border)
			bEnd = Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if title != "" && innerW >= 2 {
			t := Truncate(" "+title+" ", innerW, "")
			tw := VisibleLength(t)
			padL := 1
			if innerW <= tw {
				padL = 0
			}
			padR := max(0, innerW-padL-tw)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
		for r := 0; r < h-2; r++ {
			row := strings.Repeat(" ", innerW)
			if r < len(body) {
				row = body[r]
			}
			lines = append(lines, bStart+chars.Vertical+bEnd+row+bStart+chars.Vertical+bEnd)
		}
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	} else {
		lines = body
	}

	return FitFrame(lines, w, h)
}
