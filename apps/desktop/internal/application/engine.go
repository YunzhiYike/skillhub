package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
	"skillhub/apps/desktop/internal/channel"
	"skillhub/apps/desktop/internal/cloud"
	"skillhub/apps/desktop/internal/platform"
	"skillhub/apps/desktop/internal/repository"
	"skillhub/apps/desktop/internal/startup"
	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/demo"
	"skillhub/internal/identity"
)

type Engine struct {
	Store     *repository.Store
	Cloud     *cloud.Client
	Vault     platform.Credentials
	DataDir   string
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	mu        sync.RWMutex
	op        sync.Mutex
	aiMu      sync.Mutex
	settings  contract.Settings
	user      *contract.User
	connected bool
	lastSync  string
	emit      func(string)
	wake      chan struct{}
	taskMu    sync.Mutex
	cancels   map[string]context.CancelFunc
}
type job struct {
	Project         contract.Project               `json:"project,omitempty"`
	ProjectRules    contract.ProjectRulesRequest   `json:"projectRules,omitempty"`
	ProjectScan     contract.ProjectScan           `json:"projectScan,omitempty"`
	ProjectEvidence []contract.ProjectEvidence     `json:"projectEvidence,omitempty"`
	Optimization    contract.AIOptimizationRequest `json:"optimization,omitempty"`
	AIConfig        contract.AIConfig              `json:"aiConfig,omitempty"`
	Kind            string                         `json:"kind"`
	Apply           contract.ApplyRequest          `json:"apply"`
	SkillIDs        []string                       `json:"skillIds"`
}

func New(ctx context.Context, dir string, examples bool, emit func(string)) (*Engine, error) {
	return Open(ctx, dir, examples, emit, platform.SystemCredentials{})
}

