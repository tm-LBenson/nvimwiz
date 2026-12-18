package env

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func CreateNvimAppLauncher(appName string) (string, error) {
	appName = strings.TrimSpace(appName)
	if !regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`).MatchString(appName) || appName == "nvim" || appName == "nvimwiz" {
		return "", fmt.Errorf("choose a setup name containing letters, numbers, hyphens, or underscores")
	}
	if runtime.GOOS == "windows" {
		return "", fmt.Errorf("launcher is not supported on windows")
	}

	lb, err := LocalBin()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(lb, 0o755); err != nil {
		return "", err
	}

	path := filepath.Join(lb, appName)
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return "", fmt.Errorf("launcher path is a directory")
	}

	if existing, err := os.ReadFile(path); err == nil && !strings.Contains(string(existing), "export NVIM_APPNAME=") {
		return "", fmt.Errorf("a different command already uses %s", path)
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'" }
	script := "#!/usr/bin/env sh\nexport PATH=" + quote(lb) + "\":$PATH\"\nexport NVIM_APPNAME=" + quote(appName) + "\nexec nvim \"$@\"\n"
	file, err := os.CreateTemp(lb, ".nvimwiz-launcher-")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(script)
	closeErr := file.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Chmod(file.Name(), 0755); err != nil {
		return "", err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}
