package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"strings"
	"testing"
	"time"
)

func TestWizardNavigationAndUpdatesScreen(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("NVIMWIZ_BIN_DIR", t.TempDir())
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen)
	screen.SetSize(110, 40)
	w, err := New(app)
	if err != nil {
		t.Fatal(err)
	}
	w.currentCategory = "Core"
	done := make(chan error, 1)
	drawn := make(chan struct{}, 1)
	app.SetAfterDrawFunc(func(tcell.Screen) {
		select {
		case drawn <- struct{}{}:
		default:
		}
	})
	go func() { done <- w.Run() }()
	defer func() {
		app.Stop()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("wizard did not stop")
		}
	}()
	select {
	case <-drawn:
	case <-time.After(5 * time.Second):
		t.Fatal("wizard did not draw")
	}
	checked := make(chan string, 1)
	for _, page := range []string{"settings", "features", "summary", "backups", "updates"} {
		app.QueueUpdateDraw(func() {
			w.gotoPage(page)
			front, _ := w.pages.GetFrontPage()
			checked <- front
		})
		if front := <-checked; front != page {
			t.Fatalf("could not open %s: %s", page, front)
		}
	}
	app.QueueUpdateDraw(func() {
		cells, width, _ := screen.GetContents()
		var out strings.Builder
		for i, cell := range cells {
			if len(cell.Runes) > 0 {
				out.WriteRune(cell.Runes[0])
			}
			if (i+1)%width == 0 {
				out.WriteByte('\n')
			}
		}
		checked <- out.String()
	})
	if text := <-checked; !strings.Contains(text, "Check for updates") {
		t.Fatal("update controls were not visible")
	}
}

func TestApplyFinishesAndShowsNextSteps(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("NVIMWIZ_BIN_DIR", t.TempDir())
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen)
	screen.SetSize(110, 40)
	w, err := New(app)
	if err != nil {
		t.Fatal(err)
	}
	w.currentCategory = "Core"
	for id := range w.cat.Features {
		w.p.Features[id] = false
	}
	w.p.Features["config.write"] = true
	ready := make(chan struct{}, 1)
	finished := make(chan struct{}, 1)
	done := make(chan error, 1)
	app.SetAfterDrawFunc(func(tcell.Screen) {
		select {
		case ready <- struct{}{}:
		default:
		}
		if w.logView != nil && strings.Contains(w.logView.GetText(true), "Done in") {
			select {
			case finished <- struct{}{}:
			default:
			}
		}
	})
	go func() { done <- w.Run() }()
	defer func() {
		app.Stop()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("wizard did not stop")
		}
	}()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("wizard did not start")
	}
	app.QueueUpdateDraw(func() { w.gotoPage("apply"); w.startApply() })
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("apply stalled")
	}
}
