package update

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
	"nvimwiz/internal/install"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCheckVersionsAndPlatformAssets(t *testing.T) {
	rel := install.Release{TagName: "v1.2.0", Assets: []install.Asset{{Name: "nvimwiz_darwin_arm64.tar.gz"}}}
	for _, test := range []struct {
		version   string
		available bool
	}{{"v1.1.0", true}, {"dev", true}, {"v1.2.0", false}, {"v2.0.0", false}} {
		info, err := inspect(test.version, rel, "darwin", "arm64")
		if err != nil || info.Available != test.available {
			t.Fatalf("%s: %+v %v", test.version, info, err)
		}
	}
	if _, err := inspect("v1.0.0", rel, "linux", "amd64"); err == nil {
		t.Fatal("missing platform download accepted")
	}
}

func TestUpdateReplacesExecutableOnlyAfterVerification(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses WSL")
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	executable := []byte("#!/bin/sh\nprintf 'nvimwiz v1.2.0 (test)\\n'\n")
	if err := tw.WriteHeader(&tar.Header{Name: "nvimwiz_linux_amd64/nvimwiz", Mode: 0755, Size: int64(len(executable)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(executable); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gz.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(archive.Bytes()) }))
	defer server.Close()
	target := filepath.Join(t.TempDir(), "nvimwiz")
	old := []byte("original")
	if err := os.WriteFile(target, old, 0755); err != nil {
		t.Fatal(err)
	}
	info := Info{Available: true, Version: "v1.2.0", Asset: install.Asset{Name: "update.tar.gz", BrowserDownloadURL: server.URL, Digest: "sha256:" + strings.Repeat("0", 64)}}
	if err := replace(context.Background(), info, target, nil); err == nil {
		t.Fatal("tampered update accepted")
	}
	data, _ := os.ReadFile(target)
	if string(data) != string(old) {
		t.Fatal("failed update changed the executable")
	}
	info.Asset.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256(archive.Bytes()))
	if err := replace(context.Background(), info, target, nil); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(target)
	if string(data) != string(executable) {
		t.Fatal("update was not installed")
	}
}

func TestRunningExecutableCanUpdate(t *testing.T) {
	if os.Getenv("NVIMWIZ_SELF_UPDATE_CHILD") == "1" {
		var info Info
		if err := json.Unmarshal([]byte(os.Getenv("NVIMWIZ_TEST_UPDATE_INFO")), &info); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := Install(ctx, info, nil); err != nil {
			t.Fatal(err)
		}
		return
	}
	candidate := os.Getenv("NVIMWIZ_UPDATE_TEST_BINARY")
	if candidate == "" {
		t.Skip("set NVIMWIZ_UPDATE_TEST_BINARY to test an actual application update")
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses WSL")
	}
	binary, err := os.ReadFile(candidate)
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "nvimwiz_test/nvimwiz", Mode: 0755, Size: int64(len(binary)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(binary); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(archive.Bytes()) }))
	defer server.Close()
	info := Info{Available: true, Version: "v0.1.1", Asset: install.Asset{Name: "update.tar.gz", BrowserDownloadURL: server.URL, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(archive.Bytes()))}}
	data, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "nvimwiz-running")
	if err := os.WriteFile(target, old, 0755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, target, "-test.run=^TestRunningExecutableCanUpdate$", "-test.v")
	child.Env = append(os.Environ(), "NVIMWIZ_SELF_UPDATE_CHILD=1", "NVIMWIZ_TEST_UPDATE_INFO="+string(data))
	if output, err := child.CombinedOutput(); err != nil {
		t.Fatalf("running update failed: %s: %v", output, err)
	}
	output, err := exec.CommandContext(ctx, target, "--version").CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "nvimwiz v0.1.1 ") {
		t.Fatalf("updated application failed to restart: %s: %v", output, err)
	}
}
