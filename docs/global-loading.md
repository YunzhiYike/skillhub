# 全局 Skills 与每次新会话加载

全局应用同时安装技能文件与会话启动规则。仅安装到 Skills 目录代表技能可被发现，不代表完整说明会在每次对话自动进入上下文。本实现把 SKILL.md 的完整说明写入宿主支持的全局规则入口，附件保留在原安装目录按需读取。

| 渠道 | 默认启动入口 | 方式 |
| --- | --- | --- |
| Codex | `$CODEX_HOME/AGENTS.md`，默认 `~/.codex/AGENTS.md`；存在常规 `AGENTS.override.md` 时优先使用 | 自动维护标记内容段 |
| Claude Code | `$CLAUDE_CONFIG_DIR/CLAUDE.md`，默认 `~/.claude/CLAUDE.md` | 自动维护标记内容段 |
| Devin CLI | `~/.config/devin/AGENTS.md`，支持 XDG_CONFIG_HOME；Windows 使用 APPDATA | 自动维护标记内容段 |
| Cursor | 渠道设置里的全局 User Rules | 复制完整规则，用户粘贴；界面标为待配置 |
| 其他自定义渠道 | 由实际客户端定义 | 默认手动；只有确认客户端支持对应全局文件后才配置文件方式 |

规则在新的会话开始时载入，已经打开的对话需要重新开启。宿主工具的项目规则、禁用选项和上下文限制仍然有效，不能保证模型在所有情况下都执行每条技能指令。安装状态只报告规则文件的实际状态，不冒充真实 agent 会话验证。

全局规则采用按渠道、Skill ID、安装路径生成的稳定标记。重复应用会更新同一段，卸载只移除该段。文件原有内容和其他技能段保留；变更前在规则文件同级 `.skillhub-startup-backups/` 保存原文。用户修改了受管理内容、标记异常、文件为符号链接、只读或内容过大时停止覆盖。

Codex 的全局入口总量限制为 24 KiB，为默认 32 KiB 指令预算预留空间；其他入口限制为 64 KiB。超过限制的目标会明确失败，请精简全局技能内容，不会静默截断或改写宿主配置。

安装记录区分：规则已写入、待手动粘贴、待启用和异常。旧安装可在渠道管理中点击“启用 / 更新启动规则”，为已有文件补充规则。任务会保存写入意图，重试可以识别已经写入但未记录完成的同一规则。若规则写入失败，界面明确报告“文件已安装但启动规则失败”，保留记录供重试或卸载。

Cursor 等手动渠道在更新或卸载后也需要在宿主设置中替换或移除旧内容；最后一个全局技能卸载后，请删除对应的 SkillHub User Rules 内容。

所有文件写入测试均使用临时目录，未向开发者真实渠道配置写入测试技能。验证覆盖完整正文、用户规则保留、多技能共存、更新、重复应用、旧安装启用、中断恢复、卸载回滚、规则冲突和大小限制。

依据：[Codex AGENTS.md](https://developers.openai.com/codex/guides/agents-md/)、[Claude Code memory](https://code.claude.com/docs/en/memory)、[Devin CLI rules](https://docs.devin.ai/cli/extensibility/rules)、[Cursor rules](https://cursor.com/docs/context/rules)。
