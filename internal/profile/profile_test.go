package profile

import (
	"nvimwiz/internal/catalog"
	"testing"
)

func TestDependenciesAndFeatureRemoval(t *testing.T) {
	cat := catalog.Get()
	p := Default(cat)
	p.Features = map[string]bool{"lsp.typescript": true}
	p.Normalize(cat)
	if !p.Features["lsp.core"] || !p.Features["core.completion"] {
		t.Fatal("transitive dependencies were not enabled")
	}
	p.SetFeature(cat, "core.completion", false)
	if p.Features["lsp.core"] || p.Features["lsp.typescript"] {
		t.Fatal("dependent features were not disabled")
	}
}

func TestPresetResetsPreviousExtras(t *testing.T) {
	cat := catalog.Get()
	p := Default(cat)
	p.ApplyPreset(cat, "lunarvim")
	if !p.Features["extra.terminal"] {
		t.Fatal("preset missing terminal")
	}
	p.ApplyPreset(cat, "kickstart")
	if p.Features["extra.terminal"] || p.Features["extra.harpoon"] {
		t.Fatal("previous extras leaked into new preset")
	}
	if !p.Features["install.treesitter"] {
		t.Fatal("syntax tools dependency is missing")
	}
}

func TestEmmetNeedsItsLanguageServer(t *testing.T) {
	cat := catalog.Get()
	p := Default(cat)
	for id := range cat.Features {
		p.Features[id] = false
	}
	p.SetFeature(cat, "extra.emmet", true)
	if !p.Features["lsp.core"] {
		t.Fatal("Emmet has no language-server setup")
	}
	p.SetFeature(cat, "lsp.core", false)
	if p.Features["extra.emmet"] {
		t.Fatal("Emmet remained enabled without its language server")
	}
}

func TestSavedProfileLifecycle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cat := catalog.Get()
	p := Default(cat)
	p.Choices["ui.theme"] = "gruvbox"
	if err := SaveAs("default", p); err != nil {
		t.Fatal(err)
	}
	if err := Clone("default", "work", cat); err != nil {
		t.Fatal(err)
	}
	if err := Clone("default", "work", cat); err == nil {
		t.Fatal("clone replaced an existing profile")
	}
	if err := SetCurrent("work"); err != nil {
		t.Fatal(err)
	}
	if err := Rename("work", "writing", cat); err != nil {
		t.Fatal(err)
	}
	name, saved, found, err := LoadCurrent(cat)
	if err != nil || !found || name != "writing" || saved.Choices["ui.theme"] != "gruvbox" || saved.EffectiveAppName() != "nvimwiz-writing" {
		t.Fatalf("renamed profile did not reload: %s %+v %v %v", name, saved, found, err)
	}
	if found, err := Exists("work"); err != nil || found {
		t.Fatal("old profile remained after rename")
	}
	if err := Delete("writing"); err != nil {
		t.Fatal(err)
	}
	name, _, found, err = LoadCurrent(cat)
	if err != nil || !found || name != "default" {
		t.Fatalf("deleting the active profile did not restore default: %s %v %v", name, found, err)
	}
	if err := Delete("default"); err == nil {
		t.Fatal("deleted the default profile")
	}
	if err := Rename("default", "other", cat); err == nil {
		t.Fatal("renamed the default profile")
	}
}
