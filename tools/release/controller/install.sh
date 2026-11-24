#!/bin/sh
# The release command verifies this installer and the Docker save archive first.
set -eu
bundle=$(cd "$(dirname "$0")" && pwd -P)
image=$(cat "$bundle/image.name")
image_id=$(cat "$bundle/image.id")
archive="$bundle/controller.tar"
name=xui-controller
root=${XUI_HOME:-"$HOME/.local/share/xui-controller"}
case "$root" in /*) ;; *) echo 'XUI_HOME 需要绝对路径' >&2; exit 1;; esac
umask 077
mkdir -p "$root/data" "$root/secrets"
root=$(cd "$root" && pwd -P)
key="$root/secrets/controller-key.b64"

# Serialize first-time key generation and container creation in this installation.
exec 9>"$root/.install.lock"
flock 9
if [ ! -e "$key" ]; then
    if [ -n "$(ls -A "$root/data")" ]; then
        echo '已有数据，缺少原密钥。请恢复原 controller-key.b64 后重试。' >&2
        exit 1
    fi
    tmp=$(mktemp "$root/secrets/.key.XXXXXX")
    trap 'rm -f "$tmp"' EXIT
    openssl rand -base64 32 > "$tmp"
    mv "$tmp" "$key"
fi

if ! docker image inspect "$image" >/dev/null 2>&1; then
    docker load -i "$archive"
fi
test "$(docker image inspect --format '{{.Id}}' "$image")" = "$image_id" || {
    echo '本地同名镜像与指定版本不同' >&2; exit 1;
}
if docker container inspect "$name" >/dev/null 2>&1; then
    owner=$(docker inspect --format '{{index .Config.Labels "org.xui.install-dir"}}' "$name")
    test "$owner" = "$root" && test "$(docker inspect --format '{{.Image}}' "$name")" = "$image_id" || {
        echo '已有同名容器属于其他安装目录或版本。请核对原安装。' >&2; exit 1;
    }
    docker start "$name" >/dev/null
else
    docker run -d --name "$name" --restart unless-stopped \
        --label "org.xui.install-dir=$root" \
        --publish "${XUI_BIND:-127.0.0.1}:18032:80" \
        --mount "type=bind,src=$root/data,dst=/var/lib/xui" \
        --mount "type=bind,src=$key,dst=/run/secrets/xui-controller-secret-key,readonly" \
        --env XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 "$image" >/dev/null
fi
echo "中心监听 $(docker port "$name" 80/tcp)，浏览器打开 /nodes；数据目录 $root"
