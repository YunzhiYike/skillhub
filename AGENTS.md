# SkillHub 工程约定

- 云端采用 GoFrame，桌面端采用 Wails v2 + React + TypeScript，按 go.mod 锁定版本开发。
- 本仓库使用一个 Go module；apps/server 与 apps/desktop 各自持有私有实现，不相互引用 internal 包。
- contract 只保存通信 DTO，不包含数据库实体、密钥或框架依赖。
- 原型图对应工作台、我的 Skills、项目、渠道、同步、广场、发布、消息和编辑器；深色是全局主题，默认跟随系统。
- 真实安装测试必须使用临时目录，不修改当前用户的 Codex、Cursor、Claude 等真实配置。
- 本地个人功能无需登录；云端发布、同步与管理员操作必须经过服务端认证及资源归属检查。
- 未配置 OSS 时可使用本地开发对象存储；不得声称已验证真实 OSS 或未测试的操作系统。
- 验证命令见 Makefile 与 README.md。长任务和通知必须落库，WebSocket 事件不能替代数据库状态。
