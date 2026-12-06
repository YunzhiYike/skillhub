#!/usr/bin/env bash
set -euo pipefail
umask 077

INSTALL_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
ENV_FILE="${SKILLHUB_ENV_FILE:-$INSTALL_DIR/config/server.env}"
PID_FILE="$INSTALL_DIR/run/skillhub.pid"
SERVER_BIN="$INSTALL_DIR/bin/skillhub-server"

load_config() {
    if [[ ! -f "$ENV_FILE" ]]; then
        printf '请先复制 config/server.env.example 为 config/server.env 并填写配置。\n' >&2
        return 1
    fi
    set -a
    # shellcheck source=/dev/null
    source "$ENV_FILE"
    set +a
    export SKILLHUB_SERVER_ADDR="${SKILLHUB_SERVER_ADDR:-127.0.0.1:8080}"
    export SKILLHUB_SERVER_DATA="${SKILLHUB_SERVER_DATA:-$INSTALL_DIR/data}"
    export SKILLHUB_SEED_EXAMPLES="${SKILLHUB_SEED_EXAMPLES:-0}"
    if [[ "$SKILLHUB_SERVER_DATA" != /* ]]; then
        printf 'SKILLHUB_SERVER_DATA 必须为空或为绝对路径。\n' >&2
        return 1
    fi
    local address="$SKILLHUB_SERVER_ADDR"
    case "$address" in
        0.0.0.0:*) address="127.0.0.1:${address#0.0.0.0:}" ;;
        '[::]:'*) address="[::1]:${address#'[::]:'}" ;;
    esac
    HEALTH_URL="${SKILLHUB_HEALTH_URL:-http://$address/health}"
}

running_pid() {
    [[ -r "$PID_FILE" ]] || return 1
    local candidate executable
    candidate="$(cat -- "$PID_FILE")"
    [[ "$candidate" =~ ^[1-9][0-9]*$ ]] || return 1
    kill -0 "$candidate" 2>/dev/null || return 1
    executable="$(readlink -- "/proc/$candidate/exe" 2>/dev/null)" || return 1
    executable="${executable% (deleted)}"
    [[ "$executable" == "$SERVER_BIN" ]] || return 1
    printf '%s\n' "$candidate"
}
