package tui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/berkormanli/emir-go/tui"
)

func TestTaskListLifecycleAndSize(t *testing.T) {
	tl := tui.NewTaskList("tasks", tui.TaskListOptions{
		Title:       "Deploy",
		ShowBorder:  true,
		ShowElapsed: true,
		AutoAnimate: true,
		Interval:    20 * time.Millisecond,
		Tasks: []*tui.TaskItem{
			{ID: "build", Title: "Build binary", Subtasks: []*tui.TaskItem{
				{ID: "vet", Title: "go vet"},
			}},
			{ID: "test", Title: "Run tests"},
			{ID: "ship", Title: "Publish release"},
		},
	})
	defer tl.Destroy()
	tl.SetSize(tui.Size{Width: 44, Height: 8})

	tl.StartTask("build", "compiling")
	tl.SucceedTask("vet", "ok")
	tl.SucceedTask("test", "")
	tl.FailTask("ship", "auth error")
	tl.Tick()

	plain := tui.StripANSI(tl.Render())
	if !strings.Contains(plain, "Build binary") || !strings.Contains(plain, "1 failed") {
		t.Fatalf("unexpected TaskList output:\n%s", plain)
	}
	assertFrameSize(t, tl)
}
