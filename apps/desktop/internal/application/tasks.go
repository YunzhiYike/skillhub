package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillhub/apps/desktop/internal/filesystem"
	"skillhub/apps/desktop/internal/startup"
	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/identity"
)

func (e *Engine) Plan(in contract.ApplyRequest) ([]contract.ApplyTarget, error) {
	if in.Scope != "project" && in.Scope != "global" {
		return nil, errors.New("请选择应用范围")
	}
	if len(in.SkillIDs) == 0 || len(in.ChannelIDs) == 0 || (in.Scope == "project" && len(in.ProjectIDs) == 0) {
		return nil, errors.New("请选择技能、渠道和目标项目")
	}
	if len(in.SkillIDs)*len(in.ChannelIDs)*max(1, len(in.ProjectIDs)) > 1000 {
		return nil, errors.New("单次最多应用到 1000 个位置")
	}
	projects := in.ProjectIDs
	if in.Scope == "global" {
		projects = []string{""}
	}
	out := []contract.ApplyTarget{}
	paths := map[string]bool{}
	var installations []contract.Installation
	if err := e.Store.List(e.ctx, "installations", &installations); err != nil {
		return nil, err
	}
	for _, sid := range in.SkillIDs {
		var s contract.Skill
		if err := e.Store.Get(e.ctx, "skills", sid, &s); err != nil {
			return nil, err
		}
		for _, pid := range projects {
			for _, cid := range in.ChannelIDs {
				var c contract.Channel
				if err := e.Store.Get(e.ctx, "channels", cid, &c); err != nil {
					return nil, err
				}
				target := contract.ApplyTarget{SkillID: sid, SkillName: s.Name, ProjectID: pid, ChannelID: cid, Scope: in.Scope, Status: "new"}
				base := c.Path
				rel := bundle.DirectoryName(s.Name)
				if in.Scope == "project" {
					var p contract.Project
					if err := e.Store.Get(e.ctx, "projects", pid, &p); err != nil {
						return nil, err
					}
					base = p.Path
					rel = filepath.Join(filepath.FromSlash(c.ProjectDir), bundle.DirectoryName(s.Name))
					if c.ProjectDir == "" {
						target.Status = "unsupported"
						target.Reason = "渠道未配置项目安装目录"
					}
				} else if c.Path == "" {
					target.Status = "unsupported"
					target.Reason = "渠道未配置全局安装目录"
				}
				target.Path = filepath.Join(base, rel)
				if in.Scope == "global" {
					target.StartupNote = "安装后需将启动规则粘贴到渠道全局 User Rules；尚不能确认每次对话自动加载"
					if c.AutoLoadMode == "file" {
						target.StartupFile, target.StartupNote = c.StartupFile, "同时写入每次新会话加载的全局规则；现有对话需重新开启"
						installed := contract.Installation{SkillID: s.ID, ChannelID: c.ID, Scope: "global", Path: target.Path}
						for _, old := range installations {
							if old.Path == target.Path && old.ChannelID == c.ID {
								installed = old
								break
							}
						}
						text, checkErr := startupText(installed, s)
						if checkErr == nil && installed.StartupFile != "" && installed.StartupFile != c.StartupFile {
							checkErr = errors.New("启动规则位置已变更，请先卸载旧安装")
						}
						if checkErr == nil {
							_, checkErr = startup.Prepare(c.StartupFile, startup.Key(installed), text, installed.StartupHash, startup.Budget(c.ID))
						}
						if checkErr != nil {
							target.Status, target.Reason = "error", checkErr.Error()
						}
					}
				}
				if paths[target.Path] {
					return nil, errors.New("多个目标指向同一路径，请检查渠道目录配置")
				}
				paths[target.Path] = true
				if len(s.Channels) > 0 && !contains(s.Channels, cid) {
					target.Status = "unsupported"
					target.Reason = "此 Skill 未声明兼容该渠道"
				}
				if target.Status == "new" {
					if _, err := os.Lstat(target.Path); err == nil {
						target.Status = "conflict"
						target.Reason = "目录已存在，覆盖时将保留备份"
					} else if !errors.Is(err, os.ErrNotExist) {
						target.Status = "error"
						target.Reason = err.Error()
					}
				}
				out = append(out, target)
			}
		}
	}
	return out, nil
}
func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
func (e *Engine) QueueApply(in contract.ApplyRequest) (contract.Task, error) {
	plan, err := e.Plan(in)
	if err != nil {
		return contract.Task{}, err
	}
	for _, t := range plan {
		if t.Status == "conflict" && !in.Overwrite {
			return contract.Task{}, errors.New("存在冲突，请先勾选覆盖确认")
		}
	}
	return e.enqueue("apply", fmt.Sprintf("将 %d 个 Skills 应用到 %d 个位置", len(in.SkillIDs), len(plan)), job{Kind: "apply", Apply: in})
}
func (e *Engine) QueueSync() (contract.Task, error) {
	_, token := e.Cloud.Config()
	if token == "" {
		return contract.Task{}, errors.New("请先登录云端账号")
	}
	var tasks []contract.Task
	if err := e.Store.List(e.ctx, "tasks", &tasks); err != nil {
		return contract.Task{}, err
	}
	for _, t := range tasks {
		if t.Kind == "sync" && (t.Status == "queued" || t.Status == "running") {
			return t, nil
		}
	}
	return e.enqueue("sync", "同步 Skills 到云端", job{Kind: "sync"})
}
func (e *Engine) enqueue(kind, title string, j job) (contract.Task, error) {
	t := contract.Task{ID: identity.New(), Kind: kind, Title: title, Status: "queued", Items: []contract.TaskItem{}, CreatedAt: identity.Now(), UpdatedAt: identity.Now()}
	if err := e.Store.Put(e.ctx, "jobs", t.ID, j); err != nil {
		return t, err
	}
	if err := e.Store.Put(e.ctx, "tasks", t.ID, t); err != nil {
		return t, err
	}
	select {
	case e.wake <- struct{}{}:
	default:
	}
	e.changed("tasks")
	return t, nil
}
func (e *Engine) task(t *contract.Task) {
	t.UpdatedAt = identity.Now()
	if err := e.Store.Put(e.ctx, "tasks", t.ID, t); err != nil {
		t.Error = err.Error()
	}
	e.changed("tasks")
}
func (e *Engine) worker() {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-e.wake:
		case <-tick.C:
		}
		var ts []contract.Task
		if err := e.Store.List(e.ctx, "tasks", &ts); err != nil {
			continue
		}
		for i := len(ts) - 1; i >= 0; i-- {
			t := ts[i]
			if t.Status != "queued" {
				continue
			}
			if e.ctx.Err() != nil {
				return
			}
			var j job
			if err := e.Store.Get(e.ctx, "jobs", t.ID, &j); err != nil {
				t.Status = "failed"
				t.Error = err.Error()
				e.task(&t)
				continue
			}
			claimed, claimErr := e.Store.ClaimTask(e.ctx, t.ID)
			if claimErr != nil || !claimed {
				continue
			}
			ctx, cancel := context.WithCancel(e.ctx)
			e.taskMu.Lock()
			e.cancels[t.ID] = cancel
			e.taskMu.Unlock()
			t.Status = "running"
			t.Error = ""
			e.task(&t)
			var err error
			if j.Kind == "apply" {
				err = e.apply(ctx, &t, j.Apply)
			} else if j.Kind == "sync" {
				err = e.sync(ctx, &t)
			} else if j.Kind == "ai-optimize" {
				err = e.optimize(ctx, &t, j)
			} else if j.Kind == "project-scan" {
				err = e.scanProject(ctx, &t, j)
			} else if j.Kind == "ai-project-rules" {
				err = e.generateProjectRules(ctx, &t, j)
			} else {
				err = errors.New("未知任务类型")
			}
			cancel()
			e.taskMu.Lock()
			delete(e.cancels, t.ID)
			e.taskMu.Unlock()
			if e.ctx.Err() != nil {
				t.Status = "queued"
				if strings.HasPrefix(t.Kind, "ai-") {
					t.Status, t.Error = "failed", "AI 请求已中断，请手动重试"
				}
				e.task(&t)
				return
			}
			if err != nil {
				t.Status = "failed"
				if errors.Is(err, context.Canceled) {
					t.Status = "cancelled"
				}
				t.Error = err.Error()
			} else {
				failed := 0
				for _, it := range t.Items {
					if it.Status == "failed" {
						failed++
					}
				}
				if failed > 0 {
					t.Status = "partial"
					if failed == len(t.Items) {
						t.Status = "failed"
					}
					t.Error = fmt.Sprintf("%d 项失败，可查看详情后重试", failed)
				} else {
					t.Status = "completed"
				}
				t.Progress = 100
			}
			e.notifyTask(t)
			e.task(&t)
		}
	}
}
func (e *Engine) notifyTask(t contract.Task) {
	if t.Kind == "sync" && t.Status == "completed" {
		// Reuse persisted history so restarts and existing workspaces do not
		// produce another success notification. Failures are never deduplicated.
		var notices []contract.Notification
		if err := e.Store.List(e.ctx, "notifications", &notices); err != nil {
			slog.Error("check sync success notification", "error", err)
			return
		}
		for _, n := range notices {
			if n.Kind == "sync" && strings.TrimSpace(n.Body) == "completed" {
				return
			}
		}
	}
	e.localNotice(map[string]string{"apply": "installation", "sync": "sync", "ai-optimize": "ai", "ai-project-rules": "ai", "project-scan": "project"}[t.Kind], t.Title, t.Status+" "+t.Error, t.ID)
}
func (e *Engine) apply(ctx context.Context, t *contract.Task, in contract.ApplyRequest) error {
	e.op.Lock()
	defer e.op.Unlock()
	plan, err := e.Plan(in)
	if err != nil {
		return err
	}
	t.Items = make([]contract.TaskItem, len(plan))
	for i, p := range plan {
		t.Items[i] = contract.TaskItem{Label: p.SkillName + " → " + p.ChannelID + " / " + p.Path, Status: "queued"}
	}
	e.task(t)
	var installed []contract.Installation
	if err = e.Store.List(ctx, "installations", &installed); err != nil {
		return err
	}
	for i, p := range plan {
		if err = ctx.Err(); err != nil {
			return err
		}
		it := &t.Items[i]
		if p.Status == "unsupported" || p.Status == "error" {
			it.Status = "failed"
			it.Error = p.Reason
		} else {
			var s contract.Skill
			if err = e.Store.Get(ctx, "skills", p.SkillID, &s); err != nil {
				return err
			}
			var c contract.Channel
			if err = e.Store.Get(ctx, "channels", p.ChannelID, &c); err != nil {
				return err
			}
			base := c.Path
			rel := bundle.DirectoryName(s.Name)
			if p.Scope == "project" {
				var project contract.Project
				if err = e.Store.Get(ctx, "projects", p.ProjectID, &project); err != nil {
					return err
				}
				base = project.Path
				rel = filepath.Join(filepath.FromSlash(c.ProjectDir), bundle.DirectoryName(s.Name))
			}
			var previous *contract.Installation
			for n := range installed {
				if installed[n].Path == p.Path {
					previous = &installed[n]
					break
				}
			}
			// Replaying an interrupted task must not reinstall an already committed target.
			if previous != nil && previous.Hash == s.Hash && filesystem.Verify(*previous) == nil {
				it.Status = "completed"
			} else {
				result, installErr := filesystem.Install(base, filepath.ToSlash(rel), s, in.Overwrite)
				if installErr != nil {
					it.Status = "failed"
					it.Error = installErr.Error()
				} else {
					result.ProjectID = p.ProjectID
					result.ChannelID = p.ChannelID
					result.Scope = p.Scope
					if p.Scope == "global" {
						result.ActivationStatus = "pending"
					}
					rollback := result
					previousID := ""
					if previous != nil {
						previousID = previous.ID
						result.BackupPath = previous.BackupPath
						result.StartupFile, result.StartupKey, result.StartupHash = previous.StartupFile, previous.StartupKey, previous.StartupHash
					}
					if err = e.Store.ReplaceInstallation(ctx, previousID, result); err != nil {
						if rollbackErr := filesystem.Uninstall(rollback); rollbackErr != nil {
							return fmt.Errorf("记录失败：%v；回滚失败：%w", err, rollbackErr)
						}
						return err
					}
					s.LastUsedAt = identity.Now()
					if err = e.Store.Put(ctx, "skills", s.ID, s); err != nil {
						return err
					}
					it.Status = "completed"
					installed = append(installed, result)
				}
			}
			if it.Status == "completed" && p.Scope == "global" {
				var current contract.Installation
				if err := e.Store.List(ctx, "installations", &installed); err != nil {
					return err
				}
				for _, item := range installed {
					if item.Path == p.Path && item.ChannelID == p.ChannelID {
						current = item
						break
					}
				}
				if current.ID == "" {
					return errors.New("缺少全局安装记录")
				}
				if activationErr := e.activateGlobal(ctx, &current, s, c); activationErr != nil {
					current.ActivationStatus, current.StartupError = "error", activationErr.Error()
					if err := e.Store.Put(ctx, "installations", current.ID, current); err != nil {
						return err
					}
					it.Status, it.Error = "failed", "技能文件已安装，但启动规则未配置成功："+activationErr.Error()
				} else if current.ActivationStatus == "manual" {
					it.Label += "（待配置全局 User Rules）"
				}
			}
		}
		t.Progress = (i + 1) * 100 / max(1, len(plan))
		e.task(t)
	}
	return nil
}
func (e *Engine) Uninstall(id string) error {
	e.op.Lock()
	defer e.op.Unlock()
	var in contract.Installation
	if err := e.Store.Get(e.ctx, "installations", id, &in); err != nil {
		return err
	}
	var change *startup.Change
	if in.Scope == "global" && in.StartupFile != "" {
		if err := filesystem.Verify(in); err != nil {
			return err
		}
		var err error
		expected, err := pendingStartupHash(in)
		if err != nil {
			return err
		}
		if expected != "" {
			change, err = startup.Prepare(in.StartupFile, in.StartupKey, "", expected, 0)
			if err != nil {
				return err
			}
			if err := change.Apply(); err != nil {
				return err
			}
		}
	}
	if err := filesystem.Uninstall(in); err != nil {
		if change != nil {
			if rollbackErr := change.Rollback(); rollbackErr != nil {
				return fmt.Errorf("卸载失败：%v；启动规则恢复失败：%w", err, rollbackErr)
			}
		}
		return err
	}
	err := e.Store.Delete(e.ctx, "installations", id)
	e.changed("installations")
	return err
}
func (e *Engine) RetryTask(id string) error {
	var t contract.Task
	if err := e.Store.Get(e.ctx, "tasks", id, &t); err != nil {
		return err
	}
	if t.Status != "failed" && t.Status != "partial" && t.Status != "cancelled" {
		return errors.New("只能重试失败或取消的任务")
	}
	t.Status = "queued"
	t.Error = ""
	e.task(&t)
	select {
	case e.wake <- struct{}{}:
	default:
	}
	return nil
}
func (e *Engine) CancelTask(id string) error {
	e.taskMu.Lock()
	cancel := e.cancels[id]
	e.taskMu.Unlock()
	if cancel != nil {
		cancel()
		return nil
	}
	var t contract.Task
	if err := e.Store.Get(e.ctx, "tasks", id, &t); err != nil {
		return err
	}
	if t.Status == "queued" {
		t.Status = "cancelled"
		e.task(&t)
	}
	return nil
}
