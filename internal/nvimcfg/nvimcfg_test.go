package nvimcfg

import (
	"fmt"
	"nvimwiz/internal/catalog"
	"nvimwiz/internal/profile"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupProfile(t *testing.T) (profile.Profile, catalog.Catalog, string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cat := catalog.Get()
	p := profile.Default(cat)
	root, err := ConfigDirForProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	return p, cat, root
}

func TestEveryPresetGeneratesUsableModules(t *testing.T) {
	p, cat, root := setupProfile(t)
	for id := range cat.Presets {
		t.Run(id, func(t *testing.T) {
			p.ApplyPreset(cat, id)
			if err := Write(p, cat, nil); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, "lua", "nvimwiz", "generated", "config.lua"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "nvimwiz.modules.core.dashboard_projects") {
				t.Fatal("dashboard is missing")
			}
			if strings.Contains(string(data), "install/") {
				t.Fatal("installer tasks must not become Lua modules")
			}
		})
	}
}

func TestWriteBacksUpAndRestoresExistingConfiguration(t *testing.T) {
	p, cat, _ := setupProfile(t)
	p.Target = "default"
	root, _ := ConfigDirForProfile(p)
	if err := os.MkdirAll(filepath.Join(root, "lua", "nvimwiz"), 0755); err != nil {
		t.Fatal(err)
	}
	old := []byte("set number\n")
	if err := os.WriteFile(filepath.Join(root, "init.vim"), old, 0644); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "init.vim")); !os.IsNotExist(err) {
		t.Fatal("old init.vim should live in the backup")
	}
	backups, err := ListBackups()
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups: %v %v", backups, err)
	}
	if err := RestoreBackup(backups[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "init.vim"))
	if err != nil || string(data) != string(old) {
		t.Fatal("original configuration was not restored")
	}
	backups, err = ListBackups()
	if err != nil || len(backups) != 2 {
		t.Fatal("restore must preserve the replaced setup")
	}
}

func TestIntegratePreservesInitAndUserOverrides(t *testing.T) {
	p, cat, _ := setupProfile(t)
	p.Target = "default"
	p.ConfigMode = "integrate"
	root, _ := ConfigDirForProfile(p)
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	init := filepath.Join(root, "init.lua")
	user := filepath.Join(root, "lua", "nvimwiz", "user.lua")
	if err := os.WriteFile(init, []byte("vim.o.number = true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(user, []byte("vim.o.tabstop = 4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{init: "vim.o.number = true\n", user: "vim.o.tabstop = 4\n"} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatalf("overwrote %s", path)
		}
	}
}

func TestInvalidCatalogDoesNotTouchCurrentSetup(t *testing.T) {
	p, cat, root := setupProfile(t)
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(root, "init.lua"))
	f := cat.Features["core.dashboard"]
	f.Modules = []string{"nvimwiz.modules.missing"}
	cat.Features[f.ID] = f
	if err := Write(p, cat, nil); err == nil {
		t.Fatal("missing module accepted")
	}
	after, _ := os.ReadFile(filepath.Join(root, "init.lua"))
	if string(before) != string(after) {
		t.Fatal("setup changed on validation failure")
	}
}

func TestWriteRejectsSymlinkedModuleDirectory(t *testing.T) {
	p, cat, root := setupProfile(t)
	outside := t.TempDir()
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "lua")); err != nil {
		t.Skip(err)
	}
	if err := Write(p, cat, nil); err == nil {
		t.Fatal("symlinked output should be rejected")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatal("files were written outside the setup")
	}
}

func TestGeneratedSetupLoadsInNeovimWithoutRepositoryAssets(t *testing.T) {
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("Neovim is not installed")
	}
	p, cat, root := setupProfile(t)
	t.Setenv("NVIM_APPNAME", p.EffectiveAppName())
	for _, key := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, t.TempDir())
	}
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	lazy := filepath.Join(os.Getenv("XDG_DATA_HOME"), p.EffectiveAppName(), "lazy", "lazy.nvim")
	if err := os.MkdirAll(lazy, 0755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), "smoke.lua")
	code := fmt.Sprintf(`vim.opt.rtp:prepend(%q)
package.preload["lazy"] = function() return {setup=function(specs) assert(#specs >= 8,"missing plugin specs") end} end
require("nvimwiz.loader")
assert(vim.fn.exists(":NvimwizProjects")==2,"dashboard missing")
assert(vim.g.nvimwiz_module_count>=8,"modules missing")
local core=require("nvimwiz.modules.lsp.core")
local servers=core.servers({lua=true,typescript=true,python=true,web=true})
assert(#servers==6,"language servers were skipped")
vim.cmd("qa!")
`, root)
	if err := os.WriteFile(script, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(nvim, "--headless", "-u", "NONE", "-l", script)
	cmd.Dir = t.TempDir()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
}

func TestTreesitterSkipsPluginPanelsAndMissingParsers(t *testing.T) {
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("Neovim is not installed")
	}
	p, cat, root := setupProfile(t)
	for _, key := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, t.TempDir())
	}
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("testdata", "treesitter.lua"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(nvim, "--headless", "-u", "NONE", "-l", script, root)
	cmd.Dir = t.TempDir()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
}

func TestHTMLPreviewServesAndRefreshesSavedFiles(t *testing.T) {
	testHTMLPreview(t, "html_preview.lua")
}

func TestHTMLTerminalPreviewLifecycle(t *testing.T) {
	if _, err := exec.LookPath("cha"); err != nil {
		t.Skip("Chawan is not installed")
	}
	testHTMLPreview(t, "html_preview_terminal.lua")
}

func testHTMLPreview(t *testing.T, fixture string) {
	t.Helper()
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("Neovim is not installed")
	}
	p, cat, root := setupProfile(t)
	p.Features["extra.html_preview"] = true
	for _, key := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(key, t.TempDir())
	}
	if err := Write(p, cat, nil); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(nvim, "--headless", "-u", "NONE", "-l", script, root, t.TempDir())
	cmd.Dir = t.TempDir()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
}
