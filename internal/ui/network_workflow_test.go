package ui

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nvimwiz/internal/install"
	"nvimwiz/internal/profile"
	"nvimwiz/internal/version"
)

type workflowTransport func(*http.Request) (*http.Response, error)

func (transport workflowTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func routeWorkflowRequests(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = workflowTransport(func(request *http.Request) (*http.Response, error) {
		clone := request.Clone(request.Context())
		clone.URL.Scheme = endpoint.Scheme
		clone.URL.Host = endpoint.Host
		return original.RoundTrip(clone)
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	return server
}

func TestCancelApplyKeyboardWorkflow(t *testing.T) {
	started := make(chan struct{}, 1)
	canceled := make(chan struct{}, 1)
	routeWorkflowRequests(t, http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-request.Context().Done():
			canceled <- struct{}{}
		case <-time.After(20 * time.Second):
			http.Error(w, "test request was not canceled", http.StatusRequestTimeout)
		}
	}))
	u := startWorkflow(t, func(p *profile.Profile) { p.Features["install.neovim"] = true })
	u.click("Start")
	u.apply()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply did not begin downloading")
	}
	u.click("Cancel")
	u.wait("canceled Apply", func(state workflowState) bool { return strings.Contains(state.log, "context canceled") })
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("Cancel did not stop the network request")
	}
	if _, err := os.Stat(filepath.Join(u.root, "config/nvimwiz-default/init.lua")); !os.IsNotExist(err) {
		t.Fatal("Cancel allowed the configuration step to run")
	}
	u.click("Back")
	u.page("summary")
}

func TestMissingRequirementsKeyboardWorkflow(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	u := startWorkflow(t, func(p *profile.Profile) {
		p.Features["config.lazysync"] = true
		p.Features["lsp.typescript"] = true
	})
	u.click("Start")
	u.apply()
	u.wait("requirements error", func(state workflowState) bool {
		return strings.Contains(state.log, "install these requirements first:") && strings.Contains(state.log, "node")
	})
	if _, err := os.Stat(filepath.Join(u.root, "config/nvimwiz-default/init.lua")); !os.IsNotExist(err) {
		t.Fatal("missing requirements did not prevent configuration changes")
	}
	u.click("Back")
	u.page("summary")
}

func TestUpdateWizardKeyboardWorkflow(t *testing.T) {
	if os.Getenv("NVIMWIZ_UI_UPDATE_CHILD") != "1" {
		candidate := os.Getenv("NVIMWIZ_UPDATE_TEST_BINARY")
		if candidate == "" {
			t.Skip("set NVIMWIZ_UPDATE_TEST_BINARY for the complete update-button workflow")
		}
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(executable)
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "nvimwiz-ui-update")
		if err := os.WriteFile(target, data, 0755); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		child := exec.CommandContext(ctx, target, "-test.run=^TestUpdateWizardKeyboardWorkflow$", "-test.v", "-test.timeout=80s")
		child.Env = append(os.Environ(), "NVIMWIZ_UI_UPDATE_CHILD=1")
		output, err := child.CombinedOutput()
		if err != nil {
			t.Fatalf("update wizard failed: %s: %v", output, err)
		}
		t.Log(string(output))
		output, err = exec.CommandContext(ctx, target, "--version").CombinedOutput()
		if err != nil || !strings.HasPrefix(string(output), "nvimwiz v0.1.1 ") {
			t.Fatalf("updated wizard did not restart: %s: %v", output, err)
		}
		return
	}
	candidate, err := os.ReadFile(os.Getenv("NVIMWIZ_UPDATE_TEST_BINARY"))
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "nvimwiz/nvimwiz", Mode: 0755, Size: int64(len(candidate)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(candidate); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	var mode, downloads atomic.Int32
	mode.Store(0)
	routeWorkflowRequests(t, http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/update.tar.gz" {
			downloads.Add(1)
			_, _ = w.Write(archive.Bytes())
			return
		}
		switch mode.Load() {
		case 0:
			http.NotFound(w, request)
		case 1:
			http.Error(w, "denied", http.StatusForbidden)
		default:
			tag := "v0.1.1"
			if mode.Load() == 2 {
				tag = "v0.1.0"
			}
			digest := fmt.Sprintf("sha256:%x", sha256.Sum256(archive.Bytes()))
			if mode.Load() == 3 {
				digest = "sha256:" + strings.Repeat("0", 64)
			}
			_ = json.NewEncoder(w).Encode(install.Release{TagName: tag, Assets: []install.Asset{{Name: "nvimwiz_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz", Digest: digest, BrowserDownloadURL: "https://fixture.invalid/update.tar.gz"}}})
		}
	}))
	originalVersion := version.Version
	version.Version = "v0.1.0"
	t.Cleanup(func() { version.Version = originalVersion })
	u := startWorkflow(t, nil)
	u.click("Updates")
	u.page("updates")
	u.click("Install update")
	u.page("modal")
	u.click("OK")
	for _, scenario := range []struct {
		mode int32
		text string
	}{{0, "No nvimwiz releases"}, {1, "Could not check for updates"}, {2, "nvimwiz is up to date"}, {3, "A new version is available"}} {
		mode.Store(scenario.mode)
		u.click("Check for updates")
		u.wait(scenario.text, func(state workflowState) bool { return strings.Contains(state.text, scenario.text) })
	}
	u.click("Install update")
	u.click("Cancel")
	if downloads.Load() != 0 {
		t.Fatal("canceling the update still downloaded it")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	u.click("Install update")
	u.click("OK")
	u.wait("checksum rejection", func(state workflowState) bool { return strings.Contains(state.text, "Could not install the update") })
	after, err := os.ReadFile(executable)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("rejected update changed the running executable")
	}
	mode.Store(4)
	u.click("Check for updates")
	u.wait("available update", func(state workflowState) bool { return strings.Contains(state.text, "A new version is available") })
	u.click("Install update")
	u.click("OK")
	u.wait("installed update", func(state workflowState) bool { return strings.Contains(state.text, "Update installed") })
	if downloads.Load() != 2 {
		t.Fatalf("unexpected number of downloads: %d", downloads.Load())
	}
	fmt.Println("Verified update-button states, cancel, rejected checksum, and running executable replacement")
	u.click("Back")
	u.page("welcome")
}
