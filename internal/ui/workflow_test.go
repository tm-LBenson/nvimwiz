package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"nvimwiz/internal/catalog"
	"nvimwiz/internal/nvimcfg"
	"nvimwiz/internal/profile"
)

type workflowUI struct {
	t      *testing.T
	app    *tview.Application
	w      *Wizard
	screen tcell.SimulationScreen
	keys   chan struct{}
	root   string
}

type workflowState struct {
	page, text, button, field, title, item string
	p                                      profile.Profile
	log                                    string
	installBusy                            bool
	itemCount                              int
}

func startWorkflow(t *testing.T, configure func(*profile.Profile)) *workflowUI {
	t.Helper()
	root := t.TempDir()
	for key, dir := range map[string]string{"XDG_CONFIG_HOME": "config", "XDG_DATA_HOME": "data", "XDG_CACHE_HOME": "cache", "XDG_STATE_HOME": "state", "NVIMWIZ_BIN_DIR": "bin"} {
		t.Setenv(key, filepath.Join(root, dir))
	}
	t.Setenv("PATH", os.Getenv("PATH"))
	p := profile.Default(catalog.Get())
	for id := range p.Features {
		p.Features[id] = false
	}
	p.Features["config.write"] = true
	p.Choices["ui.theme"] = "none"
	p.Choices["ui.explorer"] = "none"
	p.Choices["ui.statusline"] = "none"
	if configure != nil {
		configure(&p)
	}
	if err := profile.SaveAs("default", p); err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen)
	screen.SetSize(80, 24)
	w, err := New(app)
	if err != nil {
		t.Fatal(err)
	}
	w.currentCategory = "Core"
	u := &workflowUI{t: t, app: app, w: w, screen: screen, keys: make(chan struct{}, 1), root: root}
	ready := make(chan struct{}, 1)
	app.SetAfterDrawFunc(func(tcell.Screen) {
		select {
		case ready <- struct{}{}:
		default:
		}
	})
	done := make(chan error, 1)
	go func() { done <- w.Run() }()
	t.Cleanup(func() {
		app.Stop()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("wizard did not stop")
		}
	})
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("wizard did not draw")
	}
	app.QueueUpdateDraw(func() {
		capture := app.GetInputCapture()
		app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			defer func() { u.keys <- struct{}{} }()
			return capture(event)
		})
	})
	return u
}

func (u *workflowUI) read() workflowState {
	u.t.Helper()
	var state workflowState
	u.app.QueueUpdateDraw(func() {
		state.page, _ = u.w.pages.GetFrontPage()
		cells, width, _ := u.screen.GetContents()
		var text strings.Builder
		for index, cell := range cells {
			if len(cell.Runes) > 0 {
				text.WriteRune(cell.Runes[0])
			}
			if (index+1)%width == 0 {
				text.WriteByte('\n')
			}
		}
		state.text = text.String()
		focus := u.app.GetFocus()
		if button, ok := focus.(*tview.Button); ok {
			state.button = button.GetLabel()
		}
		if field, ok := focus.(tview.FormItem); ok {
			state.field = strings.TrimLeft(field.GetLabel(), " >")
		}
		if box, ok := focus.(interface{ GetTitle() string }); ok {
			state.title = box.GetTitle()
		}
		if table, ok := focus.(*tview.Table); ok && table == u.w.featureTable {
			row, _ := table.GetSelection()
			if item, ok := u.w.itemAtRow(row); ok {
				state.item = item.ID
			}
		}
		state.p = u.w.p
		state.installBusy = u.w.installStatusRunning
		state.itemCount = len(u.w.rowItems)
		if u.w.logView != nil {
			state.log = u.w.logView.GetText(true)
		}
	})
	return state
}

func (u *workflowUI) key(key tcell.Key, char ...rune) {
	u.t.Helper()
	var r rune
	if len(char) > 0 {
		r = char[0]
	}
	u.app.QueueEvent(tcell.NewEventKey(key, r, tcell.ModNone))
	select {
	case <-u.keys:
	case <-time.After(5 * time.Second):
		u.t.Fatal("wizard did not process a key")
	}
	u.app.QueueUpdateDraw(func() {})
}

func (u *workflowUI) reach(description string, match func(workflowState) bool) {
	u.t.Helper()
	for count := 0; count < 60; count++ {
		if match(u.read()) {
			return
		}
		u.key(tcell.KeyTab)
	}
	u.t.Fatalf("keyboard cannot reach %s\n%s", description, u.read().text)
}

func (u *workflowUI) click(label string) {
	u.t.Helper()
	u.reach(label, func(state workflowState) bool { return state.button == label })
	u.key(tcell.KeyEnter)
}

