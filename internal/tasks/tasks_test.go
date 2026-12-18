package tasks

import (
	"context"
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
