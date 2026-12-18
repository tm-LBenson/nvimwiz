package install

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"nvimwiz/internal/env"
	"os"
	"path/filepath"
	"runtime"
)

func InstallTreeSitter(ctx context.Context, verify string, log func(string)) (string, error) {
	rel, err := fetchLatestRelease(ctx, "tree-sitter", "tree-sitter")
	if err != nil {
		return "", err
	}
	if cur, path, ok := installedCommandVersion(ctx, "tree-sitter", "--version"); ok && cur == normalizeVersion(rel.TagName) {
		return path, nil
	}
	platform := map[string]string{"linux": "linux", "darwin": "macos"}[runtime.GOOS]
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if platform == "" || arch == "" {
		return "", fmt.Errorf("Tree-sitter is supported on Linux and macOS, for Intel and ARM64")
	}
	name := "tree-sitter-" + platform + "-" + arch + ".gz"
	asset, ok := findAsset(rel, func(a ghAsset) bool { return a.Name == name })
	if !ok {
		return "", fmt.Errorf("Tree-sitter download is unavailable for this computer")
	}
	tmp, err := os.MkdirTemp("", "nvimwiz-tree-sitter-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, name)
	if log != nil {
		log("Downloading Tree-sitter")
	}
	if err := DownloadAsset(ctx, rel, asset, archive, verify, log); err != nil {
		return "", err
	}
	f, err := os.Open(archive)
	if err != nil {
		return "", err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", err
	}
	defer gz.Close()
	bin, err := env.LocalBin()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(bin, 0755); err != nil {
		return "", err
	}
	staged, err := os.CreateTemp(bin, ".tree-sitter-")
	if err != nil {
		return "", err
	}
	defer os.Remove(staged.Name())
	_, copyErr := io.Copy(staged, io.LimitReader(gz, 100<<20))
	closeErr := staged.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Chmod(staged.Name(), 0755); err != nil {
		return "", err
	}
	dst := filepath.Join(bin, "tree-sitter")
	if err := os.Rename(staged.Name(), dst); err != nil {
		return "", err
	}
	return dst, nil
}