func (u *workflowUI) wait(description string, match func(workflowState) bool) {
	u.t.Helper()
	until := time.Now().Add(15 * time.Second)
	for time.Now().Before(until) {
		if match(u.read()) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	u.t.Fatalf("timed out waiting for %s\n%s", description, u.read().text)
}

func (u *workflowUI) page(name string) {
	u.t.Helper()
	u.wait("page "+name, func(state workflowState) bool { return state.page == name })
}

func (u *workflowUI) fill(value string) {
	u.t.Helper()
	u.key(tcell.KeyEnd)
	u.key(tcell.KeyCtrlU)
	for _, char := range value {
		u.key(tcell.KeyRune, char)
	}
}

func (u *workflowUI) chooseField(label string, option int) {
	u.t.Helper()
	u.reach(label, func(state workflowState) bool { return state.field == label })
	u.key(tcell.KeyEnter)
	u.key(tcell.KeyHome)
	for index := 0; index < option; index++ {
		u.key(tcell.KeyDown)
	}
	u.key(tcell.KeyEnter)
}

func (u *workflowUI) prompt(value string) {
	u.t.Helper()
	u.page("profiles_manager_prompt")
	u.fill(value)
	u.click("OK")
}

func (u *workflowUI) selectProfile(name string) {
	u.t.Helper()
	u.reach("profile list", func(state workflowState) bool { return state.title == "Profiles" })
	u.key(tcell.KeyHome)
	for count := 0; count < 20; count++ {
		var selected string
		u.app.QueueUpdateDraw(func() {
			list := u.app.GetFocus().(*tview.List)
			selected, _ = list.GetItemText(list.GetCurrentItem())
		})
		if strings.Fields(selected)[0] == name {
			return
		}
		u.key(tcell.KeyDown)
	}
	u.t.Fatalf("profile %s is not in the list", name)
}

func (u *workflowUI) apply() {
	u.t.Helper()
	u.click("Next")
	u.page("features")
	u.click("Summary")
	u.page("summary")
	u.click("Apply")
}

func (u *workflowUI) file(path string) string {
	u.t.Helper()
	data, err := os.ReadFile(filepath.Join(u.root, path))
	if err != nil {
		u.t.Fatal(err)
	}
	return string(data)
}

func TestProfileManagerKeyboardLifecycle(t *testing.T) {
	u := startWorkflow(t, nil)
	u.click("Start")
	u.click("Profiles")
	u.page("profiles_manager")
	u.click("New")
	u.prompt("")
	u.page("profiles_manager_msg")
	u.click("OK")
	u.click("New")
	u.prompt("!!!")
	u.page("profiles_manager_msg")
	u.click("OK")
	u.click("New")
	u.page("profiles_manager_prompt")
	u.click("Cancel")
	u.page("profiles_manager")
	u.click("New")
	u.prompt("writing")
	u.page("profiles_manager")
	if u.read().p.Name != "writing" {
		t.Fatal("new profile did not become active")
	}
	u.click("Close")
	u.page("settings")
	u.click("Profiles")
	u.click("Clone")
	u.prompt("Study Notes")
	u.selectProfile("study-notes")
	u.click("Rename")
	u.prompt("renamed")
	u.selectProfile("renamed")
	u.click("Set active")
	u.page("settings")
	if state := u.read(); state.p.Name != "renamed" || state.p.EffectiveAppName() != "nvimwiz-renamed" {
		t.Fatalf("wrong active profile: %+v", state.p)
	}
	u.click("Profiles")
	u.click("Rename")
	u.prompt("active-renamed")
	u.click("Close")
	u.page("settings")
	if u.read().p.Name != "active-renamed" {
		t.Fatal("renaming the active profile did not update Settings")
	}
	u.click("Profiles")
	u.click("Delete")
	u.page("profiles_manager_confirm")
	u.click("Cancel")
	if exists, _ := profile.Exists("active-renamed"); !exists {
		t.Fatal("cancel deleted the profile")
	}
	u.click("Delete")
	u.click("OK")
	if exists, _ := profile.Exists("active-renamed"); exists {
		t.Fatal("confirmed deletion kept the profile")
	}
	u.selectProfile("default")
	for _, action := range []string{"Rename", "Delete"} {
		u.click(action)
		u.page("profiles_manager_msg")
		u.click("OK")
	}
	u.click("Close")
	u.page("settings")
}

func TestRequirementsKeyboardClose(t *testing.T) {
	u := startWorkflow(t, nil)
	u.click("Start")
	u.click("Requirements")
	u.page("system_modal")
	u.click("Close")
	u.page("settings")
	u.click("Requirements")
	u.key(tcell.KeyEsc)
	u.page("settings")
}

func TestApplyRetryAndLauncherKeyboardWorkflow(t *testing.T) {
	u := startWorkflow(t, nil)
	config := filepath.Join(u.root, "config", "nvimwiz-default")
	if err := os.MkdirAll(config, 0755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(config, "lua")); err != nil {
		t.Fatal(err)
	}
	u.click("Start")
	u.apply()
	u.wait("failed Apply", func(state workflowState) bool { return strings.Contains(state.log, "Failed at") })
	u.wait("idle installer", func(workflowState) bool { return atomic.LoadInt32(&applyRunning) == 0 })
	u.reach("Run log", func(state workflowState) bool { return state.title == "Run" })
	u.key(tcell.KeyHome)
	if err := os.Remove(filepath.Join(config, "lua")); err != nil {
		t.Fatal(err)
	}
	u.click("Retry failed")
	u.page("next_steps")
	if text := u.read().text; !strings.Contains(text, "Next steps") || !strings.Contains(text, "Create launcher") || !strings.Contains(text, "Close") {
		t.Fatalf("completion instructions or buttons are off-screen at 80 columns:\n%s", text)
	}
	if strings.Count(u.read().log, "== Check requirements ==") != 1 {
		t.Fatal("retry repeated an already completed step")
	}
	u.click("Create launcher")
	u.wait("launcher creation", func(state workflowState) bool { return strings.Contains(state.text, "Launcher created") })
	if !strings.Contains(u.file("bin/nvimwiz-default"), "NVIM_APPNAME") {
		t.Fatal("launcher does not select the saved setup")
	}
	u.click("Close")
	u.click("Run again")
	u.page("next_steps")
	u.click("Close")
	u.click("Back")
	u.page("summary")
	u.reach("Summary text", func(state workflowState) bool { return state.title == "Summary" })
	u.key(tcell.KeyEnd)
	u.wait("plan at end of Summary", func(state workflowState) bool { return strings.Contains(state.text, "Write Neovim config") })
	fmt.Println("Verified keyboard retry, launcher creation, and Run again")
}

func TestManagedApplyAndBackupKeyboardWorkflow(t *testing.T) {
	u := startWorkflow(t, func(p *profile.Profile) { p.Target = "default" })
	config := filepath.Join(u.root, "config", "nvim")
	if err := os.MkdirAll(config, 0755); err != nil {
		t.Fatal(err)
	}
	original := "vim.g.original_configuration = true\n"
	if err := os.WriteFile(filepath.Join(config, "init.lua"), []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	u.click("Start")
	u.apply()
	u.page("modal")
	u.click("Cancel")
	u.page("summary")
	if u.file("config/nvim/init.lua") != original {
		t.Fatal("canceled Apply changed the original configuration")
	}
	u.click("Apply")
	u.click("OK")
	u.page("next_steps")
	u.click("Close")
	generated := u.file("config/nvim/init.lua")
	if generated == original {
		t.Fatal("confirmed Apply did not write the selected setup")
	}
	u.click("Back")
	u.click("Back")
	u.click("Back")
	u.page("settings")
	u.click("Backups")
	u.page("backups")
	u.click("Restore")
	u.page("modal")
	u.click("Cancel")
	if u.file("config/nvim/init.lua") != generated {
		t.Fatal("canceled Restore changed the current configuration")
	}
	u.click("Restore")
	u.click("OK")
	u.wait("restore confirmation", func(state workflowState) bool { return strings.Contains(state.text, "Restored setup") })
	if u.file("config/nvim/init.lua") != original {
		t.Fatal("Restore did not recover the original startup file")
	}
	backups, err := nvimcfg.ListBackups()
	if err != nil || len(backups) != 2 {
		t.Fatalf("Restore did not back up the replaced setup: %v %v", backups, err)
	}
	u.click("OK")
	u.click("Refresh")
	u.click("Back")
	u.page("settings")
}

func TestSettingsAndIntegrateKeyboardWorkflow(t *testing.T) {
	u := startWorkflow(t, nil)
	u.click("Start")
	for label, value := range map[string]string{"Build name": "custom-build", "Projects dir": "~/code samples", "Leader": ",", "Local leader": ";"} {
		u.reach(label, func(state workflowState) bool { return state.field == label })
		u.fill(value)
	}
	u.chooseField("Verify", 1)
	p, _, err := profile.LoadByName("default", catalog.Get())
	if err != nil || p.EffectiveAppName() != "custom-build" || p.ProjectsDir != "~/code samples" || p.Leader != "," || p.LocalLeader != ";" || p.Verify != "require" {
		t.Fatalf("Settings did not save the typed choices: %+v %v", p, err)
	}
	u.chooseField("Target", 1)
	u.chooseField("Config mode", 1)
	if state := u.read(); state.p.Target != "default" || state.p.ConfigMode != "integrate" {
		t.Fatalf("integrate mode did not activate: %+v", state.p)
	}
	config := filepath.Join(u.root, "config", "nvim")
	if err := os.MkdirAll(config, 0755); err != nil {
		t.Fatal(err)
	}
	original := "vim.g.kept_existing_startup = true\n"
	if err := os.WriteFile(filepath.Join(config, "init.lua"), []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	u.apply()
	u.page("next_steps")
	if u.file("config/nvim/init.lua") != original {
		t.Fatal("integrate mode overwrote the startup file")
	}
	u.click("Close")
	u.click("Back")
	u.click("Back")
	u.click("Back")
	u.chooseField("Target", 0)
	if state := u.read(); state.p.Target != "safe" || state.p.ConfigMode != "managed" {
		t.Fatal("separate setup retained integrate mode")
	}
}
