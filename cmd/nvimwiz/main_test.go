package main

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalWizardWithFixtureCA(t *testing.T) {
	caPath := os.Getenv("NVIMWIZ_TERMINAL_FIXTURE_CA")
	if caPath == "" {
		t.Skip("opt-in terminal test with an isolated HTTPS release fixture")
	}
	root := os.Getenv("NVIMWIZ_TERMINAL_FIXTURE_ROOT")
	if !filepath.IsAbs(root) || !strings.HasPrefix(filepath.Base(root), "nvimwiz-ui-e2e-") {
		t.Fatal("an isolated terminal test workspace is required")
	}
	if !strings.HasPrefix(filepath.Clean(caPath), root+string(filepath.Separator)) {
		t.Fatal("the fixture certificate must be inside the test workspace")
	}
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "NVIMWIZ_BIN_DIR", "TMPDIR"} {
		path := os.Getenv(name)
		if !strings.HasPrefix(filepath.Clean(path), root+string(filepath.Separator)) {
			t.Fatalf("%s must be inside the test workspace", name)
		}
	}
	data, err := os.ReadFile(caPath)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		t.Fatal("the fixture CA certificate is invalid")
	}
	original := http.DefaultTransport
	transport := original.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = original; transport.CloseIdleConnections() })
	args := strings.Fields(os.Getenv("NVIMWIZ_TERMINAL_FIXTURE_ARGS"))
	if err := run(args); err != nil {
		t.Fatal(err)
	}
}
