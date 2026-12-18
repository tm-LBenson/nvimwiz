package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"nvimwiz/internal/install"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
