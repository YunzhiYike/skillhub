# 开发与部署指南

基于原型开发的中文 AI Skills 桌面管理工具。客户端使用 **Wails v2 + React + TypeScript**，云端服务使用 **GoFrame + SQLite**，文件存储可选择 **阿里云 OSS** 或本地开发存储。

客户端默认跟随系统外观，也可手动选择浅色或深色；所有页面共享主题。

## 快速启动

需要 Go 1.26、Node.js 22.12+（或满足 Vite 7 的更高版本）、npm，以及 Wails 对应平台的构建依赖。macOS 构建需要 Xcode Command Line Tools。

```sh
make setup
```

然后分别在两个终端运行：

```sh
# 本地云端服务；需要公开演示内容时可使用 make server-demo
make server
```

```sh
# 实际桌面窗口，默认从空的个人技能库和项目列表开始
SKILLHUB_CLOUD_URL=http://127.0.0.1:8080 make desktop-dev
```

客户端首次启动不创建示例 Skills 或项目。开发演示可显式向 SkillHub 可执行文件传入 `-examples`，示例项目仅在数据目录中生成；`-empty` 保持兼容。启动参数不会清空已有工作区内容。

Skill 名称支持 1–64 个 Unicode 码点，可包含中文、字母、数字、emoji、连字符和下划线；支持 emoji 开头、肤色、旗帜和家庭等组合表情。长名称或带星号键帽表情的名称会映射为稳定、安全的安装目录，展示名称保持完整。分类支持直接创建、搜索选择，空分类也会保存在本地；导入、同步或从广场获取的自定义分类会自动出现在筛选中。导入弹窗支持原生文件夹/ZIP 拖拽，拖入后确认检查再导入。

## 构建桌面安装包

```sh
make desktop-build
```

当前平台安装包位于 `apps/desktop/build/bin/`。macOS 的构建结果为 `SkillHub.app`。发布到其他平台需要对应 Wails 构建环境，并分别进行运行验证；本工程未将 macOS 构建结果视为 Windows/Linux 验证结果。

## 后端宝塔部署包

运行 `make server-package`，在 `artifacts/` 生成 Linux amd64、arm64 两份部署 ZIP、独立后端源码 ZIP 和 SHA-256 校验文件。打包会在临时目录精简源码依赖、运行后端测试与静态检查，再交叉编译；不包含本地数据库、真实配置或桌面端。

部署步骤见 [宝塔部署说明](../apps/server/manifest/baota/README.md)。预编译包无需在服务器安装 Go；填写包内 `config/server.env` 后，使用 `scripts/run.sh` 作为宝塔的前台托管入口。

## 浏览器开发预览

预览使用与桌面端相同的 Go 业务实现，便于页面调试和端到端测试；不是只展示静态数据的 Mock。

在三个终端依次启动：

```sh
make server-demo
SKILLHUB_CLOUD_URL=http://127.0.0.1:8080 make preview
make ui
```

上面的三个命令需分别保持运行。浏览器访问 `http://127.0.0.1:5173`。开发桥接只监听 `127.0.0.1:34116`，检查 Origin 和专用请求头。打包后的桌面应用不会启动此 HTTP 服务。

浏览器预览不提供原生文件选择和保存对话框，可以填写隔离测试目录；完整导入、导出和系统对话框请使用桌面端。

## 已实现的工作流

- **工作台**：真实统计、快捷操作、最近内容、任务状态与动态。
- **我的 Skills**：列表/卡片、分类、来源/状态过滤、收藏、批量操作、文件/版本/应用记录。
- **编辑器**：本地 Monaco、Markdown 预览、目录文件管理、标签、版本说明、草稿与版本快照、未保存提醒。
- **项目管理**：添加真实本地目录，关联渠道，查看应用位置、全局记录、卸载和项目移除保护。
- **渠道管理**：Codex、Cursor、Claude、Devin CLI 的目录适配，以及其他渠道的可配置目录/导出能力。
- **应用向导**：多 Skill × 多项目 × 多渠道，项目/全局范围，安装计划、冲突确认、备份与逐项结果。
- **云端同步**：私有个人库、内容哈希、修订号校验、冲突处理、本地/云端/保留两份、自动同步。
- **技能广场**：仅展示已审核版本，搜索分类、收藏、获取、订阅更新和文件预览；更新保持本地技能身份，发现个人修改时停止覆盖。
- **我的发布**：本地发布草稿、不可变版本提交、审核反馈、新版审核期间保留旧版公开内容。
- **消息与任务**：持久化消息、已读状态、执行进度、失败重试、取消、重启恢复。
- **管理员工作区**：审核/退回、版本下架、查看提交文件、发布公告，服务端校验管理员权限并记录审计。

个人库同步不会自动替换项目安装副本；发布也不会使个人库自动公开。

全局应用会为 Codex、Claude Code、Devin CLI 同时维护每次新会话加载的启动规则；Cursor 等需要在宿主 User Rules 中粘贴复制的规则。已有全局安装可在渠道管理中启用启动加载，详情见 [全局加载说明](global-loading.md)。