func Open(ctx context.Context, dir string, examples bool, emit func(string), vault platform.Credentials) (*Engine, error) {
	ctx, cancel := context.WithCancel(ctx)
	store, err := repository.Open(ctx, filepath.Join(dir, "local.db"))
	if err != nil {
		cancel()
		return nil, err
	}
	initializedOK := false
	defer func() {
		if !initializedOK {
			cancel()
			_ = store.Close(context.Background())
		}
	}()
	host, _ := os.Hostname()
	e := &Engine{Store: store, DataDir: dir, ctx: ctx, cancel: cancel, emit: emit, wake: make(chan struct{}, 1), cancels: map[string]context.CancelFunc{}, settings: contract.Settings{Theme: "system", CloudURL: cloud.DefaultURL, DeviceName: host}}
	e.Vault = vault
	if base := os.Getenv("SKILLHUB_CLOUD_URL"); base != "" {
		e.settings.CloudURL = base
	}
	if err = store.Get(ctx, "settings", "current", &e.settings); err != nil && !errors.Is(err, repository.ErrNotFound) {
		cancel()
		return nil, err
	}
	token, _ := e.Vault.Get(e.settings.CloudURL)
	e.Cloud = cloud.New(e.settings.CloudURL, token)
	if token != "" {
		var u contract.User
		if er := store.Get(ctx, "account", e.settings.CloudURL, &u); er == nil {
			e.user = &u
		}
	}
	home, _ := os.UserHomeDir()
	for _, c := range channel.Defaults(home) {
		if err = store.EnsureChannel(ctx, c); err != nil {
			return nil, err
		}
	}
	var initialized bool
	err = store.Get(ctx, "meta", "initialized", &initialized)
	if errors.Is(err, repository.ErrNotFound) {
		if examples {
			starters := demo.Skills()
			for i := len(starters) - 1; i >= 0; i-- {
				s := starters[i]
				if _, err = e.SaveSkill(s); err != nil {
					return nil, err
				}
			}
			projectNames := []string{"web-console", "mobile-app", "ai-agent", "docs-site", "data-pipeline", "infra-tools"}
			for i := len(projectNames) - 1; i >= 0; i-- {
				n := projectNames[i]
				p := filepath.Join(dir, "examples", "projects", n)
				if err = os.MkdirAll(p, 0700); err != nil {
					return nil, err
				}
				if _, err = e.SaveProject(contract.Project{Name: n, Path: p, Channels: []string{"codex", "cursor", "claude"}}); err != nil {
					return nil, err
				}
			}
		}
		if err = store.Put(ctx, "meta", "initialized", true); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	var tasks []contract.Task
	if err = store.List(ctx, "tasks", &tasks); err != nil {
		return nil, err
	}
	for _, t := range tasks {
		if t.Status == "running" {
			t.Status = "queued"
			t.Error = "上次运行中断，等待恢复"
			if strings.HasPrefix(t.Kind, "ai-") {
				t.Status, t.Error = "failed", "上次 AI 请求中断，请手动重试，避免重复调用"
			}
			if err = store.Put(ctx, "tasks", t.ID, t); err != nil {
				return nil, err
			}
		}
	}
	initializedOK = true
	e.wg.Add(3)
	go func() { defer e.wg.Done(); e.worker() }()
	go func() {
		defer e.wg.Done()
		e.Cloud.Watch(ctx, func(_ contract.Event) {
			if er := e.RefreshCloud(); er != nil {
				slog.Debug("refresh notification", "error", er)
			}
		})
	}()
	go func() { defer e.wg.Done(); e.background() }()
	return e, nil
}
func (e *Engine) Close() error { e.cancel(); e.wg.Wait(); return e.Store.Close(context.Background()) }
func (e *Engine) changed(kind string) {
	if e.emit != nil {
		e.emit(kind)
	}
}
func (e *Engine) Snapshot() (contract.Snapshot, error) {
	s := contract.Snapshot{Skills: []contract.Skill{}, Projects: []contract.Project{}, Channels: []contract.Channel{}, Installations: []contract.Installation{}, Tasks: []contract.Task{}, Notifications: []contract.Notification{}, Publications: []contract.Publication{}, DataDir: e.DataDir}
	for _, item := range []struct {
		kind string
		dst  any
	}{{"skills", &s.Skills}, {"projects", &s.Projects}, {"channels", &s.Channels}, {"installations", &s.Installations}, {"tasks", &s.Tasks}, {"notifications", &s.Notifications}} {
		if err := e.Store.List(e.ctx, item.kind, item.dst); err != nil {
			return s, err
		}
	}
	var err error
	s.Categories, err = e.categories(s.Skills)
	if err != nil {
		return s, err
	}
	for i := range s.Installations {
		in := &s.Installations[i]
		if in.Scope == "global" && in.ActivationStatus == "enabled" {
			if err := startup.Verify(in.StartupFile, in.StartupKey, in.StartupHash); err != nil {
				in.ActivationStatus, in.StartupError = "error", err.Error()
			}
		}
	}
	channelOrder := map[string]int{"codex": 0, "cursor": 1, "claude": 2, "devin": 3, "deepseek": 4, "wordbuy": 5, "kimi": 6, "gemini": 7}
	sort.SliceStable(s.Channels, func(i, j int) bool { return channelOrder[s.Channels[i].ID] < channelOrder[s.Channels[j].ID] })
	e.mu.RLock()
	userID := ""
	if e.user != nil {
		userID = e.user.ID
	}
	s.Settings = e.settings
	s.User = e.user
	s.CloudConnected = e.connected
	s.LastSync = e.lastSync
	e.mu.RUnlock()
	var drafts []contract.Publication
	if err := e.Store.List(e.ctx, "publication-drafts", &drafts); err != nil {
		return s, err
	}
	s.Publications = append(s.Publications, drafts...)
	if userID != "" {
		var ns []contract.Notification
		if err := e.Store.List(e.ctx, "cloud-notifications-"+userID, &ns); err != nil {
			return s, err
		}
		s.Notifications = append(s.Notifications, ns...)
		var ps []contract.Publication
		if err := e.Store.List(e.ctx, "publications-"+userID, &ps); err != nil {
			return s, err
		}
		s.Publications = append(s.Publications, ps...)
	}
	sort.Slice(s.Publications, func(i, j int) bool { return s.Publications[i].CreatedAt > s.Publications[j].CreatedAt })
	sort.Slice(s.Notifications, func(i, j int) bool { return s.Notifications[i].CreatedAt > s.Notifications[j].CreatedAt })
	return s, nil
}
func (e *Engine) SaveSkill(s contract.Skill) (contract.Skill, error) {
	e.op.Lock()
	defer e.op.Unlock()
	return e.saveSkill(s)
}

func (e *Engine) saveSkill(s contract.Skill) (contract.Skill, error) {
	if s.ID == "" {
		s.ID = identity.New()
	}
	if len(s.ID) > 128 || strings.ContainsAny(s.ID, "/\\") {
		return s, errors.New("无效技能标识")
	}
	if err := bundle.Validate(s); err != nil {
		return s, err
	}
	var old contract.Skill
	err := e.Store.Get(e.ctx, "skills", s.ID, &old)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return s, err
	}
	if err == nil {
		s.CloudRevision = old.CloudRevision
		s.Source = old.Source
		s.LastUsedAt = old.LastUsedAt
	}
	if s.Source == "" {
		s.Source = "personal"
	}
	if s.Category == "" {
		s.Category = "开发工具"
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Channels == nil {
		s.Channels = []string{"codex", "cursor", "claude", "devin"}
	}
	s.UpdatedAt = identity.Now()
	s.Hash = bundle.Hash(s)
	if s.Hash == old.Hash {
		s.SyncStatus = old.SyncStatus
	} else {
		s.SyncStatus = "pending"
	}
	if err = e.writeLibrary(s); err != nil {
		return s, err
	}
	if err = e.Store.Put(e.ctx, "versions", s.ID+":"+s.Hash, s); err != nil {
		return s, err
	}
	if err = e.Store.Put(e.ctx, "skills", s.ID, s); err != nil {
		return s, err
	}
	_ = e.Store.Delete(e.ctx, "ignored", s.ID)
	e.changed("skills")
	return s, nil
}
func (e *Engine) DeleteSkills(ids []string) error {
	var installs []contract.Installation
	if err := e.Store.List(e.ctx, "installations", &installs); err != nil {
		return err
	}
	for _, id := range ids {
		for _, in := range installs {
			if in.SkillID == id {
				return errors.New("技能仍有应用位置，请先卸载后再删除")
			}
		}
	}
	for _, id := range ids {
		if err := e.Store.Put(e.ctx, "ignored", id, true); err != nil {
			return err
		}
		if err := e.Store.Delete(e.ctx, "skills", id); err != nil {
			return err
		}
	}
	e.changed("skills")
	return nil
}
func (e *Engine) Favorite(id string, value bool) error {
	e.op.Lock()
	defer e.op.Unlock()
	var s contract.Skill
	if err := e.Store.Get(e.ctx, "skills", id, &s); err != nil {
		return err
	}
	s.Favorite = value
	err := e.Store.Put(e.ctx, "skills", id, s)
	e.changed("skills")
	return err
}
func (e *Engine) Versions(id string) ([]contract.Skill, error) {
	var all []contract.Skill
	if err := e.Store.List(e.ctx, "versions", &all); err != nil {
		return nil, err
	}
	out := []contract.Skill{}
	for _, s := range all {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out, nil
}
func (e *Engine) Import(p string) (contract.Skill, error) {
	var files []contract.File
	var err error
	info, err := os.Stat(p)
	if err != nil {
		return contract.Skill{}, err
	}
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	if info.IsDir() {
		name = filepath.Base(p)
		files, err = bundle.ReadDirectory(p)
	} else {
		files, err = bundle.ReadZIP(p)
	}
	if err != nil {
		return contract.Skill{}, err
	}
	s := contract.Skill{Name: name, Description: "从本地导入的 AI Skill", Version: "1.0.0", Category: "开发工具", Source: "import", Files: files}
	for _, f := range files {
		if f.Path == "SKILL.md" && strings.HasPrefix(f.Content, "---\n") {
			parts := strings.SplitN(f.Content, "---", 3)
			if len(parts) == 3 {
				var meta struct {
					Name        string   `yaml:"name"`
					Description string   `yaml:"description"`
					Version     string   `yaml:"version"`
					Tags        []string `yaml:"tags"`
				}
				if err = yaml.Unmarshal([]byte(parts[1]), &meta); err != nil {
					return s, fmt.Errorf("SKILL.md 元数据无效：%w", err)
				}
				if meta.Name != "" {
					s.Name = meta.Name
				}
				if meta.Description != "" {
					s.Description = meta.Description
				}
				if meta.Version != "" {
					s.Version = meta.Version
				}
				s.Tags = meta.Tags
			}
		}
	}
	return e.SaveSkill(s)
}
func (e *Engine) Export(id, p string) error {
	var s contract.Skill
	if err := e.Store.Get(e.ctx, "skills", id, &s); err != nil {
		return err
	}
	b, err := bundle.ZIP(s)
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0600)
}
func (e *Engine) SaveProject(p contract.Project) (contract.Project, error) {
	if strings.TrimSpace(p.Name) == "" {
		return p, errors.New("请填写项目名称")
	}
	abs, err := filepath.Abs(p.Path)
	if err != nil {
		return p, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return p, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return p, err
	}
	if !info.IsDir() {
		return p, errors.New("请选择项目文件夹")
	}
	p.Path = abs
	var all []contract.Project
	if err = e.Store.List(e.ctx, "projects", &all); err != nil {
		return p, err
	}
	for _, old := range all {
		if old.Path == abs && old.ID != p.ID {
			return p, errors.New("此目录已经添加为项目")
		}
	}
	if p.ID == "" {
		p.ID = identity.New()
	}
	if p.Channels == nil {
		p.Channels = []string{"codex", "cursor", "claude", "devin"}
	}
	p.UpdatedAt = identity.Now()
	err = e.Store.Put(e.ctx, "projects", p.ID, p)
	e.changed("projects")
	return p, err
}
func (e *Engine) DeleteProject(id string) error {
	var all []contract.Installation
	if err := e.Store.List(e.ctx, "installations", &all); err != nil {
		return err
	}
	for _, in := range all {
		if in.ProjectID == id {
			return errors.New("项目仍有已应用的 Skills，请先卸载")
		}
	}
	err := e.Store.Delete(e.ctx, "projects", id)
	e.changed("projects")
	return err
}
func (e *Engine) ConfigureChannel(c contract.Channel) (contract.Channel, error) {
	var old contract.Channel
	if err := e.Store.Get(e.ctx, "channels", c.ID, &old); err != nil {
		return c, err
	}
	if c.Path != "" && !filepath.IsAbs(c.Path) {
		return c, errors.New("全局目录必须为绝对路径")
	}
	if c.ProjectDir != "" && !bundle.ValidPath(c.ProjectDir) {
		return c, errors.New("项目目录必须是安全的相对路径")
	}
	if c.AutoLoadMode == "" {
		c.AutoLoadMode, c.StartupFile = old.AutoLoadMode, old.StartupFile
	}
	if c.AutoLoadMode != "file" && c.AutoLoadMode != "manual" {
		return c, errors.New("无效的启动加载方式")
	}
	if c.AutoLoadMode == "file" && !filepath.IsAbs(c.StartupFile) {
		return c, errors.New("启动规则必须为绝对文件路径")
	}
	if c.StartupFile != old.StartupFile || c.AutoLoadMode != old.AutoLoadMode {
		var installs []contract.Installation
		if err := e.Store.List(e.ctx, "installations", &installs); err != nil {
			return c, err
		}
		for _, in := range installs {
			if in.ChannelID == c.ID && in.Scope == "global" {
				return c, errors.New("请先卸载此渠道的全局 Skills，再更改启动规则位置或加载方式")
			}
		}
	}
	old.Path = c.Path
	old.ProjectDir = c.ProjectDir
	old.AutoLoadMode, old.StartupFile = c.AutoLoadMode, c.StartupFile
	old.Status = "configured"
	if c.Path == "" && c.ProjectDir == "" {
		old.Status = "unconfigured"
		old.Capability = "export"
	} else {
		old.Capability = "custom"
	}
	err := e.Store.Put(e.ctx, "channels", old.ID, old)
	e.changed("channels")
	return old, err
}
func (e *Engine) SaveSettings(s contract.Settings) error {
	if s.Theme != "system" && s.Theme != "light" && s.Theme != "dark" {
		return errors.New("无效主题")
	}
	if err := cloud.ValidURL(s.CloudURL); err != nil {
		return err
	}
	s.CloudURL = strings.TrimRight(s.CloudURL, "/")
	e.mu.Lock()
	old := e.settings
	e.settings = s
	if old.CloudURL != s.CloudURL {
		e.user = nil
		e.connected = false
	}
	e.mu.Unlock()
	if old.CloudURL != s.CloudURL {
		t, _ := e.Vault.Get(s.CloudURL)
		e.Cloud.Configure(s.CloudURL, t)
	}
	err := e.Store.Put(e.ctx, "settings", "current", s)
	e.changed("settings")
	return err
}
func (e *Engine) Authenticate(in contract.Credentials, register bool) (contract.User, error) {
	p := "/auth/login"
	if register {
		p = "/auth/register"
	}
	var a contract.Auth
	if err := e.Cloud.Do(e.ctx, "POST", p, in, &a); err != nil {
		return a.User, err
	}
	base, _ := e.Cloud.Config()
	if err := e.Vault.Set(base, a.Token); err != nil {
		temp := cloud.New(base, a.Token)
		_ = temp.Do(e.ctx, "POST", "/auth/logout", nil, nil)
		return a.User, fmt.Errorf("无法保存系统凭证，请检查钥匙串权限：%w", err)
	}
	e.Cloud.Configure(base, a.Token)
	e.mu.Lock()
	e.user = &a.User
	e.connected = true
	e.mu.Unlock()
	if err := e.Store.Put(e.ctx, "account", base, a.User); err != nil {
		return a.User, err
	}
	_ = e.RefreshCloud()
	e.changed("account")
	return a.User, nil
}
func (e *Engine) Logout() error {
	base, _ := e.Cloud.Config()
	var tasks []contract.Task
	if err := e.Store.List(e.ctx, "tasks", &tasks); err != nil {
		return err
	}
	for _, t := range tasks {
		if t.Kind == "sync" && (t.Status == "queued" || t.Status == "running") {
			_ = e.CancelTask(t.ID)
		}
	}
	revokeErr := e.Cloud.Do(e.ctx, "POST", "/auth/logout", nil, nil)
	if err := e.Vault.Delete(base); err != nil {
		return err
	}
	e.Cloud.Configure(base, "")
	e.mu.Lock()
	e.user = nil
	e.mu.Unlock()
	if err := e.Store.Delete(e.ctx, "account", base); err != nil {
		return err
	}
	e.changed("account")
	if revokeErr != nil {
		var remote *cloud.Error
		if !(errors.As(revokeErr, &remote) && remote.Status == 401) {
			e.localNotice("account", "已退出本机账号", "云端会话撤销请求未成功，本机凭证已移除。", "")
		}
	}
	return nil
}
func (e *Engine) Catalog() ([]contract.Skill, error) {
	var out []contract.Skill
	err := e.Cloud.Do(e.ctx, "GET", "/marketplace", nil, &out)
	e.mu.Lock()
	e.connected = err == nil
	e.mu.Unlock()
	if out == nil {
		out = []contract.Skill{}
	}
	for i := range out {
		_ = e.Store.Get(e.ctx, "market-favorites", out[i].ID, &out[i].Favorite)
		_ = e.Store.Get(e.ctx, "subscriptions", out[i].ID, &out[i].Subscribed)
	}
	return out, err
}
func (e *Engine) FavoriteMarketplace(id string, value bool) error {
	return e.Store.Put(e.ctx, "market-favorites", id, value)
}
func (e *Engine) Acquire(id string) (contract.Skill, error) {
	var s contract.Skill
	if err := e.Cloud.Do(e.ctx, "POST", "/marketplace/acquire", map[string]string{"id": id}, &s); err != nil {
		return s, err
	}
	s.CloudRevision = 0
	e.op.Lock()
	defer e.op.Unlock()
	var locals []contract.Skill
	if err := e.Store.List(e.ctx, "skills", &locals); err != nil {
		return s, err
	}
	for _, old := range locals {
		if s.UpstreamID != "" && old.UpstreamID == s.UpstreamID {
			if old.UpstreamHash != "" && old.Hash != old.UpstreamHash {
				return old, errors.New("本地技能已修改，请先导出备份并手动合并，更新不会覆盖你的修改")
			}
			s.ID = old.ID
			s.CloudRevision = old.CloudRevision
			s.Favorite = old.Favorite
			break
		}
	}
	result, err := e.saveSkill(s)
	if err != nil {
		return result, err
	}
	result.UpstreamHash = result.Hash
	return result, e.Store.Put(e.ctx, "skills", result.ID, result)
}
func (e *Engine) Subscribe(id string, enabled bool) error {
	if err := e.Cloud.Do(e.ctx, "POST", "/marketplace/subscribe", map[string]any{"id": id, "enabled": enabled}, nil); err != nil {
		return err
	}
	return e.Store.Put(e.ctx, "subscriptions", id, enabled)
}
func (e *Engine) accountID() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.user == nil {
		return ""
	}
	return e.user.ID
}
func (e *Engine) Publish(id string) (contract.Publication, error) {
	var s contract.Skill
	var p contract.Publication
	if err := e.Store.Get(e.ctx, "skills", id, &s); err != nil {
		return p, err
	}
	err := e.Cloud.Do(e.ctx, "POST", "/publications", map[string]any{"skill": s}, &p)
	if err == nil {
		err = e.Store.Put(e.ctx, "publications-"+e.accountID(), p.ID, p)
	}
	if err == nil {
		_ = e.Store.Delete(e.ctx, "publication-drafts", "draft-"+id)
	}
	e.changed("publications")
	return p, err
}
func (e *Engine) RefreshCloud() error {
	_, t := e.Cloud.Config()
	userID := e.accountID()
	if t == "" || userID == "" {
		return nil
	}
	var ns []contract.Notification
	err := e.Cloud.Do(e.ctx, "GET", "/notifications", nil, &ns)
	e.mu.Lock()
	e.connected = err == nil
	e.mu.Unlock()
	if err != nil {
		return err
	}
	if userID != e.accountID() {
		return nil
	}
	for _, n := range ns {
		if er := e.Store.Put(e.ctx, "cloud-notifications-"+userID, n.ID, n); er != nil {
			return er
		}
	}
	var ps []contract.Publication
	if err = e.Cloud.Do(e.ctx, "GET", "/publications", nil, &ps); err != nil {
		return err
	}
	if userID != e.accountID() {
		return nil
	}
	for _, p := range ps {
		if err = e.Store.Put(e.ctx, "publications-"+userID, p.ID, p); err != nil {
			return err
		}
	}
	e.changed("cloud")
	return nil
}
func (e *Engine) ReadNotifications(id string) error {
	snapshot, err := e.Snapshot()
	if err != nil {
		return err
	}
	cloudRead := false
	for _, n := range snapshot.Notifications {
		if id != "all" && id != n.ID {
			continue
		}
		n.Read = true
		kind := "notifications"
		if !strings.HasPrefix(n.ID, "local-") {
			kind = "cloud-notifications-" + e.accountID()
			if !cloudRead {
				if err = e.Cloud.Do(e.ctx, "POST", "/notifications/read", map[string]string{"id": id}, nil); err != nil {
					return err
				}
				cloudRead = true
			}
		}
		if err = e.Store.Put(e.ctx, kind, n.ID, n); err != nil {
			return err
		}
	}
	e.changed("notifications")
	return nil
}
func (e *Engine) localNotice(kind, title, body, resource string) {
	n := contract.Notification{ID: "local-" + identity.New(), Kind: kind, Title: title, Body: body, ResourceID: resource, CreatedAt: identity.Now()}
	if err := e.Store.Put(e.ctx, "notifications", n.ID, n); err != nil {
		slog.Error("persist local notification", "error", err)
	}
}
func (e *Engine) background() {
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
			_ = e.RefreshCloud()
			e.mu.RLock()
			auto := e.settings.AutoSync
			u := e.user
			e.mu.RUnlock()
			if auto && u != nil {
				_, _ = e.QueueSync()
			}
		}
	}
}
func (e *Engine) Reviews() ([]contract.Publication, error) {
	var ps []contract.Publication
	err := e.Cloud.Do(e.ctx, "GET", "/admin/reviews", nil, &ps)
	return ps, err
}
func (e *Engine) Review(id, status, reason string) error {
	err := e.Cloud.Do(e.ctx, "POST", "/admin/reviews", map[string]string{"id": id, "status": status, "reason": reason}, nil)
	if err == nil {
		_ = e.RefreshCloud()
	}
	return err
}
func (e *Engine) Announce(title, body string) error {
	return e.Cloud.Do(e.ctx, "POST", "/admin/announcements", map[string]string{"title": title, "body": body}, nil)
}
