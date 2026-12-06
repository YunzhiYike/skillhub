package channel

import (
	"os"
	"path/filepath"
	"runtime"
	"skillhub/contract"
)

func Defaults(home string) []contract.Channel {
	config := filepath.Join(home, ".config")
	if runtime.GOOS == "windows" {
		config = os.Getenv("APPDATA")
		if config == "" {
			config = filepath.Join(home, "AppData", "Roaming")
		}
	} else if xdg := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(xdg) {
		config = xdg
	}
	items := []contract.Channel{
		{ID: "codex", Name: "Codex", Description: "OpenAI Codex 开发助手", Path: filepath.Join(home, ".agents", "skills"), ProjectDir: ".agents/skills", Capability: "native"},
		{ID: "cursor", Name: "Cursor", Description: "Cursor AI 代码编辑器", Path: filepath.Join(home, ".cursor", "skills"), ProjectDir: ".cursor/skills", Capability: "native"},
		{ID: "claude", Name: "Claude", Description: "Claude Code 编程助手", Path: filepath.Join(home, ".claude", "skills"), ProjectDir: ".claude/skills", Capability: "native"},
		{ID: "devin", Name: "Devin", Description: "Devin CLI · 支持项目与个人全局 Skills", Path: filepath.Join(config, "devin", "skills"), ProjectDir: ".devin/skills", Capability: "native"},
		{ID: "deepseek", Name: "DeepSeek", Description: "需配置实际承载 Skills 的客户端目录", Capability: "export"},
		{ID: "wordbuy", Name: "Wordbuy", Description: "自定义渠道，请配置对应客户端目录", Capability: "export"},
		{ID: "kimi", Name: "Kimi", Description: "可导出 Skill 包或配置自定义目录", Capability: "export"},
		{ID: "gemini", Name: "Gemini", Description: "需配置实际客户端的 Skills 安装目录", Capability: "export"},
	}
	codexHome := filepath.Join(home, ".codex")
	if custom := os.Getenv("CODEX_HOME"); filepath.IsAbs(custom) {
		codexHome = custom
	}
	claudeHome := filepath.Join(home, ".claude")
	if custom := os.Getenv("CLAUDE_CONFIG_DIR"); filepath.IsAbs(custom) {
		claudeHome = custom
	}
	codexInstructions := filepath.Join(codexHome, "AGENTS.md")
	if st, err := os.Lstat(filepath.Join(codexHome, "AGENTS.override.md")); err == nil && st.Mode().IsRegular() {
		codexInstructions = filepath.Join(codexHome, "AGENTS.override.md")
	}
	startup := map[string]string{"codex": codexInstructions, "claude": filepath.Join(claudeHome, "CLAUDE.md"), "devin": filepath.Join(config, "devin", "AGENTS.md")}
	for i := range items {
		items[i].AutoLoadMode = "manual"
		if entry := startup[items[i].ID]; entry != "" {
			items[i].AutoLoadMode, items[i].StartupFile = "file", entry
		}
		items[i].Status = "unconfigured"
		if st, e := os.Stat(items[i].Path); e == nil && st.IsDir() {
			items[i].Status = "detected"
		}
	}
	return items
}
