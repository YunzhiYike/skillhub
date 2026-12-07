package bridge

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"skillhub/apps/desktop/internal/application"
	"skillhub/apps/desktop/internal/llm"
	"skillhub/contract"
)

// App is the deliberately limited surface exposed to the WebView.
type App struct {
	Engine  *application.Engine
	Context context.Context
}

// AIConfigs returns connection metadata without exposing stored API keys.
func (a *App) AIConfigs() ([]contract.AIConfig, error) { return a.Engine.AIConfigs() }
func (a *App) SaveAIConfig(in llm.ConfigInput) error   { return a.Engine.SaveAIConfig(in) }
func (a *App) OptimizeDocument(in contract.AIOptimizationRequest) (contract.Task, error) {
	return a.Engine.QueueAIOptimization(in)
}
func (a *App) AIOptimizationResult(id string) (contract.AIOptimizationResult, error) {
	return a.Engine.AIOptimizationResult(id)
}
func (a *App) AIOptimizationState(id string) (contract.AIOptimizationState, error) {
	return a.Engine.AIOptimizationState(id)
}
func (a *App) ScanProject(id string) (contract.Task, error) { return a.Engine.QueueProjectScan(id) }
func (a *App) ProjectScanState(id string) (contract.ProjectScanState, error) {
	return a.Engine.ProjectScanState(id)
}
func (a *App) GenerateProjectRules(in contract.ProjectRulesRequest) (contract.Task, error) {
	return a.Engine.QueueProjectRules(in)
}
func (a *App) ProjectRulesState(id string) (contract.ProjectRulesState, error) {
	return a.Engine.ProjectRulesState(id)
}
func (a *App) SaveProjectRules(id, name, content string) (contract.Skill, error) {
	return a.Engine.SaveProjectRules(id, name, content)
}

func (a *App) Snapshot() (contract.Snapshot, error) {
	if a.Engine == nil {
		return contract.Snapshot{}, errors.New("本地工作区正在启动")
	}
	return a.Engine.Snapshot()
}
func (a *App) OpenExternal(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || len(raw) > 4096 || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("只能打开有效的 HTTP 或 HTTPS 外部链接")
	}
	if a.Context == nil {
		return errors.New("请在桌面端打开外部链接")
	}
	runtime.BrowserOpenURL(a.Context, u.String())
	return nil
}

