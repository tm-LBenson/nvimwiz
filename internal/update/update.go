package update

import (
	"context"
	"fmt"
	"nvimwiz/internal/install"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type Info struct {
	Version   string
	URL       string
	Available bool
	Release   install.Release
	Asset     install.Asset
}

var latestRelease = install.LatestRelease

func Check(ctx context.Context, current string) (Info, error) {
	rel, err := latestRelease(ctx, "tm-LBenson", "nvimwiz")
	if err != nil {
		return Info{}, err
	}
	return inspect(current, rel, runtime.GOOS, runtime.GOARCH)
}

func inspect(current string, rel install.Release, platform, arch string) (Info, error) {
	next, err := parseVersion(rel.TagName)
	if err != nil || rel.Draft || rel.Prerelease {
		return Info{}, fmt.Errorf("the published release is not a stable version")
	}
	info := Info{Version: rel.TagName, URL: rel.HTMLURL, Release: rel}
	if present, err := parseVersion(current); err == nil && !newer(next, present) {
		return info, nil
	}
	name := "nvimwiz_" + platform + "_" + arch + ".tar.gz"
	for _, asset := range rel.Assets {
		if asset.Name == name {
			info.Asset = asset
			info.Available = true
			return info, nil
		}
	}
	return Info{}, fmt.Errorf("%s does not have a download for %s/%s yet", rel.TagName, platform, arch)
}

func parseVersion(value string) ([3]int, error) {
	var result [3]int
	parts := strings.Split(strings.TrimPrefix(value, "v"), ".")
	if len(parts) != 3 {
		return result, fmt.Errorf("invalid version")
	}
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return result, fmt.Errorf("invalid version")
		}
		result[i] = number
	}
	return result, nil
}

func newer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func Install(ctx context.Context, info Info, log func(string)) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	return replace(ctx, info, executable, log)
}

func replace(ctx context.Context, info Info, target string, log func(string)) error {
	if !info.Available {
		return fmt.Errorf("there is no update to install")
	}
	if runtime.GOOS == "windows" {
		return fmt.Errorf("use nvimwiz in WSL on Windows")
	}
	dir, err := os.MkdirTemp(filepath.Dir(target), ".nvimwiz-update-")
	if err != nil {
		return fmt.Errorf("cannot update this copy of nvimwiz: %w", err)
	}
	defer os.RemoveAll(dir)
	archive := filepath.Join(dir, "update.tar.gz")
	if log != nil {
		log("Downloading nvimwiz " + info.Version)
	}
	if err := install.DownloadAsset(ctx, info.Release, info.Asset, archive, "require", log); err != nil {
		return err
	}
	extracted := filepath.Join(dir, "files")
	if err := os.MkdirAll(extracted, 0755); err != nil {
		return err
	}
	top, err := install.ExtractArchive(archive, extracted)
	if err != nil {
		return err
	}
	candidate := filepath.Join(extracted, top, "nvimwiz")
	stat, err := os.Lstat(candidate)
	if err != nil || !stat.Mode().IsRegular() {
		return fmt.Errorf("the update does not contain the nvimwiz executable")
	}
	if err := os.Chmod(candidate, 0755); err != nil {
		return err
	}
	output, err := exec.CommandContext(ctx, candidate, "--version").Output()
	if err != nil || !strings.HasPrefix(string(output), "nvimwiz "+info.Version+" ") {
		return fmt.Errorf("the downloaded executable did not pass its version check")
	}
	if err := os.Rename(candidate, target); err != nil {
		return fmt.Errorf("could not replace nvimwiz: %w", err)
	}
	if log != nil {
		log("Updated to " + info.Version + ". Close and reopen nvimwiz, then Apply your setup to use the updated configuration.")
	}
	return nil
}
