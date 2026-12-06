<div align="center">

<img src="apps/desktop/frontend/src/assets/app-icon.png" alt="SkillHub" width="104" />

# SkillHub

### 让好用的 AI Skills，成为随手可用的工作方式。

一个中文 AI 技能管理桌面工具。集中编写、整理和复用 Skills，<br />
应用到不同项目与 AI 渠道，也能通过自部署服务同步到云端、分享至技能广场。

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![Wails](https://img.shields.io/badge/Wails-v2-EF4444)](apps/desktop/wails.json)
[![React](https://img.shields.io/badge/React-19-149ECA?logo=react&logoColor=white)](apps/desktop/frontend/package.json)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)](apps/desktop/frontend/tsconfig.json)
[![SQLite](https://img.shields.io/badge/SQLite-local--first-6546ED?logo=sqlite&logoColor=white)](docs/architecture.md)
[![Preview](https://img.shields.io/badge/status-preview-A78BFA)](#platforms)

[界面预览](#preview) · [功能亮点](#features) · [快速开始](#quick-start) · [构建与部署](#build) · [开发文档](docs/development.md)

</div>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/dashboard-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="docs/images/dashboard-light.png" />
  <img src="docs/images/dashboard-light.png" alt="SkillHub 工作台：技能统计、快捷操作、项目概览和任务动态" width="100%" />
</picture>

<p align="center"><sub>浅色与深色，自然跟随系统。截图来自隔离的演示工作区，新用户默认从空库开始。</sub></p>

<a id="features"></a>

## 你的 Skills，值得一个好用的管理工具

| | |
| :--- | :--- |
| **🗂️ 整理成自己的技能库**<br />中文与 emoji 名称、自定义分类、收藏、搜索、批量操作，让技能更容易找到。 | **✍️ 从想法直接写成技能**<br />Monaco 编辑器、Markdown 预览、文件目录与版本快照，在一个窗口内完成创作。 |
| **🎯 一次应用到多个位置**<br />多 Skills × 多项目 × 多渠道，支持项目范围与渠道全局，安装前预览冲突。 | **☁️ 本地使用，云端可选**<br />个人管理无需登录；连接自己的后端后，启用私有库同步、修订冲突处理与多设备使用。 |
| **🌏 把经验分享给更多人**<br />发布不可变版本、管理员审核、技能广场、获取与更新订阅，让分享有明确的版本边界。 | **🔔 让执行过程看得见**<br />任务进度、失败重试、消息持久化与 WebSocket 通知，操作结果随时可追踪。 |

**个人库同步、渠道安装和公开发布，分别由你决定。** 同步不会自动公开技能，也不会直接覆盖项目中的安装副本。

<a id="preview"></a>

## 界面预览

### 从整理、编写，到真正应用

<table>
  <tr>
    <td width="50%"><strong>我的 Skills</strong><br /><sub>分类、收藏与版本详情，放在一起管理。</sub></td>
    <td width="50%"><strong>技能编辑器</strong><br /><sub>目录、代码与 Markdown 预览，一屏完成。</sub></td>
  </tr>
  <tr>
    <td><a href="docs/images/skills.png"><img src="docs/images/skills.png" alt="我的 Skills：个人技能列表、分类与详情面板" /></a></td>
    <td><a href="docs/images/editor.png"><img src="docs/images/editor.png" alt="技能编辑器：Monaco 编辑、文件树与实时 Markdown 预览" /></a></td>
  </tr>
  <tr>
    <td><strong>渠道管理 · 深色主题</strong><br /><sub>管理目录适配与全局启动加载状态。</sub></td>
    <td><strong>应用向导</strong><br /><sub>选择技能、项目与渠道，再检查安装计划。</sub></td>
  </tr>
  <tr>
    <td><a href="docs/images/channels-dark.png"><img src="docs/images/channels-dark.png" alt="深色渠道管理：八个渠道与全局启动规则说明" /></a></td>
    <td><a href="docs/images/apply-skills.png"><img src="docs/images/apply-skills.png" alt="应用向导：多技能、多项目与多渠道选择" /></a></td>
  </tr>
</table>

### 个人经验，也可以成为大家的工具

![技能广场：搜索、分类、获取技能和订阅更新](docs/images/marketplace.png)

<sub>以上为实际运行界面截图，通过与桌面端共用 Go 业务实现的开发预览采集；数据为演示内容。</sub>

## 支持哪些渠道？

| 渠道 | 项目范围 | 渠道全局 | 每次新会话加载 |
| :--- | :--- | :--- | :--- |
| **Codex** | `.agents/skills` | `~/.agents/skills` | 维护全局 `AGENTS.md` 内容段 |
| **Cursor** | `.cursor/skills` | `~/.cursor/skills` | 生成内容，粘贴至全局 User Rules |
| **Claude Code** | `.claude/skills` | `~/.claude/skills` | 维护全局 `CLAUDE.md` 内容段 |
| **Devin CLI** | `.devin/skills` | `~/.config/devin/skills` | 维护 Devin 全局 `AGENTS.md` 内容段 |
| **DeepSeek / Wordbuy / Kimi / Gemini** | 配置实际客户端目录 | 配置实际客户端目录 | 按宿主支持方式配置，或复制规则 |

全局应用同时处理技能文件与启动规则，更新、卸载时维护 SkillHub 管理的内容段，并保留已有个人规则。已打开的对话需重新开启；宿主的配置、指令优先级和上下文限制仍然有效。

旧安装可以在渠道管理中点击“启用 / 更新启动规则”。自定义目录、平台路径和手动渠道的使用方式，见 [全局加载说明](docs/global-loading.md)。

<a id="quick-start"></a>

## 快速开始

需要 **Go 1.26**、**Node.js 22.12+**、npm 和对应平台的 [Wails 构建依赖](https://wails.io/docs/gettingstarted/installation/)。macOS 需要 Xcode Command Line Tools。

```bash
git clone https://github.com/YunzhiYike/skillhub.git
cd skillhub
make setup
```

分别在两个终端运行：

```bash
# 终端 1：启动本地后端
make server
```

```bash
# 终端 2：启动桌面客户端，首次工作区连接本地后端
SKILLHUB_CLOUD_URL=http://127.0.0.1:8080 make desktop-dev
```

本地技能管理无需登录。要同步或发布，在客户端“账号与设置”中连接你的服务并注册账号。已有工作区保留先前保存的云端地址，可在设置中修改。

客户端默认不生成示例 Skills 和项目。需要演示数据时，显式使用 `-examples` 参数；详细开发预览步骤见 [开发指南](docs/development.md)。

<a id="build"></a>

## 构建与部署

### 桌面客户端

```bash
make desktop-build
```

构建结果位于 `apps/desktop/build/bin/`。macOS 对应 `SkillHub.app`，界面资源随应用打包，本地功能无需独立启动浏览器开发服务。

### 后端部署到宝塔

```bash
make server-package
```

在 `artifacts/` 生成：

- Linux **amd64**、**arm64** 两份部署 ZIP。
- 独立后端源码 ZIP 与 SHA-256 校验文件。
- 部署包内附带配置模板、启停脚本、进程守护及 WebSocket 反代示例。

服务器使用预编译包时无需安装 Go、Node 或 MySQL。数据使用 SQLite，技能文件可以保存在本地磁盘，也可以接入私有阿里云 OSS Bucket。

**[查看宝塔部署教程 →](apps/server/manifest/baota/README.md)**

也可使用 Docker：

```bash
# 首次管理员与 OSS 配置见 .env.example；Compose 会读取项目 .env
cp .env.example .env
docker compose up --build -d
```

管理员账号需要显式设置 `SKILLHUB_ADMIN_EMAIL` 与 `SKILLHUB_ADMIN_PASSWORD`，没有默认管理员密码。远程部署使用 HTTPS，并在反向代理中保留 WebSocket Upgrade。

## 工程结构

```text
skillhub/
├── apps/
│   ├── desktop/       Wails + React 桌面客户端
│   └── server/        GoFrame API、审核、同步与消息服务
├── contract/          两端共享 DTO
├── internal/          技能文件、哈希、SQLite 等共享能力
├── scripts/           图标处理、后端打包与截图工具
└── docs/              运行截图、接口、架构与部署文档
```

| 部分 | 技术 |
| :--- | :--- |
| 桌面与系统能力 | Go · Wails v2 · 系统凭证存储 |
| 界面 | React · TypeScript · Tailwind CSS · Radix UI |
| 编辑与预览 | Monaco Editor · Markdown |
| 后端 | GoFrame · SQLite · WebSocket |
| 对象存储 | 本地文件 / 阿里云 OSS SDK V2 |

## 开发与验证

```bash
make check
make test-ui
```

界面测试需要先启动开发后端、预览桥接和 Vite，并安装 Chrome。相关命令、隔离数据目录、截图复现方式及完整配置见 [开发指南](docs/development.md)。

| 文档 | 内容 |
| :--- | :--- |
| [开发指南](docs/development.md) | 环境准备、开发预览、构建、账号与配置 |
| [架构说明](docs/architecture.md) | 模块边界、同步、存储与任务恢复 |
| [接口文档](docs/api.md) | REST API、认证、错误与 WebSocket |
| [全局加载说明](docs/global-loading.md) | 渠道启动规则、更新卸载与实际限制 |
| [宝塔部署](apps/server/manifest/baota/README.md) | Linux 部署、OSS、反代、升级与备份 |

<a id="platforms"></a>

## 当前状态

项目处于预览阶段。桌面端已在 **macOS Apple Silicon** 构建和运行验证；Linux 后端提供交叉编译流程。Windows / Linux 桌面端、真实 OSS 和各 AI 渠道的新会话加载行为，仍需在对应环境逐项验证。

SQLite 部署采用单机持久化模式。升级前请备份数据库与对象文件，实际部署说明见上方文档。

---

<div align="center">
<sub>把重复的经验写成 Skill，把可复用的能力留给自己。</sub>
</div>
