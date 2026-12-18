package nvimcfg

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"nvimwiz/internal/assets"
	"nvimwiz/internal/catalog"
	"nvimwiz/internal/profile"
)

func ConfigDirForAppName(appName string) (string, error) {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "nvim"
	}
	if name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("invalid setup name: %q", name)
	}
	if xdgConfigHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdgConfigHome != "" {
		return filepath.Join(xdgConfigHome, name), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".config", name), nil
}

func ConfigDirForProfile(p profile.Profile) (string, error) {
	return ConfigDirForAppName(p.EffectiveAppName())
}

func ConfigDir() (string, error) {
	return ConfigDirForAppName("nvim")
}

func Write(p profile.Profile, cat catalog.Catalog, log func(string)) error {
	p.Normalize(cat)
	root, err := ConfigDirForProfile(p)
	if err != nil {
		return err
	}
	cfgLua, err := buildConfigLua(p, cat)
	if err != nil {
		return err
	}
	base := filepath.Dir(root)
	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(base, ".nvimwiz-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	exists := false
	if info, err := os.Lstat(root); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("config location must be a regular directory: %s", root)
		}
		exists = true
		if err := copyDir(root, stage, nil); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	files := assets.Nvim()
	if err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name == "." {
			return nil
		}
		target := filepath.Join(stage, filepath.FromSlash(name))
		if entry.IsDir() {
			return configDirectory(target)
		}
		if name == "lua/nvimwiz/user.lua" {
			if _, err := os.Lstat(target); err == nil {
				return nil
			}
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
			return err
		}
		return os.WriteFile(target, data, 0644)
	}); err != nil {
		return err
	}
	genDir := filepath.Join(stage, "lua", "nvimwiz", "generated")
	if err := configDirectory(genDir); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(genDir, "config.lua")); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.WriteFile(filepath.Join(genDir, "config.lua"), []byte(cfgLua), 0644); err != nil {
		return err
	}
	if p.ConfigMode == "managed" {
		for _, name := range []string{"init.lua", "init.vim"} {
			if err := os.Remove(filepath.Join(stage, name)); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		if err := os.WriteFile(filepath.Join(stage, "init.lua"), []byte("require(\"nvimwiz.loader\")\n"), 0644); err != nil {
			return err
		}
	}
	for _, name := range []string{"nvimwiz_headless_init.vim", ".nvimwiz.json"} {
		if err := os.Remove(filepath.Join(stage, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	headless := "lua require(\"nvimwiz.bootstrap\").run()\n"
	if err := os.WriteFile(filepath.Join(stage, "nvimwiz_headless_init.vim"), []byte(headless), 0644); err != nil {
		return err
	}
	if err := WriteMarker(stage, Marker{ManagedBy: "nvimwiz", Target: p.Target, AppName: p.EffectiveAppName(), Mode: p.ConfigMode}); err != nil {
		return err
	}
	backup := ""
	if exists {
		backup, err = backupConfig(root, "before-apply", log)
		if err != nil {
			return err
		}
	}
	if err := os.Rename(stage, root); err != nil {
		if backup != "" {
			if restoreErr := moveDir(filepath.Join(backup, "config"), root); restoreErr != nil {
				return fmt.Errorf("apply failed: %w; restore failed: %v; your backup is at %s", err, restoreErr, backup)
			}
		}
		return err
	}
	if log != nil {
		log("Saved your setup to " + root)
	}
	return nil
}

func buildConfigLua(p profile.Profile, cat catalog.Catalog) (string, error) {
	modules := []string{}
	featureIDs := make([]string, 0, len(cat.Features))
	for id := range cat.Features {
		featureIDs = append(featureIDs, id)
	}
	sort.Strings(featureIDs)

	for _, id := range featureIDs {
		if !p.Features[id] {
			continue
		}
		feature, ok := cat.Features[id]
		if !ok {
			continue
		}
		for _, mod := range feature.Modules {
			modules = append(modules, mod)
		}
	}

	choices := map[string]string{}
	choiceKeys := make([]string, 0, len(cat.Choices))
	for key := range cat.Choices {
		choiceKeys = append(choiceKeys, key)
	}
	sort.Strings(choiceKeys)

	for _, key := range choiceKeys {
		choice, ok := cat.Choices[key]
		if !ok {
			continue
		}
		optID := strings.TrimSpace(p.Choices[key])
		if optID == "" {
			optID = choice.Default
		}

		opt, ok := findChoiceOption(choice, optID)
		if !ok {
			opt, _ = findChoiceOption(choice, choice.Default)
			optID = opt.ID
		}

		if key == "ui.explorer" {
			choices["explorer"] = optID
		}
		if key == "ui.theme" {
			choices["theme"] = optID
		}
		if key == "ui.statusline" {
			choices["statusline"] = optID
		}
		if key == "core.linenumbers" {
			choices["line_numbers"] = optID
		}

		for _, mod := range opt.Modules {
			modules = append(modules, mod)
		}
	}

	modules = uniq(modules)
	for _, mod := range modules {
		if !strings.HasPrefix(mod, "nvimwiz.modules.") {
			return "", fmt.Errorf("invalid module %q", mod)
		}
		name := "lua/" + strings.ReplaceAll(mod, ".", "/") + ".lua"
		if _, err := fs.Stat(assets.Nvim(), name); err != nil {
			return "", fmt.Errorf("module %s is missing: %w", mod, err)
		}
	}

	projectsDir, err := expandTilde(p.ProjectsDir)
	if err != nil {
		return "", err
	}

	lsp := map[string]bool{
		"typescript": p.Features["lsp.typescript"],
		"python":     p.Features["lsp.python"],
		"web":        p.Features["lsp.web"],
		"emmet":      p.Features["extra.emmet"],
		"go":         p.Features["lsp.go"],
		"bash":       p.Features["lsp.bash"],
		"lua":        p.Features["lsp.lua"],
	}

	b := &strings.Builder{}
	b.WriteString("return {\n")
	b.WriteString("\tleader = " + luaString(p.Leader) + ",\n")
	b.WriteString("\tlocalleader = " + luaString(p.LocalLeader) + ",\n")
	b.WriteString("\tprojects_dir = " + luaString(projectsDir) + ",\n")
	b.WriteString("\tchoices = {\n")
	for _, key := range []string{"explorer", "theme", "statusline", "line_numbers"} {
		val := choices[key]
		if val == "" {
			continue
		}
		b.WriteString("\t\t" + key + " = " + luaString(val) + ",\n")
	}
	b.WriteString("\t},\n")
	b.WriteString("\tlsp = {\n")
	for _, key := range []string{"typescript", "python", "web", "emmet", "go", "bash", "lua"} {
		b.WriteString("\t\t" + key + " = " + luaBool(lsp[key]) + ",\n")
	}
	b.WriteString("\t},\n")
	b.WriteString("\tmodules = {\n")
	for _, mod := range modules {
		b.WriteString("\t\t" + luaString(mod) + ",\n")
	}
	b.WriteString("\t},\n")
	b.WriteString("}\n")
	return b.String(), nil
}

func findChoiceOption(choice catalog.Choice, id string) (catalog.ChoiceOption, bool) {
	for _, opt := range choice.Options {
		if opt.ID == id {
			return opt, true
		}
	}
	return catalog.ChoiceOption{}, false
}

func configDirectory(name string) error {
	if info, err := os.Lstat(name); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("cannot write through %s; use a separate setup instead", name)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.MkdirAll(name, 0755)
}
