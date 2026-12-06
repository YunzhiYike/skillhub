#!/usr/bin/env bash
set -euo pipefail
source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)/common.sh"
load_config
if ! pid="$(running_pid)"; then
    printf 'SkillHub 未运行，或运行用户没有权限检查该进程。\n'
    exit 1
fi
printf 'SkillHub 运行中，PID=%s\n' "$pid"
if command -v curl >/dev/null 2>&1; then
    printf '健康检查：'
    curl --noproxy '*' --fail --silent --show-error --max-time 3 "$HEALTH_URL"
    printf '\n'
fi
