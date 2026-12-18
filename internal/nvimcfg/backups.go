package nvimcfg

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type BackupMeta struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
	Source    string `json:"source"`
	Reason    string `json:"reason"`
}

func BackupsDir() (string, error) {
	root, err := ConfigDirForAppName("nvimwiz")
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "backups"), nil
}

func backupConfig(root, reason string, log func(string)) (string, error) {
	backupRoot, err := BackupsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(backupRoot, 0755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(backupRoot, filepath.Base(root)+"-"+time.Now().Format("20060102-150405")+"-")
	if err != nil {
		return "", err
	}
	meta := BackupMeta{ID: filepath.Base(dir), CreatedAt: time.Now().Format(time.RFC3339), Source: root, Reason: reason}
	if err := writeBackupMeta(dir, meta); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	if err := moveDir(root, filepath.Join(dir, "config")); err != nil {
		return "", err
	}
	if log != nil {
		log("Backed up your previous setup to " + dir)
	}
	return dir, nil
}

func writeBackupMeta(dir string, meta BackupMeta) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "meta.json"), append(data, '\n'), 0644)
}

func moveDir(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	if err := copyDir(src, dst, nil); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func RestoreBackup(id string, log func(string)) error {
	if id == "." || id == ".." || strings.ContainsAny(id, "/\\") {
		return fmt.Errorf("invalid backup name")
	}
	base, err := BackupsDir()
	if err != nil {
		return err
	}
	backup := filepath.Join(base, id)
	meta, ok := readBackupMeta(backup)
	if !ok {
		return fmt.Errorf("backup information is missing")
	}
	root, err := ConfigDirForAppName(filepath.Base(meta.Source))
	if err != nil {
		return err
	}
	if root != meta.Source {
		return fmt.Errorf("backup belongs to another config location: %s", meta.Source)
	}
	src := filepath.Join(backup, "config")
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return fmt.Errorf("backup files are missing")
	}
	stage, err := os.MkdirTemp(filepath.Dir(root), ".nvimwiz-restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := copyDir(src, stage, nil); err != nil {
		return err
	}
	previous := ""
	if _, err := os.Lstat(root); err == nil {
		previous, err = backupConfig(root, "before-restore", log)
		if err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(stage, root); err != nil {
		if previous != "" {
			if restoreErr := moveDir(filepath.Join(previous, "config"), root); restoreErr != nil {
				return fmt.Errorf("restore failed: %w; previous setup is at %s", err, previous)
			}
		}
		return err
	}
	if log != nil {
		log("Restored " + root)
	}
	return nil
}
