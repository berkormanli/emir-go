package widgets

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/berkormanli/emir-go/tui"
)

// FileEntry describes a file or directory row in FilePicker.
type FileEntry struct {
	Name  string
	Path  string
	IsDir bool
	Size  int64
}

// FilePickerOptions configures a FilePicker browser.
type FilePickerOptions struct {
	Directory       string
	Entries         []FileEntry
	Loader          func(dir string) ([]FileEntry, error)
	Title           string
	ShowBorder      *bool
	BorderStyle     tui.BorderType
	ShowHidden      bool
	ShowSize        *bool
	DirectoriesOnly bool
	Extensions      []string
	OnSelect        func(FileEntry)
	OnNavigate      func(string)
}

// FilePicker is an embeddable file and directory browser widget.
type FilePicker struct {
	tui.BaseComponent
	options   FilePickerOptions
	dir       string
	entries   []FileEntry
	filtered  []FileEntry
	cursor    int
	scrollOff int
	loadErr   string
	theme     *tui.ThemeManager
}

// NewFilePicker creates a FilePicker. If neither Entries nor Loader is provided,
// it reads from the local filesystem using os.ReadDir.
func NewFilePicker(id string, opts ...FilePickerOptions) *FilePicker {
	var cfg FilePickerOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if cfg.BorderStyle == "" {
		cfg.BorderStyle = tui.BorderRounded
	}
	dir := cfg.Directory
	if dir == "" {
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		} else {
			dir = "."
		}
	}
	fp := &FilePicker{
		BaseComponent: tui.NewBaseComponent(id, tui.Position{}, tui.Size{Width: 50, Height: 14}),
		options:       cfg,
		dir:           dir,
		theme:         tui.DefaultThemeManager(),
	}
	if len(cfg.Entries) > 0 {
		fp.SetEntries(cfg.Entries)
	} else {
		_ = fp.Refresh()
	}
	return fp
}

func (f *FilePicker) Directory() string { return f.dir }

func (f *FilePicker) Entries() []FileEntry { return slices.Clone(f.filtered) }

func (f *FilePicker) SelectedEntry() *FileEntry {
	if f.cursor < 0 || f.cursor >= len(f.filtered) {
		return nil
	}
	e := f.filtered[f.cursor]
	return &e
}

func (f *FilePicker) SetEntries(entries []FileEntry) {
	f.entries = slices.Clone(entries)
	f.loadErr = ""
	f.applyFilter()
	f.MarkDirty()
}

func (f *FilePicker) Navigate(dir string) error {
	f.dir = dir
	err := f.Refresh()
	if err == nil && f.options.OnNavigate != nil {
		f.options.OnNavigate(dir)
	}
	return err
}

func (f *FilePicker) Refresh() error {
	var list []FileEntry
	var err error
	if f.options.Loader != nil {
		list, err = f.options.Loader(f.dir)
	} else {
		dirEntries, readErr := os.ReadDir(f.dir)
		if readErr != nil {
			err = readErr
		} else {
			for _, de := range dirEntries {
				var sz int64
				if info, infoErr := de.Info(); infoErr == nil {
					sz = info.Size()
				}
				list = append(list, FileEntry{
					Name:  de.Name(),
					Path:  filepath.Join(f.dir, de.Name()),
					IsDir: de.IsDir(),
					Size:  sz,
				})
			}
		}
	}
	if err != nil {
		f.loadErr = err.Error()
		f.filtered = nil
		f.MarkDirty()
		return err
	}
	f.entries = list
	f.loadErr = ""
	f.cursor = 0
	f.scrollOff = 0
	f.applyFilter()
	f.MarkDirty()
	return nil
}

