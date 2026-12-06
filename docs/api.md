# 云端接口

前缀 `/api/v1`。成功响应为 `{"data": ...}`，错误响应为 `{"error":{"code":"...","message":"..."},"requestId":"..."}`，HTTP 状态码反映实际结果。

除公开广场、获取已审核内容、注册和登录外，接口使用 `Authorization: Bearer <token>`。管理员接口同时校验数据库中的角色。请求体上限为 64 MiB。

| 方法 | 路径 | 内容 |
| --- | --- | --- |
| POST | `/auth/register` | email、password（10–72 字节）、name；返回 token 和 user |
| POST | `/auth/login` | email、password；返回 token 和 user |
| GET | `/auth/me` | 当前账号 |
| POST | `/auth/logout` | 撤销当前 token |
| GET | `/marketplace` | 每个技能最新已审核版本 |
| POST | `/marketplace/acquire` | id；返回完整公开 Skill，并记录获取次数 |
| POST | `/marketplace/subscribe` | id、enabled；订阅此作者此技能后续审核通过版本 |
| GET | `/sync` | 当前用户私有库的完整版本记录 |
| POST | `/sync` | skill、expectedRevision；冲突返回 409 |
| GET | `/publications` | 当前用户提交记录 |
| POST | `/publications` | skill；提交不可变版本快照 |
| GET | `/notifications` | 最近 500 条当前用户消息 |
| POST | `/notifications/read` | id，或 `all` |
| GET | `/events` | 需 Bearer Header 的 WebSocket，回放持久化通知 |
| GET | `/admin/reviews` | 管理员查看所有提交及版本文件 |
| POST | `/admin/reviews` | id、status（approved/rejected/withdrawn）、reason |
| POST | `/admin/announcements` | title、body；为现有用户持久化通知 |

健康检查：`GET /health`，返回状态和版本。

Skill DTO 的文件是 `{path, content, encoding?}`，二进制附件的 encoding 为 `base64`，其他文件是 UTF-8 文本。具体契约见 `contract/types.go`。

Skill 名称支持 1–64 个 Unicode 码点：中文等文字、数字、emoji、连字符和下划线，允许 emoji 开头及其组合序列，不允许路径分隔符或控制字符。长名称或星号键帽表情使用稳定的安全安装目录名，元数据中的名称保持完整。客户端与服务端使用同一份 Go 校验。自定义分类随 Skill.category 传输；本地创建的空分类保存在桌面工作区。

## 状态与冲突

- 发布状态：`draft`（本机）、`pending`、`approved`、`rejected`、`withdrawn`。
- 同步状态：`local`、`pending`、`synced`、`conflict`。
- 本地任务：`queued`、`running`、`completed`、`failed`、`partial`、`cancelled`。
- 权限错误：401/403；不存在或无权访问的具体资源：404；状态或修订冲突：409；参数问题：400。

## WebSocket

桌面端 Go Client 通过认证 Header 连接，不在 URL 中传递 token。服务器不接受浏览器 Origin 建立该桌面事件连接；WebView 通过 Wails 接收 Go 转发的刷新事件。

事件结构为 `{id,type,resourceId,createdAt}`。事件只通知重新获取数据，最终审核/任务状态以持久化数据为准。客户端按 ID 去重，重连补取消息，不因重复事件重复执行安装。
