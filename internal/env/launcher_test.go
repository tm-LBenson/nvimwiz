package env

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLauncherUsesMatchingAppNameAndQuotedToolsPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tools with ' quotes")
	t.Setenv("NVIMWIZ_BIN_DIR", dir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(dir, "nvim")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s' \"$NVIM_APPNAME\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	launcher, err := CreateNvimAppLauncher("nvimwiz-default")
	if err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(launcher).Output()
	if err != nil || string(output) != "nvimwiz-default" {
		t.Fatalf("%s %v", output, err)
	}
}

func TestLauncherDoesNotOverwriteUnrelatedCommands(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NVIMWIZ_BIN_DIR", dir)
	target := filepath.Join(dir, "my-tools")
	if err := os.WriteFile(target, []byte("original"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateNvimAppLauncher("my-tools"); err == nil {
		t.Fatal("unrelated command overwritten")
	}
	for _, name := range []string{"nvim", "nvimwiz", "../../escape", "bad\"name"} {
		if _, err := CreateNvimAppLauncher(name); err == nil {
			t.Fatalf("unsafe name accepted: %s", name)
		}
	}
}
