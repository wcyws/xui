#!/bin/sh
set -eu

data=/data
key="$data/controller-key.b64"

# Reuse the installer's empty-directory check and atomic key publication.
(
    # Lock the directory itself so initialization leaves no lock file in /data.
    flock -x 9
    if [ ! -e "$key" ]; then
        contents=$(ls -A "$data")
        if [ -n "$contents" ]; then
            echo '已有数据，缺少原密钥。请恢复 /data/controller-key.b64 后重试。' >&2
            exit 1
        fi
        umask 077
        tmp=$(mktemp "$data/.key.XXXXXX")
        trap 'rm -f "$tmp"' EXIT
        openssl rand -base64 32 > "$tmp"
        mv "$tmp" "$key"
    fi
) 9<"$data"

export XUI_CONTROLLER_SECRET_KEY_FILE="$key"
exec /usr/local/bin/xpanel-controller "$@"