func (f *FilePicker) applyFilter() {
	out := make([]FileEntry, 0, len(f.entries))
	for _, e := range f.entries {
		if !f.options.ShowHidden && strings.HasPrefix(e.Name, ".") {
			continue
		}
		if f.options.DirectoriesOnly && !e.IsDir {
			continue
		}
		if !e.IsDir && len(f.options.Extensions) > 0 {
			ext := strings.ToLower(filepath.Ext(e.Name))
			matched := false
			for _, want := range f.options.Extensions {
				w := strings.ToLower(want)
				if !strings.HasPrefix(w, ".") {
					w = "." + w
				}
				if ext == w {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	f.filtered = out
	if f.cursor >= len(f.filtered) {
		f.cursor = max(0, len(f.filtered)-1)
	}
}

func formatBytes(b int64) string {
	switch {
	case b < 1024:
		return fmt.Sprintf("%d B", b)
	case b < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	case b < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", float64(b)/(1024*1024*1024))
	}
}

func (f *FilePicker) hasBorder() bool {
	return boolOpt(f.options.ShowBorder, true) && f.options.BorderStyle != tui.BorderNone
}

func (f *FilePicker) listHeight() int {
	h := f.Size().Height - 1 // path header
	if f.hasBorder() {
		h -= 2
	}
	return max(0, h)
}

func (f *FilePicker) HandleInput(ev tui.InputEvent) bool {
	if ev.Type != tui.EventKey {
		return false
	}
	switch ev.Key {
	case "up", "k":
		if f.cursor > 0 {
			f.cursor--
			f.ensureVisible()
			f.MarkDirty()
		}
		return true
	case "down", "j":
		if f.cursor < len(f.filtered)-1 {
			f.cursor++
			f.ensureVisible()
			f.MarkDirty()
		}
		return true
	case "backspace", "left", "h":
		parent := filepath.Dir(f.dir)
		if parent != f.dir {
			_ = f.Navigate(parent)
			return true
		}
	case "enter", "right", "l":
		if e := f.SelectedEntry(); e != nil {
			if e.IsDir {
				_ = f.Navigate(e.Path)
			} else if ev.Key == "enter" && f.options.OnSelect != nil {
				f.options.OnSelect(*e)
			}
			return true
		}
	}
	return false
}

func (f *FilePicker) ensureVisible() {
	lh := f.listHeight()
	if lh <= 0 {
		return
	}
	if f.cursor < f.scrollOff {
		f.scrollOff = f.cursor
	} else if f.cursor >= f.scrollOff+lh {
		f.scrollOff = f.cursor - lh + 1
	}
}

func (f *FilePicker) Render() string {
	defer f.MarkClean()
	sz := f.Size()
	w, h := sz.Width, sz.Height
	if w <= 0 || h <= 0 {
		return tui.FitFrame(nil, w, h)
	}
	f.ensureVisible()

	caps := f.theme.ColorCapabilities()
	colors := f.theme.CurrentTheme().Colors
	border := f.hasBorder() && w >= 2 && h >= 2
	innerW := w
	if border {
		innerW = w - 2
	}
	lh := f.listHeight()

	var lines []string
	var chars tui.BorderChars
	bStart, bEnd := "", ""
	if border {
		chars = f.theme.EffectiveBorderChars(f.options.BorderStyle)
		if caps > 0 {
			col := colors.Border
			if f.Focused() {
				col = colors.Focus
			}
			bStart = tui.SetForegroundColor(col)
			bEnd = tui.Reset()
		}
		top := chars.TopLeft + strings.Repeat(chars.Horizontal, innerW) + chars.TopRight
		if f.options.Title != "" && innerW >= 2 {
			t := tui.Truncate(" "+f.options.Title+" ", innerW, "")
			tw := tui.VisibleLength(t)
			padL := 1
			if innerW <= tw {
				padL = 0
			}
			padR := max(0, innerW-padL-tw)
			top = chars.TopLeft + strings.Repeat(chars.Horizontal, padL) + t + strings.Repeat(chars.Horizontal, padR) + chars.TopRight
		}
		lines = append(lines, bStart+top+bEnd)
	}

	wrap := func(row string) string {
		fitted := tui.Fit(row, innerW)
		if border {
			return bStart + chars.Vertical + bEnd + fitted + bStart + chars.Vertical + bEnd
		}
		return fitted
	}

	pathLine := tui.Truncate(f.dir, innerW, "…")
	if caps > 0 {
		pathLine = tui.Dim() + pathLine + tui.Reset()
	}
	lines = append(lines, wrap(pathLine))

	showSize := boolOpt(f.options.ShowSize, true)
	for r := 0; r < lh; r++ {
		if f.loadErr != "" && r == 0 {
			lines = append(lines, wrap("Error: "+f.loadErr))
			continue
		}
		idx := f.scrollOff + r
		if idx >= len(f.filtered) {
			lines = append(lines, wrap(""))
			continue
		}
		e := f.filtered[idx]
		name := e.Name
		if e.IsDir {
			name += "/"
		}
		sizeStr := ""
		if showSize && !e.IsDir {
			sizeStr = formatBytes(e.Size)
		}
		avail := max(0, innerW-2-tui.VisibleLength(sizeStr))
		left := "  " + tui.Truncate(name, avail, "…")
		gap := max(0, innerW-tui.VisibleLength(left)-tui.VisibleLength(sizeStr))
		row := left + strings.Repeat(" ", gap) + sizeStr
		if idx == f.cursor && f.Focused() {
			if caps > 0 {
				row = tui.Bold() + tui.SetBackgroundColor(colors.Selection) + tui.SetForegroundColor(colors.SelectionText) + tui.Fit(row, innerW) + tui.Reset()
			} else {
				row = tui.Reverse() + tui.Fit(row, innerW) + tui.Reset()
			}
		} else if e.IsDir && caps > 0 {
			row = tui.Bold() + tui.SetForegroundColor(colors.Info) + tui.Fit(row, innerW) + tui.Reset()
		}
		lines = append(lines, wrap(row))
	}

	if border {
		lines = append(lines, bStart+chars.BottomLeft+strings.Repeat(chars.Horizontal, innerW)+chars.BottomRight+bEnd)
	}
	return tui.FitFrame(lines, w, h)
}
