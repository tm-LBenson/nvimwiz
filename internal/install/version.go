package install

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var commandVersion = regexp.MustCompile(`^(?:NVIM|ripgrep|fd|tree-sitter) v?([0-9]+\.[0-9]+\.[0-9]+(?:[-+][^ ]+)?)`)

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	return v
}

func installedCommandVersion(ctx context.Context, command string, args ...string) (version string, path string, ok bool) {
	path, err := exec.LookPath(command)
	if err != nil {
		return "", "", false
	}

	if ctx == nil {
		ctx = context.Background()
	}
	if _, has := ctx.Deadline(); !has {
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		ctx = cctx
	}

	cmd := exec.CommandContext(ctx, path, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", path, false
	}

	for _, line := range strings.Split(string(out), "\n") {
		if match := commandVersion.FindStringSubmatch(strings.TrimSpace(line)); len(match) == 2 {
			return normalizeVersion(match[1]), path, true
		}
	}

	return "", path, false
}

func CheckNeovim(ctx context.Context, bin string) error {
	output, err := exec.CommandContext(ctx, bin, "--version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("Neovim could not start: %w: %s", err, strings.TrimSpace(string(output)))
	}
	for _, line := range strings.Split(string(output), "\n") {
		match := commandVersion.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 2 {
			continue
		}
		parts := strings.Split(strings.Split(match[1], "-")[0], ".")
		major, _ := strconv.Atoi(parts[0])
		minor, _ := strconv.Atoi(parts[1])
		if major > 0 || minor >= 12 {
			return nil
		}
		return fmt.Errorf("Neovim 0.12 or newer is required. Enable Neovim in the Install category to update it")
	}
	return fmt.Errorf("could not read the Neovim version")
}
