package env

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func InstallWizard() (string, error) {
	src, err := os.Executable()
	if err != nil {
		return "", err
	}
	src, err = filepath.EvalSymlinks(src)
	if err != nil {
		return "", err
	}
	dir, err := LocalBin()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	target := filepath.Join(dir, "nvimwiz")
	if src == target {
		return target, nil
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(dir, ".nvimwiz-install-")
	if err != nil {
		return "", fmt.Errorf("cannot write to %s: %w", dir, err)
	}
	defer os.Remove(out.Name())
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Chmod(out.Name(), 0755); err != nil {
		return "", err
	}
	if err := os.Rename(out.Name(), target); err != nil {
		return "", err
	}
	return target, nil
}