func (a *App) CopyText(value string) error {
	if len(value) > 1<<20 {
		return errors.New("复制内容过大")
	}
	if a.Context == nil {
		return errors.New("请使用浏览器剪贴板")
	}
	return runtime.ClipboardSetText(a.Context, value)
}
func (a *App) SaveSkill(s contract.Skill) (contract.Skill, error) { return a.Engine.SaveSkill(s) }
func (a *App) CreateCategory(name string) (string, error)         { return a.Engine.CreateCategory(name) }
func (a *App) DeleteSkills(ids []string) error                    { return a.Engine.DeleteSkills(ids) }
func (a *App) Favorite(id string, value bool) error               { return a.Engine.Favorite(id, value) }
func (a *App) Versions(id string) ([]contract.Skill, error)       { return a.Engine.Versions(id) }
func (a *App) Import(p string) (contract.Skill, error)            { return a.Engine.Import(p) }
func (a *App) ChooseImport(kind string) (string, error) {
	if a.Context == nil {
		return "", errors.New("浏览器开发预览请手动填写路径；桌面端会打开系统文件选择器")
	}
	if kind == "folder" {
		return runtime.OpenDirectoryDialog(a.Context, runtime.OpenDialogOptions{Title: "选择 Skill 文件夹"})
	}
	return runtime.OpenFileDialog(a.Context, runtime.OpenDialogOptions{Title: "导入 Skill ZIP", Filters: []runtime.FileFilter{{DisplayName: "ZIP 压缩包", Pattern: "*.zip"}}})
}
func (a *App) Export(id string) (string, error) {
	if a.Context == nil {
		return "", errors.New("请在桌面端使用系统保存对话框导出")
	}
	p, err := runtime.SaveFileDialog(a.Context, runtime.SaveDialogOptions{Title: "导出 Skill", DefaultFilename: "skill.zip", Filters: []runtime.FileFilter{{DisplayName: "ZIP 压缩包", Pattern: "*.zip"}}})
	if err != nil || p == "" {
		return p, err
	}
	return p, a.Engine.Export(id, p)
}
func (a *App) ChooseProject() (string, error) {
	if a.Context == nil {
		return "", errors.New("浏览器开发预览请手动填写路径")
	}
	return runtime.OpenDirectoryDialog(a.Context, runtime.OpenDialogOptions{Title: "选择用户项目文件夹"})
}
func (a *App) SaveProject(p contract.Project) (contract.Project, error) {
	return a.Engine.SaveProject(p)
}
func (a *App) DeleteProject(id string) error { return a.Engine.DeleteProject(id) }
func (a *App) ConfigureChannel(c contract.Channel) (contract.Channel, error) {
	return a.Engine.ConfigureChannel(c)
}
func (a *App) Plan(in contract.ApplyRequest) ([]contract.ApplyTarget, error) {
	return a.Engine.Plan(in)
}
func (a *App) Apply(in contract.ApplyRequest) (contract.Task, error) { return a.Engine.QueueApply(in) }
func (a *App) Uninstall(id string) error                             { return a.Engine.Uninstall(id) }
func (a *App) GlobalStartupText(id string) (string, error)           { return a.Engine.GlobalStartupText(id) }
func (a *App) EnableGlobalAutoload(id string) (contract.Task, error) {
	return a.Engine.EnableGlobalAutoload(id)
}
func (a *App) Sync() (contract.Task, error)            { return a.Engine.QueueSync() }
func (a *App) Conflicts() ([]contract.Conflict, error) { return a.Engine.Conflicts() }
func (a *App) ResolveConflict(id, choice string) error { return a.Engine.ResolveConflict(id, choice) }
func (a *App) RetryTask(id string) error               { return a.Engine.RetryTask(id) }
func (a *App) CancelTask(id string) error              { return a.Engine.CancelTask(id) }
func (a *App) SaveSettings(s contract.Settings) error  { return a.Engine.SaveSettings(s) }
func (a *App) Authenticate(in contract.Credentials, register bool) (contract.User, error) {
	return a.Engine.Authenticate(in, register)
}
func (a *App) Logout() error                      { return a.Engine.Logout() }
func (a *App) Catalog() ([]contract.Skill, error) { return a.Engine.Catalog() }
func (a *App) FavoriteMarketplace(id string, value bool) error {
	return a.Engine.FavoriteMarketplace(id, value)
}
func (a *App) Acquire(id string) (contract.Skill, error)       { return a.Engine.Acquire(id) }
func (a *App) Subscribe(id string, enabled bool) error         { return a.Engine.Subscribe(id, enabled) }
func (a *App) Publish(id string) (contract.Publication, error) { return a.Engine.Publish(id) }
func (a *App) SavePublicationDraft(id string) (contract.Publication, error) {
	return a.Engine.SavePublicationDraft(id)
}
func (a *App) RefreshCloud() error                      { return a.Engine.RefreshCloud() }
func (a *App) ReadNotifications(id string) error        { return a.Engine.ReadNotifications(id) }
func (a *App) Reviews() ([]contract.Publication, error) { return a.Engine.Reviews() }
func (a *App) Review(id, status, reason string) error   { return a.Engine.Review(id, status, reason) }
func (a *App) Announce(title, body string) error        { return a.Engine.Announce(title, body) }
func (a *App) OpenProject(id string) error {
	if a.Context == nil {
		return errors.New("请在桌面端打开本地目录")
	}
	snapshot, err := a.Engine.Snapshot()
	if err != nil {
		return err
	}
	for _, p := range snapshot.Projects {
		if p.ID == id {
			runtime.BrowserOpenURL(a.Context, (&url.URL{Scheme: "file", Path: filepath.ToSlash(p.Path)}).String())
			return nil
		}
	}
	return errors.New("项目不存在")
}
