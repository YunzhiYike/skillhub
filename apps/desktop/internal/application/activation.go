package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"skillhub/apps/desktop/internal/startup"
	"skillhub/contract"
	"skillhub/internal/bundle"
)

func startupText(in contract.Installation, skill contract.Skill) (string, error) {
	for _, file := range skill.Files {
		if file.Path == "SKILL.md" {
			return startup.Text(skill.Name, filepath.Join(in.Path, "SKILL.md"), file.Content)
		}
	}
	return "", errors.New("缺少 SKILL.md")
}

func (e *Engine) activateGlobal(ctx context.Context, in *contract.Installation, skill contract.Skill, channel contract.Channel) error {
	if in.Scope != "global" {
		return nil
	}
	if channel.AutoLoadMode != "file" {
		in.ActivationStatus, in.StartupError = "manual", "需要在渠道全局 User Rules 中粘贴启动规则"
		return e.Store.Put(ctx, "installations", in.ID, in)
	}
	text, err := startupText(*in, skill)
	if err != nil {
		return err
	}
	if in.StartupFile != "" && in.StartupFile != channel.StartupFile {
		return errors.New("此安装的启动规则位置已变更，请先卸载旧安装")
	}
	key := startup.Key(*in)
	change, err := startup.Prepare(channel.StartupFile, key, text, in.StartupHash, startup.Budget(channel.ID))
	if err != nil {
		return err
	}
	// Persist intent first so a restart can finish or undo a pending rule write.
	in.StartupFile, in.StartupKey = channel.StartupFile, key
	in.ActivationStatus = "pending"
	if err := e.Store.Put(ctx, "installations", in.ID, in); err != nil {
		return err
	}
	if err := change.Apply(); err != nil {
		return err
	}
	previous := *in
	in.StartupFile, in.StartupKey, in.StartupHash = channel.StartupFile, key, change.Hash
	in.ActivationStatus, in.StartupError = "enabled", ""
	if err := e.Store.Put(ctx, "installations", in.ID, in); err != nil {
		*in = previous
		if rollbackErr := change.Rollback(); rollbackErr != nil {
			return fmt.Errorf("保存启动规则记录失败：%v；回滚失败：%w", err, rollbackErr)
		}
		return err
	}
	return nil
}

func pendingStartupHash(in contract.Installation) (string, error) {
	if in.StartupFile == "" || (in.StartupHash != "" && startup.Verify(in.StartupFile, in.StartupKey, in.StartupHash) == nil) {
		return in.StartupHash, nil
	}
	existing, err := startup.ExistingHash(in.StartupFile, in.StartupKey)
	if err != nil || existing == "" {
		return "", err
	}
	data, err := installedMain(in)
	if err != nil {
		return "", err
	}
	text, err := startup.Text(in.Name, filepath.Join(in.Path, "SKILL.md"), string(data))
	if err != nil {
		return "", err
	}
	change, err := startup.Prepare(in.StartupFile, in.StartupKey, text, in.StartupHash, 0)
	if err != nil {
		return "", err
	}
	return change.Hash, nil
}

func installedMain(in contract.Installation) ([]byte, error) {
	if !bundle.ValidPath(in.RelativePath) {
		return nil, errors.New("安装路径无效")
	}
	root, err := os.OpenRoot(in.BaseDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := filepath.Join(in.RelativePath, "SKILL.md")
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("SKILL.md 不是普通文件")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, bundle.MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > bundle.MaxFileBytes {
		return nil, errors.New("SKILL.md 过大")
	}
	return data, nil
}

// GlobalStartupText is a copyable fallback for channels whose global user rules
// are configured in the host UI rather than through a documented file location.
func (e *Engine) GlobalStartupText(channelID string) (string, error) {
	e.op.Lock()
	defer e.op.Unlock()
	var installations []contract.Installation
	if err := e.Store.List(e.ctx, "installations", &installations); err != nil {
		return "", err
	}
	var text strings.Builder
	text.WriteString("# SkillHub · 每次新会话加载的全局技能\n\n")
	count := 0
	for _, in := range installations {
		if in.Scope != "global" || in.ChannelID != channelID {
			continue
		}
		data, err := installedMain(in)
		if err != nil {
			return "", err
		}
		if len(data) > bundle.MaxFileBytes {
			return "", errors.New("SKILL.md 过大")
		}
		block, err := startup.Text(in.Name, filepath.Join(in.Path, "SKILL.md"), string(data))
		if err != nil {
			return "", err
		}
		text.WriteString(block + "\n")
		count++
	}
	if count == 0 {
		return "", errors.New("请先安装全局 Skill")
	}
	if text.Len() > 64<<10 {
		return "", errors.New("全局技能规则超过 64 KiB，请先精简内容")
	}
	return text.String(), nil
}

func (e *Engine) EnableGlobalAutoload(channelID string) (contract.Task, error) {
	var channel contract.Channel
	if err := e.Store.Get(e.ctx, "channels", channelID, &channel); err != nil {
		return contract.Task{}, err
	}
	if channel.AutoLoadMode != "file" {
		return contract.Task{}, errors.New("此渠道需在全局 User Rules 中粘贴启动规则")
	}
	var installations []contract.Installation
	if err := e.Store.List(e.ctx, "installations", &installations); err != nil {
		return contract.Task{}, err
	}
	ids := []string{}
	for _, in := range installations {
		if in.Scope != "global" || in.ChannelID != channelID {
			continue
		}
		if filepath.Clean(in.BaseDir) != filepath.Clean(channel.Path) {
			return contract.Task{}, errors.New("存在旧全局目录中的安装，请先卸载或恢复渠道目录配置")
		}
		if !contains(ids, in.SkillID) {
			ids = append(ids, in.SkillID)
		}
	}
	return e.QueueApply(contract.ApplyRequest{SkillIDs: ids, ChannelIDs: []string{channelID}, Scope: "global", Overwrite: true})
}
