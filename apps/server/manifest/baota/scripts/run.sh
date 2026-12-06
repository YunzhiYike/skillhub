#!/usr/bin/env bash
# Foreground entry point for BT Panel, Supervisor and systemd.
set -euo pipefail
source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)/common.sh"
load_config

if [[ "$(uname -s)" != Linux ]]; then
    printf '此部署包用于 Linux；macOS 请使用源码或桌面客户端。\n' >&2
    exit 1
fi
expected="$(cat -- "$INSTALL_DIR/ARCH")"
case "$(uname -m)" in
    x86_64|amd64) actual=amd64 ;;
    aarch64|arm64) actual=arm64 ;;
    *) printf '不支持的服务器架构：%s\n' "$(uname -m)" >&2; exit 1 ;;
esac
if [[ "$expected" != "$actual" ]]; then
    printf '架构不匹配：当前服务器为 %s，本部署包为 %s。\n' "$actual" "$expected" >&2
    exit 1
fi
if ! command -v flock >/dev/null 2>&1; then
    printf '缺少 flock，请先安装 util-linux。\n' >&2
    exit 1
fi
if [[ ! -x "$SERVER_BIN" ]]; then
    printf '请先执行 chmod +x bin/skillhub-server scripts/*.sh。\n' >&2
    exit 1
fi
if [[ ! -s "$SKILLHUB_SERVER_DATA/cloud.db" ]]; then
    if [[ -z "${SKILLHUB_ADMIN_EMAIL:-}" || -z "${SKILLHUB_ADMIN_PASSWORD:-}" ]]; then
        printf '首次启动请在 config/server.env 填写管理员邮箱和 10–72 字节密码。\n' >&2
        exit 1
    fi
fi
mkdir -p -- "$INSTALL_DIR/run" "$INSTALL_DIR/logs" "$SKILLHUB_SERVER_DATA"
# The lock is inherited by the Go process; all supplied launchers use this entry.
exec 8>"$INSTALL_DIR/run/server.lock"
if ! flock -n 8; then
    printf '此目录已有运行中的 SkillHub 服务，请勿重复启动。\n' >&2
    exit 1
fi
printf '%s\n' "$$" > "$PID_FILE"
cd -- "$INSTALL_DIR"
exec "$SERVER_BIN"
