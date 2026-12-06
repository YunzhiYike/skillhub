package application

import (
	"context"
	"errors"

	"skillhub/apps/desktop/internal/cloud"
	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/identity"
)

func (e *Engine) sync(ctx context.Context, t *contract.Task) error {
	e.op.Lock()
	defer e.op.Unlock()
	var remote []contract.SyncRecord
	if err := e.Cloud.Do(ctx, "GET", "/sync", nil, &remote); err != nil {
		return err
	}
	var locals []contract.Skill
	if err := e.Store.List(ctx, "skills", &locals); err != nil {
		return err
	}
	rs := map[string]contract.SyncRecord{}
	ls := map[string]bool{}
	for _, r := range remote {
		rs[r.Skill.ID] = r
	}
	t.Items = []contract.TaskItem{}
	for _, s := range locals {
		if err := ctx.Err(); err != nil {
			return err
		}
		ls[s.ID] = true
		item := contract.TaskItem{Label: s.Name, Status: "completed"}
		r, exists := rs[s.ID]
		if exists && r.Skill.Hash == s.Hash {
			s.CloudRevision = r.Revision
			s.SyncStatus = "synced"
			if err := e.Store.Put(ctx, "skills", s.ID, s); err != nil {
				return err
			}
		} else if exists && s.CloudRevision != r.Revision {
			if s.SyncStatus == "synced" {
				if err := e.useRemote(r); err != nil {
					return err
				}
			} else {
				if err := e.conflict(s, r); err != nil {
					return err
				}
				item.Status = "failed"
				item.Error = "本地与云端同时修改，请处理冲突"
			}
		} else {
			var pushed contract.SyncRecord
			err := e.Cloud.Do(ctx, "POST", "/sync", contract.SyncPush{Skill: s, ExpectedRevision: s.CloudRevision}, &pushed)
			if err != nil {
				var ce *cloud.Error
				if errors.As(err, &ce) && ce.Status == 409 {
					var latest []contract.SyncRecord
					if er := e.Cloud.Do(ctx, "GET", "/sync", nil, &latest); er != nil {
						return er
					}
					for _, r := range latest {
						if r.Skill.ID == s.ID {
							if er := e.conflict(s, r); er != nil {
								return er
							}
						}
					}
				}
				item.Status = "failed"
				item.Error = err.Error()
			} else {
				s.CloudRevision = pushed.Revision
				s.SyncStatus = "synced"
				if err = e.Store.Put(ctx, "skills", s.ID, s); err != nil {
					return err
				}
			}
		}
		t.Items = append(t.Items, item)
		t.Progress = len(t.Items) * 100 / max(1, len(locals)+len(remote))
		e.task(t)
	}
	for _, r := range remote {
		if ls[r.Skill.ID] {
			continue
		}
		var ignored bool
		if e.Store.Get(ctx, "ignored", r.Skill.ID, &ignored) == nil && ignored {
			continue
		}
		if err := e.useRemote(r); err != nil {
			return err
		}
		t.Items = append(t.Items, contract.TaskItem{Label: r.Skill.Name + " · 云端 → 本地", Status: "completed"})
		e.task(t)
	}
	e.mu.Lock()
	e.lastSync = identity.Now()
	e.connected = true
	e.mu.Unlock()
	return e.RefreshCloud()
}
func (e *Engine) useRemote(r contract.SyncRecord) error {
	s := r.Skill
	s.CloudRevision = r.Revision
	s.SyncStatus = "synced"
	if err := bundle.Validate(s); err != nil {
		return err
	}
	s.Hash = bundle.Hash(s)
	if err := e.writeLibrary(s); err != nil {
		return err
	}
	if err := e.Store.Put(e.ctx, "versions", s.ID+":"+s.Hash, s); err != nil {
		return err
	}
	return e.Store.Put(e.ctx, "skills", s.ID, s)
}
func (e *Engine) conflict(local contract.Skill, remote contract.SyncRecord) error {
	local.SyncStatus = "conflict"
	if err := e.Store.Put(e.ctx, "skills", local.ID, local); err != nil {
		return err
	}
	return e.Store.Put(e.ctx, "conflicts", local.ID, contract.Conflict{ID: local.ID, Local: local, Remote: remote})
}
func (e *Engine) Conflicts() ([]contract.Conflict, error) {
	out := []contract.Conflict{}
	err := e.Store.List(e.ctx, "conflicts", &out)
	return out, err
}
func (e *Engine) ResolveConflict(id, choice string) error {
	var c contract.Conflict
	if err := e.Store.Get(e.ctx, "conflicts", id, &c); err != nil {
		return err
	}
	switch choice {
	case "remote":
		if err := e.useRemote(c.Remote); err != nil {
			return err
		}
	case "local":
		c.Local.CloudRevision = c.Remote.Revision
		c.Local.SyncStatus = "pending"
		if err := e.Store.Put(e.ctx, "skills", id, c.Local); err != nil {
			return err
		}
	case "both":
		copy := c.Local
		copy.ID = identity.New()
		copy.Name += "-local"
		copy.CloudRevision = 0
		if _, err := e.SaveSkill(copy); err != nil {
			return err
		}
		if err := e.useRemote(c.Remote); err != nil {
			return err
		}
	default:
		return errors.New("无效冲突处理方式")
	}
	if err := e.Store.Delete(e.ctx, "conflicts", id); err != nil {
		return err
	}
	_, err := e.QueueSync()
	return err
}
