# SkillHub 后端 · 宝塔 Linux 部署包

本包为预编译 GoFrame 后端，版本见 VERSION，CPU 架构见 ARCH。不包含桌面客户端；Linux 服务器无需安装 Go、Node、MySQL 或独立 SQLite 服务。SQLite 引擎与数据库迁移已编入程序。

## 1. 选择部署包

在服务器终端执行 `uname -m`：

| 结果 | 使用的包 |
| --- | --- |
| x86_64 / amd64 | linux-amd64 |
| aarch64 / arm64 | linux-arm64 |

运行脚本依赖 Bash 与 util-linux 的 flock；独立启停脚本的健康检查使用 curl。使用 OSS 时系统还需要正常的 CA 证书库（发行版的 ca-certificates 包）。

## 2. 上传、解压与配置

在宝塔文件管理中上传 ZIP，解压后将包内目录放到 `/www/server/skillhub`。以下命令在服务器上执行；如使用其他目录，请替换实际路径。

```bash
cd /www/server/skillhub
chmod +x bin/skillhub-server scripts/*.sh
cp -n config/server.env.example config/server.env
chmod 600 config/server.env
```

用宝塔文件编辑器打开 `config/server.env`，首次启动必须填写：

```bash
SKILLHUB_ADMIN_EMAIL='你的管理员邮箱'
SKILLHUB_ADMIN_PASSWORD='你设置的10到72字节密码'
```

配置文件使用 Bash 赋值语法，密码与 OSS 值应正确加引号；不要将真实配置提交到源码仓库。程序不提供默认管理员密码。首次管理员邮箱应尚未在该数据库注册；初始化变量不会把已有普通账号自动提升为管理员。

默认监听 `127.0.0.1:8080`，数据保存在安装目录的 `data/`。更换端口时，同步修改 Nginx/宝塔反代目标。第一次启动后可清空管理员密码配置，已创建账号仍可正常登录。

## 3. 先启动验证

```bash
cd /www/server/skillhub
bash scripts/start.sh
bash scripts/status.sh
curl --noproxy '*' http://127.0.0.1:8080/health
```

应返回 `{"status":"ok","version":"0.1.0"}`。独立启动日志位于 `logs/server.log`。

```bash
bash scripts/stop.sh
```

`start.sh` 是后台启动器；宝塔、Supervisor、systemd 托管时应使用前台入口 `scripts/run.sh`。一套目录只选择一种托管方式。

## 4. 宝塔进程托管

推荐使用宝塔的“网站 → 其他项目”或“进程守护管理器”，托管能自动加载配置的前台脚本。填写：

| 项目项 | 值 |
| --- | --- |
| 项目名称 | skillhub |
| 工作目录 | /www/server/skillhub |
| 执行文件 | /www/server/skillhub/scripts/run.sh |
| 启动命令 | /bin/bash /www/server/skillhub/scripts/run.sh |
| 运行用户 | www |
| 项目端口 | 8080 |
| 开机启动 | 开启 |

托管前先停止第 3 步的独立进程，并确保 www 用户能读配置、写数据目录：

```bash
cd /www/server/skillhub
bash scripts/stop.sh
mkdir -p data logs run
chown -R www:www /www/server/skillhub
chmod 600 config/server.env
```

Supervisor 配置示例见 `service/supervisor.conf.example`。如果面板只提供“Go项目”，也可以直接选择 `bin/skillhub-server`，但需要在面板环境变量中逐项填写配置，尤其是绝对路径 `SKILLHUB_SERVER_DATA=/www/server/skillhub/data`；直接运行二进制不会自动读取 server.env。

宝塔不同版本的菜单可能有所不同；也可独立使用附带的 systemd 模板。模板默认目录和运行用户同上，调整后安装：

```bash
cp service/skillhub.service /etc/systemd/system/skillhub.service
systemctl daemon-reload
systemctl enable --now skillhub
systemctl status skillhub
journalctl -u skillhub -n 100 --no-pager
```

## 5. 域名、HTTPS 与 WebSocket

在宝塔创建反向代理站点，将 API 域名转发到 `http://127.0.0.1:8080`，申请 SSL 证书并启用 HTTPS。此程序是 API 后端，根路径 `/` 返回 404 正常，使用 `/health` 检查。

面板生成反代时开启 WebSocket，并保留 Authorization Header。若手动调整，参考 `nginx/skillhub.locations.conf`：这是 server 块内的 location 片段，不是完整站点配置。替换本站相应 location，不要重复添加同名块，不要覆盖宝塔已生成的证书路径。修改后使用宝塔的配置检查或 Nginx `-t`，成功后重载。

实时推送入口为 `/api/v1/events`，正常业务入口为 `/api/v1/*`。反代应保留完整路径，上传大小至少 64 MiB。8080 仅用于本机反代，公网访问域名的 443 即可。

部署完成后在 SkillHub 客户端“账号与设置”将云端地址改为 `https://你的API域名`，不附加 `/api/v1`，再用本次初始化的管理员账号登录。

## 6. OSS

留空 OSS_BUCKET 时，文件使用本服务器 `data/objects/` 存储，可以完整使用同步和发布功能。启用阿里云 OSS 时在 server.env 配置：

```bash
OSS_REGION='你的地域，例如cn-hangzhou'
OSS_ENDPOINT='你的OSS Endpoint，或按SDK配置留空'
OSS_BUCKET='你的私有Bucket名称'
OSS_ACCESS_KEY_ID='你的服务端凭证ID'
OSS_ACCESS_KEY_SECRET='你的服务端凭证Secret'
```

重启托管进程后生效。默认存储目录与 OSS 是两种对象存储后端；已有对象不会因更改配置自动迁移。首次部署前选择存储方式；后续迁移需要同时保持数据库引用与对象文件一致。

## 7. 升级、备份与排查

- 升级前通过当前进程管理器停止服务，再备份完整 data 目录和真实配置文件；使用 OSS 时还要备份对应对象。
- 停止服务后复制整个 data 可获得一致的数据库与本地文件备份；不要只拷贝运行中的 cloud.db 而遗漏 WAL。
- 升级替换 bin 和脚本，保留 data、config/server.env；迁移由新程序启动时执行。不要用含空 data 的新目录覆盖现有数据。
- 502：先检查本机 /health、端口、运行用户和日志；exec format error 通常是 CPU 包选错。
- 通知断开：检查 WebSocket 开关、Upgrade/Connection、长连接超时和域名证书。
- 没有管理后台：用初始化的管理员账号登录；注册页面新建账号默认是普通用户。

接口文档见 `docs/api.md`。包内 SHA256SUMS 可在首次修改模板前用 `sha256sum -c SHA256SUMS` 校验；配置中的真实密码不在发行包中。

## 官方参考

- [宝塔 Go 项目](https://docs.bt.cn/user-guide/site/go/)
- [宝塔其他项目](https://docs.bt.cn/user-guide/site/other/)
- [宝塔反向代理](https://docs.bt.cn/user-guide/site/reverse-proxy/)
- [Nginx WebSocket 转发](https://nginx.org/en/docs/http/websocket.html)

本包经过 Linux 交叉编译和文件完整性检查；当前打包环境为 macOS，尚未在你的宝塔服务器上实际启动。
