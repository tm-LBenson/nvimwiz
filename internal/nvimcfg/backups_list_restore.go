package nvimcfg

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
)

type Backup struct {
	ID        string
	CreatedAt string
	Source    string
	Reason    string
	Path      string
}

func ListBackups() ([]Backup, error) {
	backupRoot, err := BackupsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(backupRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Backup{}, nil
		}
		return nil, err
	}
	items := []Backup{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		p := filepath.Join(backupRoot, id)
		meta, ok := readBackupMeta(p)
		if ok {
			items = append(items, Backup{
				ID:        meta.ID,
				CreatedAt: meta.CreatedAt,
				Source:    meta.Source,
				Reason:    meta.Reason,
				Path:      p,
			})
			continue
		}
		items = append(items, Backup{ID: id, Path: p})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID > items[j].ID })
	return items, nil
}
