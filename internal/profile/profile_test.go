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
