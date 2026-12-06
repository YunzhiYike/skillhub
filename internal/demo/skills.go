package demo

import (
	"fmt"
	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/identity"
)

// Skills returns editable starter examples; all sample files are owned by SkillHub.
func Skills() []contract.Skill {
	names := []string{"code-review", "frontend-design", "git-workflow", "api-documentation", "test-generator", "data-analysis"}
	desc := []string{"AI 代码评审助手，提供代码质量、安全性、性能和最佳实践的全方位评审建议。", "前端 UI/UX 设计助手，提供组件方案、样式建议与设计优化。", "Git 工作流与规范管理，包含分支策略、提交规范、合并流程与发布建议。", "自动生成高质量 API 文档，支持接口解析、示例生成与 Markdown 输出。", "根据代码与功能描述自动生成单元测试与集成测试用例，提升测试覆盖率。", "数据分析与洞察助手，支持数据清洗、趋势分析和可视化建议。"}
	categories := []string{"代码质量", "开发工具", "开发工具", "内容创作", "自动化", "开发工具"}
	out := make([]contract.Skill, 0, len(names))
	for i, n := range names {
		s := contract.Skill{ID: "starter-" + n, Name: n, Description: desc[i], Category: categories[i], Version: []string{"1.4.2", "1.3.0", "1.2.5", "1.5.1", "1.2.0", "1.1.3"}[i], Tags: []string{categories[i], "效率工具"}, Channels: []string{"codex", "cursor", "claude"}, Source: "starter", Author: "SkillHub", UpdatedAt: identity.Now(), SyncStatus: "local", Favorite: i == 0 || i == 3, Files: []contract.File{{Path: "SKILL.md", Content: fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n# %s\n\n%s\n\n## 能力范围\n\n- **质量检查**：识别常见问题，提供明确的改进建议。\n- **规范评估**：结合项目约定进行检查。\n- **输出示例**：给出可执行的步骤和修改示例。\n\n## 使用方式\n\n请结合当前项目和以下参考规范执行任务。\n\n```text\n请帮我完成任务，并说明依据、发现的问题与改进建议。\n```\n", n, desc[i], n, desc[i])}, {Path: "references/standards.md", Content: "# 工作规范\n\n1. 先理解用户目标和项目上下文。\n2. 保持改动聚焦，解释重要取舍。\n3. 完成相关验证并报告实际结果。\n"}}}
		s.Hash = bundle.Hash(s)
		out = append(out, s)
	}
	return out
}
