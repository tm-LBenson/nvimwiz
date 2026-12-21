package ui

import (
	"fmt"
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

func TestKeyboardCanReachSettingsNextAndFeatureSummary(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("NVIMWIZ_BIN_DIR", t.TempDir())
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen)
	screen.SetSize(80, 24)
	w, err := New(app)
	if err != nil {
		t.Fatal(err)
	}
	w.currentCategory = "Core"
	started := make(chan struct{}, 1)
	done := make(chan error, 1)
	app.SetAfterDrawFunc(func(tcell.Screen) {
		select {
		case started <- struct{}{}:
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
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("wizard did not start")
	}
	type state struct{ page, button, focus, text string }
	read := func() state {
		result := make(chan state, 1)
		app.QueueUpdateDraw(func() {
			page, _ := w.pages.GetFrontPage()
			var text strings.Builder
			cells, width, _ := screen.GetContents()
			for i, cell := range cells {
				if len(cell.Runes) > 0 {
					text.WriteRune(cell.Runes[0])
				}
				if (i+1)%width == 0 {
					text.WriteByte('\n')
				}
			}
			current := state{page: page, focus: fmt.Sprintf("%p", app.GetFocus()), text: text.String()}
			if button, ok := app.GetFocus().(*tview.Button); ok {
				current.button = button.GetLabel()
			}
			result <- current
		})
		return <-result
	}
	press := func(key tcell.Key) {
		before := read()
		app.QueueEvent(tcell.NewEventKey(key, 0, tcell.ModNone))
		until := time.Now().Add(time.Second)
		for time.Now().Before(until) {
			current := read()
			if current.focus != before.focus || current.page != before.page {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	press(tcell.KeyEnter)
	if current := read(); current.page != "settings" {
		t.Fatalf("Start did not open settings: %s", current.page)
	}
	if !strings.Contains(read().text, "Next") {
		t.Fatal("Next button is not visible at 80 columns")
	}
	for count := 0; read().button != "Next"; count++ {
		if count > 30 {
			t.Fatal("Tab cannot reach the Settings Next button")
		}
		press(tcell.KeyTab)
	}
	press(tcell.KeyEnter)
	if read().page != "features" {
		t.Fatal("Next did not open features")
	}
	for count := 0; read().button != "Summary"; count++ {
		if count > 20 {
			t.Fatal("Tab cannot reach the Features Summary button")
		}
		press(tcell.KeyTab)
	}
	press(tcell.KeyEnter)
	if read().page != "summary" {
		t.Fatal("Summary did not open")
	}
	for _, manager := range []string{"backups", "profiles_manager"} {
		app.QueueUpdateDraw(func() {
			if manager == "backups" {
				w.gotoPage(manager)
			} else {
				w.openProfilesManager()
			}
		})
		labels := []string{"Restore", "Refresh", "Back"}
		if manager == "profiles_manager" {
			labels = []string{"Set active", "New", "Clone", "Rename", "Delete", "Close"}
		}
		for _, label := range labels {
			for count := 0; read().button != label; count++ {
				if count > 15 {
					t.Fatalf("Tab cannot reach %s in %s", label, manager)
				}
				press(tcell.KeyTab)
			}
			if !strings.Contains(read().text, label) {
				t.Fatalf("%s button is not visible in %s at 80 columns", label, manager)
			}
		}
		press(tcell.KeyEnter)
	}
}
