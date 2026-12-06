#!/usr/bin/env bash
# Standalone background launcher. Do not use underneath a process supervisor.
set -euo pipefail
source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)/common.sh"
load_config
if ! command -v flock >/dev/null 2>&1; then
    printf '缺少 flock，请先安装 util-linux。\n' >&2
    exit 1
fi
if ! command -v curl >/dev/null 2>&1; then
    printf '缺少 curl，请先安装 curl，或通过进程管理器运行 scripts/run.sh。\n' >&2
    exit 1
fi
mkdir -p -- "$INSTALL_DIR/run" "$INSTALL_DIR/logs"
exec 9>"$INSTALL_DIR/run/launcher.lock"
if ! flock -n 9; then
    printf '另一个启动操作正在执行，请稍后检查状态。\n' >&2
    exit 1
fi
if pid="$(running_pid)"; then
    printf 'SkillHub 已在运行，PID=%s。\n' "$pid"
    exit 0
fi
nohup "$INSTALL_DIR/scripts/run.sh" >> "$INSTALL_DIR/logs/server.log" 2>&1 < /dev/null 9>&- &
child=$!
for ((attempt=0; attempt<30; attempt++)); do
    if ! kill -0 "$child" 2>/dev/null; then
        printf '启动失败，请检查 logs/server.log。\n' >&2
        exit 1
    fi
    if pid="$(running_pid)" && curl --noproxy '*' --fail --silent --max-time 1 "$HEALTH_URL" >/dev/null; then
        printf 'SkillHub 已启动，PID=%s，健康检查：%s\n' "$pid" "$HEALTH_URL"
        exit 0
    fi
    sleep 0.5
done
printf '进程尚未通过健康检查，请运行 scripts/status.sh 并检查 logs/server.log。\n' >&2
exit 1
