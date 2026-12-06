package application

import (
	"errors"
	"os"
	"path"
	"path/filepath"

	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/identity"
)

// Library contents are immutable by hash; SQLite selects the current snapshot.
func (e *Engine) writeLibrary(s contract.Skill) error {
	if err := bundle.Validate(s); err != nil {
		return err
	}
	base := filepath.Join(e.DataDir, "library", s.ID)
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	r, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer r.Close()
	hash := bundle.Hash(s)
	if info, er := r.Stat(hash); er == nil && info.IsDir() {
		return nil
	} else if er != nil && !errors.Is(er, os.ErrNotExist) {
		return er
	}
	stage := ".stage-" + identity.New()
	if err = r.Mkdir(stage, 0700); err != nil {
		return err
	}
	defer r.RemoveAll(stage)
	for _, f := range s.Files {
		p := path.Join(stage, f.Path)
		if err = r.MkdirAll(path.Dir(p), 0700); err != nil {
			return err
		}
		b, er := bundle.Bytes(f)
		if er != nil {
			return er
		}
		if err = r.WriteFile(p, b, 0600); err != nil {
			return err
		}
	}
	return r.Rename(stage, hash)
}

func (e *Engine) SavePublicationDraft(id string) (contract.Publication, error) {
	var s contract.Skill
	if err := e.Store.Get(e.ctx, "skills", id, &s); err != nil {
		return contract.Publication{}, err
	}
	p := contract.Publication{ID: "draft-" + id, SkillID: id, Name: s.Name, Description: s.Description, Version: s.Version, Status: "draft", Author: s.Author, CreatedAt: identity.Now(), Skill: &s}
	err := e.Store.Put(e.ctx, "publication-drafts", p.ID, p)
	e.changed("publications")
	return p, err
}
