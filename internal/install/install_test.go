package install

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func archiveFixture(t *testing.T, headers []*tar.Header) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "fixture.tar.gz")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, h := range headers {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := tw.Write([]byte("test")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestArchiveRejectsEscapes(t *testing.T) {
	for _, test := range []struct{ name, link string }{{"../outside", ""}, {"/absolute", ""}, {"pkg/link", "../../outside"}, {"pkg/link", "/absolute"}} {
		t.Run(test.name+test.link, func(t *testing.T) {
			dest := t.TempDir()
			h := &tar.Header{Name: test.name, Typeflag: tar.TypeReg, Mode: 0644, Size: 4}
			if test.link != "" {
				h.Typeflag = tar.TypeSymlink
				h.Linkname = test.link
				h.Size = 0
			}
			archive := archiveFixture(t, []*tar.Header{h})
			if _, err := extractTarGz(archive, dest); err == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
}

func TestArchiveExtractsFilesAndInternalSymlinks(t *testing.T) {
	archive := archiveFixture(t, []*tar.Header{
		{Name: "pkg/bin/", Typeflag: tar.TypeDir, Mode: 0755},
		{Name: "pkg/bin/tool", Typeflag: tar.TypeReg, Mode: 0755, Size: 4},
		{Name: "pkg/tool", Typeflag: tar.TypeSymlink, Linkname: "bin/tool", Mode: 0777},
	})
	dest := t.TempDir()
	top, err := extractTarGz(archive, dest)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dest, top, "tool"))
	if err != nil || string(data) != "test" {
		t.Fatal("internal link did not work")
	}
}

func TestArchiveCannotFollowPreexistingEscapingSymlink(t *testing.T) {
	dest := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dest, "pkg")); err != nil {
		t.Skip(err)
	}
	archive := archiveFixture(t, []*tar.Header{{Name: "pkg/proof", Typeflag: tar.TypeReg, Mode: 0644, Size: 4}})
	if _, err := extractTarGz(archive, dest); err == nil {
		t.Fatal("archive followed an escaping link")
	}
	if _, err := os.Stat(filepath.Join(outside, "proof")); !os.IsNotExist(err) {
		t.Fatal("archive escaped")
	}
}

func TestVerifyReleaseDigest(t *testing.T) {
	file := filepath.Join(t.TempDir(), "download")
	if err := os.WriteFile(file, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
	asset := Asset{Name: "tool", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("test")))}
	if err := verifyAssetIfPossible(context.Background(), "require", Release{}, asset, file, nil); err != nil {
		t.Fatal(err)
	}
	asset.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("tampered")))
	if err := verifyAssetIfPossible(context.Background(), "auto", Release{}, asset, file, nil); err == nil {
		t.Fatal("digest mismatch accepted")
	}
	asset.Digest = ""
	if err := verifyAssetIfPossible(context.Background(), "require", Release{}, asset, file, nil); err == nil {
		t.Fatal("required verification was skipped")
	}
}
