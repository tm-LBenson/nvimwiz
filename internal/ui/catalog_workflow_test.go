package ui

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"nvimwiz/internal/catalog"
	"nvimwiz/internal/profile"
)

func (u *workflowUI) category(name string) {
	u.t.Helper()
	u.reach("Category", func(state workflowState) bool { return state.title == "Category" })
	u.key(tcell.KeyHome)
	for _, category := range u.w.cat.Categories {
		if category == name {
			return
		}
		u.key(tcell.KeyRight)
	}
	u.t.Fatalf("missing category %s", name)
}

func (u *workflowUI) item(id string) {
	u.t.Helper()
	u.reach("Features", func(state workflowState) bool { return state.title == "Features" })
	count := u.read().itemCount
	for range count {
		u.key(tcell.KeyUp)
	}
	for range count {
		if u.read().item == id {
			return
		}
		u.key(tcell.KeyDown)
	}
	u.t.Fatalf("missing feature-table item %s", id)
}

func (u *workflowUI) pick(option int) {
	u.t.Helper()
	u.key(tcell.KeyEnter)
	u.page("picker")
	u.key(tcell.KeyHome)
	for index := 0; index < option; index++ {
		u.key(tcell.KeyDown)
	}
	u.key(tcell.KeyEnter)
	u.page("features")
}

func TestEveryCatalogPickerKeyboardWorkflow(t *testing.T) {
	routeWorkflowRequests(t, http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) { http.NotFound(w, request) }))
	u := startWorkflow(t, nil)
	u.click("Start")
	u.click("Next")
	cat := catalog.Get()
	for _, category := range cat.Categories {
		u.category(category)
		ids := []string{}
		for id, feature := range cat.Features {
			if feature.Category == category {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			u.item(id)
			for option, enabled := range []bool{true, false} {
				u.pick(option)
				p, _, err := profile.LoadByName("default", cat)
				if err != nil || p.Features[id] != enabled {
					t.Fatalf("picker did not save %s=%v: %v", id, enabled, err)
				}
			}
		}
		for key, choice := range cat.Choices {
			if choice.Category != category {
				continue
			}
			u.item(key)
			for option, value := range choice.Options {
				u.pick(option)
				p, _, err := profile.LoadByName("default", cat)
				if err != nil || p.Choices[key] != value.ID {
					t.Fatalf("picker did not save %s=%s: %v", key, value.ID, err)
				}
			}
		}
	}
	u.wait("finished status checks", func(state workflowState) bool { return !state.installBusy })
	u.click("Save")
	u.click("Summary")
	u.page("summary")
	if !strings.Contains(u.read().text, "Profile: default") {
		t.Fatal("saved choices did not reach Summary")
	}
}

func TestPresetDropdownKeyboardWorkflow(t *testing.T) {
	u := startWorkflow(t, nil)
	u.click("Start")
	cat := catalog.Get()
	labels := []string{}
	for _, preset := range cat.Presets {
		labels = append(labels, preset.Title)
	}
	sort.Strings(labels)
	for index, label := range labels {
		u.chooseField("Preset", index)
		p, _, err := profile.LoadByName("default", cat)
		if err != nil || cat.Presets[p.Preset].Title != label {
			t.Fatalf("preset dropdown did not select %s: %s %v", label, p.Preset, err)
		}
	}
}

func TestFeaturePickerMouseAndEscapeWorkflow(t *testing.T) {
	u := startWorkflow(t, nil)
	u.click("Start")
	u.click("Next")
	u.item("core.completion")
	u.key(tcell.KeyEnter)
	u.page("picker")
	u.key(tcell.KeyEsc)
	u.page("features")
	var x, y int
	u.app.QueueUpdateDraw(func() {
		row, _ := u.w.featureTable.GetSelection()
		x, y, _ = u.w.featureTable.GetCell(row, featuresActionCol).GetLastPosition()
	})
	u.app.QueueEvent(tcell.NewEventMouse(x+1, y, tcell.Button1, tcell.ModNone))
	u.app.QueueEvent(tcell.NewEventMouse(x+1, y, tcell.ButtonNone, tcell.ModNone))
	u.page("picker")
	u.key(tcell.KeyHome)
	u.key(tcell.KeyEnter)
	if !u.read().p.Features["core.completion"] {
		t.Fatal("mouse-opened picker did not enable the feature")
	}
}
