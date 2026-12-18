package install

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func archiveName(name string) (string, error) {
	if strings.Contains(name, "\\") || path.IsAbs(name) {
		return "", fmt.Errorf("unsafe archive path: %q", name)
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") || !filepath.IsLocal(filepath.FromSlash(clean)) {
		return "", fmt.Errorf("unsafe archive path: %q", name)
	}
	return clean, nil
}

func extractTarGz(src, dest string) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", err
	}
	defer gz.Close()
	root, err := os.OpenRoot(dest)
	if err != nil {
		return "", err
	}
	defer root.Close()
	tr := tar.NewReader(gz)
	top := ""
	var total int64
	for count := 0; ; count++ {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if count > 200000 {
			return "", fmt.Errorf("archive contains too many files")
		}
		name, err := archiveName(h.Name)
		if err != nil {
			return "", err
		}
		if name == "." {
			continue
		}
		first := strings.Split(name, "/")[0]
		if top == "" {
			top = first
		} else if first != top {
			return "", fmt.Errorf("archive must contain one top-level folder")
		}
		local := filepath.FromSlash(name)
		mode := os.FileMode(h.Mode) & 0777
		switch h.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(local, mode|0700); err != nil {
				return "", err
			}
		case tar.TypeReg:
			total += h.Size
			if h.Size < 0 || total > 2<<30 {
				return "", fmt.Errorf("archive is too large")
			}
			if err := root.MkdirAll(filepath.Dir(local), 0755); err != nil {
				return "", err
			}
			out, err := root.OpenFile(local, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				return "", err
			}
			_, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return "", copyErr
			}
			if closeErr != nil {
				return "", closeErr
			}
		case tar.TypeSymlink:
			if _, err := archiveName(path.Join(path.Dir(name), h.Linkname)); err != nil || path.IsAbs(h.Linkname) || strings.Contains(h.Linkname, "\\") {
				return "", fmt.Errorf("unsafe archive link: %q", h.Linkname)
			}
			if err := root.MkdirAll(filepath.Dir(local), 0755); err != nil {
				return "", err
			}
			if err := root.Symlink(h.Linkname, local); err != nil {
				return "", err
			}
		case tar.TypeLink:
			target, err := archiveName(h.Linkname)
			if err != nil {
				return "", err
			}
			if err := root.MkdirAll(filepath.Dir(local), 0755); err != nil {
				return "", err
			}
			if err := root.Link(filepath.FromSlash(target), local); err != nil {
				return "", err
			}
		default:
			return "", fmt.Errorf("unsupported archive entry: %s", name)
		}
	}
	if top == "" {
		return "", fmt.Errorf("archive is empty")
	}
	return top, nil
}

func ExtractArchive(src, dest string) (string, error) { return extractTarGz(src, dest) }
