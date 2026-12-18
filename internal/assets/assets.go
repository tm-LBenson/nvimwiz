package assets

import (
	"io/fs"
	bundled "nvimwiz/assets"
)

func Nvim() fs.FS {
	files, err := fs.Sub(bundled.Nvim, "nvim")
	if err != nil {
		panic(err)
	}
	return files
}