Devin 渠道按 [Devin CLI 官方 Skills 规则](https://docs.devin.ai/cli/extensibility/skills) 接入：项目安装在 `.devin/skills/<name>/`，个人全局安装在 `~/.config/devin/skills/<name>/`（支持 `XDG_CONFIG_HOME`，Windows 使用 `%APPDATA%/devin/skills`）。已有工作区启动时补充新渠道，不覆盖用户保存的路径；已有 Skills 可在编辑器勾选 Devin 兼容性。Devin 云端会话读取的是其仓库/运行环境，本地应用不会直接向 Devin 云端账号上传文件。

## 账号与管理员

本地功能无需登录。打开侧栏账号入口，使用自己的云端服务注册或登录，即可使用同步、发布和订阅。

服务器只在明确提供以下两个环境变量时创建初始管理员，不提供默认管理员密码：

```sh
export SKILLHUB_ADMIN_EMAIL='填写管理员邮箱'
export SKILLHUB_ADMIN_PASSWORD='填写至少十位的管理员密码'
make server
```

首次创建需要使用尚未注册的邮箱。用该账号在桌面端登录后，侧栏显示“管理后台”。密码使用 bcrypt 哈希，服务端只保存会话令牌的 SHA-256；桌面令牌存入系统凭证存储。

## 配置与存储

配置样例见 `.env.example`。直接启动 Go 服务时请通过环境变量传入；Docker Compose 会读取 `.env`。

| 配置 | 默认值 / 说明 |
| --- | --- |
| `SKILLHUB_SERVER_ADDR` | `127.0.0.1:8080` |
| `SKILLHUB_SERVER_DATA` | `.data/server`，包含 cloud.db 和开发对象目录 |
| `SKILLHUB_SEED_EXAMPLES` | 设置为 `1` 才创建云端公开示例 |
| `SKILLHUB_DESKTOP_DATA` | 系统用户配置目录下的 SkillHub；浏览器开发使用 `.data/desktop` |
| `SKILLHUB_CLOUD_URL` | 首次工作区的默认云端地址；之后在设置页修改 |
| `OSS_REGION` / `OSS_BUCKET` | 配置后启用 OSS SDK V2 |
| `OSS_ENDPOINT` | 可选的 OSS Endpoint |
| `OSS_ACCESS_KEY_ID` / `OSS_ACCESS_KEY_SECRET` | 仅用于服务器的 OSS 凭证 |

OSS Bucket 应为私有，客户端通过认证后的服务端接口获取文件。未配置 OSS 时使用相同对象存储接口的本地实现。真实 OSS 连接需要你自己的配置，本地集成测试不冒充真实 OSS 验证。

本地库按 `library/<skill-id>/<content-hash>/` 保存不可变文件夹；SQLite 保存当前版本、历史、安装清单和任务。服务器 SQLite 保存用户和资源关联，文件内容写入不可变对象。

SQLite 使用 WAL、单连接写入、外键和 busy timeout。部署为单机持久化服务；不要将运行中的 SQLite 主文件直接复制为完整备份。数据库与对象目录需要一致性备份，并验证恢复流程。

```sh
# 本地容器部署，端口默认仅绑定回环地址
docker compose up --build -d
```

客户端默认连接本机开发服务 `http://127.0.0.1:8080`，支持用户自行配置 HTTP 或 HTTPS 地址，不内置任何个人部署地址。真实服务地址通过本机环境变量或客户端设置保存，不提交到仓库；已有工作区保留设置页保存的地址。远程部署使用 HTTPS 保护凭证和数据，并在反向代理中允许 WebSocket Upgrade。

## 验证

```sh
make check
go test -race ./apps/desktop/internal/application ./apps/desktop/internal/filesystem ./apps/server/internal/cmd
```

界面测试需要启动上述三个开发服务，并安装 Chrome：

```sh
make test-ui
```

可通过 `SKILLHUB_CHROME` 指定 Chromium 可执行文件。测试创建随机命名的 Skill 和系统临时项目，验证真实安装/卸载、浅深色跟随系统、九个原型页面及本地 Monaco，不修改现有渠道全局配置。截图输出到 `artifacts/ui/`。

## 目录与文档

- `apps/server/`：GoFrame 风格 API、Controller、Service、Logic、DAO、组件和迁移。
- `apps/desktop/`：Wails 入口、受限 Bridge、本地业务、文件与渠道适配、React 页面。
- `contract/`：两端共享的通信 DTO。
- `internal/bundle/`：文件清单、哈希、ZIP 与路径安全。
- `docs/architecture.md`：职责边界、同步和任务恢复。
- `docs/api.md`：云端接口与错误约定。
- `docs/prototypes/`：用户提供的九张原型，用于持续核对布局。

Wails 绑定由工具生成；新 checkout 先运行 `make setup`，不要手工创建或修改生成绑定。


## README 截图复现

截图脚本只允许使用 `.data/readme-showcase` 的未登录演示工作区，不会向真实渠道全局目录安装技能。先启动带公开演示内容的本地后端，并在另一个终端启动隔离预览：

```sh
# 终端 1；已有本地演示后端时无需重复启动
make server-demo
```

```sh
# 终端 2；从仓库根目录执行，使用首次初始化的演示工作区
SKILLHUB_DESKTOP_DATA="$PWD/.data/readme-showcase" \
SKILLHUB_CLOUD_URL=http://localhost:8080 \
go run ./apps/desktop -preview -examples
```

```sh
# 终端 3
make ui
```

```sh
# 终端 4
make screenshots
```

采集结果保存在 `docs/images/`。脚本将演示技能安装到演示工作区自己的项目目录中，并采集实际运行页面；全局配置仅在演示数据库中设置显示路径，不写入渠道全局文件。浏览器需要已安装 Chrome，也可通过 `SKILLHUB_CHROME` 指定可执行文件。
