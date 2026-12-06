package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/identity"
)

const markerName = ".skillhub-install.json"

type marker struct {
	ID    string            `json:"id"`
	Files map[string]string `json:"files"`
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// Verify checks that a replayed task still points to its unmodified files.
func Verify(in contract.Installation) error {
	if !bundle.ValidPath(in.RelativePath) {
		return errors.New("安装路径无效")
	}
	r, err := os.OpenRoot(in.BaseDir)
	if err != nil {
		return err
	}
	defer r.Close()
	b, err := r.ReadFile(path.Join(in.RelativePath, markerName))
	if err != nil {
		return err
	}
	var m marker
	if err = json.Unmarshal(b, &m); err != nil {
		return err
	}
	if m.ID != in.ID {
		return errors.New("安装标记已变化")
	}
	for p, h := range m.Files {
		if !bundle.ValidPath(p) {
			return errors.New("清单路径无效")
		}
		b, er := r.ReadFile(path.Join(in.RelativePath, p))
		if er != nil {
			return er
		}
		if digest(b) != h {
			return errors.New("安装内容已被修改")
		}
	}
	return nil
}

// Install stages a complete directory and keeps an existing directory as backup.
// os.Root confines every filesystem operation, including symlink traversal.
func Install(base, rel string, s contract.Skill, overwrite bool) (contract.Installation, error) {
	if err := bundle.Validate(s); err != nil {
		return contract.Installation{}, err
	}
	if !bundle.ValidPath(rel) {
		return contract.Installation{}, errors.New("无效目标路径")
	}
	if err := os.MkdirAll(base, 0700); err != nil {
		return contract.Installation{}, err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return contract.Installation{}, err
	}
	defer root.Close()
	id := identity.New()
	stage := rel + ".skillhub-" + id
	backup := ""
	m := marker{ID: id, Files: map[string]string{}}
	if err = root.MkdirAll(stage, 0700); err != nil {
		return contract.Installation{}, err
	}
	defer root.RemoveAll(stage)
	for _, f := range s.Files {
		data, err := bundle.Bytes(f)
		if err != nil {
			return contract.Installation{}, err
		}
		name := path.Join(stage, f.Path)
		if err = root.MkdirAll(path.Dir(name), 0700); err != nil {
			return contract.Installation{}, err
		}
		if err = root.WriteFile(name, data, 0600); err != nil {
			return contract.Installation{}, err
		}
		m.Files[f.Path] = digest(data)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return contract.Installation{}, err
	}
	if err = root.WriteFile(path.Join(stage, markerName), b, 0600); err != nil {
		return contract.Installation{}, err
	}
	if _, err = root.Lstat(rel); err == nil {
		if !overwrite {
			return contract.Installation{}, errors.New("目标已存在，请先确认覆盖计划")
		}
		backup = path.Join(".skillhub-backups", bundle.DirectoryName(s.Name)+"-"+id)
		if err = root.MkdirAll(path.Dir(backup), 0700); err != nil {
			return contract.Installation{}, err
		}
		if err = root.Rename(rel, backup); err != nil {
			return contract.Installation{}, err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return contract.Installation{}, err
	}
	if err = root.Rename(stage, rel); err != nil {
		if backup != "" {
			if restoreErr := root.Rename(backup, rel); restoreErr != nil {
				return contract.Installation{}, fmt.Errorf("安装失败 %v，恢复失败 %w", err, restoreErr)
			}
		}
		return contract.Installation{}, err
	}
	return contract.Installation{ID: id, SkillID: s.ID, Name: s.Name, Version: s.Version, Path: filepath.Join(base, filepath.FromSlash(rel)), Hash: bundle.Hash(s), BaseDir: base, RelativePath: rel, BackupPath: backup, UpdatedAt: identity.Now()}, nil
}
func Uninstall(in contract.Installation) error {
	if !bundle.ValidPath(in.RelativePath) {
		return errors.New("安装记录路径无效")
	}
	root, err := os.OpenRoot(in.BaseDir)
	if err != nil {
		return err
	}
	defer root.Close()
	b, err := root.ReadFile(path.Join(in.RelativePath, markerName))
	if err != nil {
		return errors.New("目录不再属于此安装，已停止卸载")
	}
	var m marker
	if err = json.Unmarshal(b, &m); err != nil {
		return err
	}
	if m.ID != in.ID {
		return errors.New("安装标记不匹配，已停止卸载")
	}
	err = fs.WalkDir(root.FS(), in.RelativePath, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("目录含符号链接，已停止卸载")
		}
		rel, e := filepath.Rel(in.RelativePath, p)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if rel == markerName {
			return nil
		}
		want, ok := m.Files[rel]
		if !ok {
			return fmt.Errorf("发现额外文件 %s，请先备份或移除", rel)
		}
		b, e := root.ReadFile(p)
		if e != nil {
			return e
		}
		if digest(b) != want {
			return fmt.Errorf("%s 已被修改，请先备份，避免丢失内容", rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err = root.RemoveAll(in.RelativePath); err != nil {
		return err
	}
	if in.BackupPath != "" {
		if !bundle.ValidPath(in.BackupPath) {
			return errors.New("备份路径无效")
		}
		return root.Rename(in.BackupPath, in.RelativePath)
	}
	return nil
}
