#!/usr/bin/env bash
set -euo pipefail
source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)/common.sh"
if ! pid="$(running_pid)"; then
    printf '本目录没有可确认的运行进程；不会终止其他服务。\n'
    exit 0
fi
kill -TERM "$pid"
for ((attempt=0; attempt<45; attempt++)); do
    if ! running_pid >/dev/null; then
        if [[ -f "$PID_FILE" && "$(cat -- "$PID_FILE")" == "$pid" ]]; then rm -f -- "$PID_FILE"; fi
        printf 'SkillHub 已停止。\n'
        exit 0
    fi
    sleep 1
done
printf '进程仍在退出，请检查日志；脚本未强制杀死进程。\n' >&2
exit 1
