package tasks

import (
	"context"
	"errors"
	"nvimwiz/internal/catalog"
	"nvimwiz/internal/nvimcfg"
	"nvimwiz/internal/profile"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPluginSyncFailsWhenGeneratedConfigCannotLoad(t *testing.T) {
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("Neovim is not installed")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cat := catalog.Get()
	p := profile.Default(cat)
	if err := nvimcfg.Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	root, _ := nvimcfg.ConfigDirForProfile(p)
	cfg := filepath.Join(root, "lua", "nvimwiz", "generated", "config.lua")
	if err := os.WriteFile(cfg, []byte("return {modules = {'nvimwiz.modules.missing'}}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	lazy := filepath.Join(os.Getenv("XDG_DATA_HOME"), p.EffectiveAppName(), "lazy", "lazy.nvim")
	if err := os.MkdirAll(lazy, 0755); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, task := range Plan(p, cat) {
		if task.Name != "Sync plugins" {
			continue
		}
		err := task.Run(ctx, &State{NvimPath: nvim}, func(line string) { output.WriteString(line) })
		if err == nil {
			t.Fatal("startup error was reported as success")
		}
		if !strings.Contains(output.String(), "nvimwiz.modules.missing") {
			t.Fatal("startup error was not shown")
		}
		return
	}
	t.Fatal("sync task is missing")
}

func TestCancelledPlanDoesNotRunTheNextStep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ran := false
	plan := []Task{
		{Name: "first", Run: func(context.Context, *State, func(string)) error { cancel(); return nil }},
		{Name: "second", Run: func(context.Context, *State, func(string)) error { ran = true; return nil }},
	}
	_, failed, err := RunFrom(ctx, plan, nil, 0, nil, nil)
	if !errors.Is(err, context.Canceled) || failed != 1 || ran {
		t.Fatalf("cancel did not stop the plan: failed=%d ran=%v err=%v", failed, ran, err)
	}
}

func TestHTMLBrowserPreviewDoesNotRequireChawan(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	cat := catalog.Get()
	p := profile.Default(cat)
	for id := range p.Features {
		p.Features[id] = false
	}
	p.Features["extra.html_preview"] = true
	var output strings.Builder
	task := Plan(p, cat)[0]
	if err := task.Run(context.Background(), &State{}, func(line string) { output.WriteString(line) }); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Browser preview works without it") {
		t.Fatal("missing terminal dependency was not explained")
	}
	if err := task.Run(context.Background(), &State{}, nil); err != nil {
		t.Fatal(err)
	}
}
