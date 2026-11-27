#!/bin/sh
# The release command verifies this installer and the Docker save archive first.
set -eu
bundle=$(cd "$(dirname "$0")" && pwd -P)
image=$(cat "$bundle/image.name")
image_id=$(cat "$bundle/image.id")
manifest_id=$(cat "$bundle/image.manifest-id")
archive="$bundle/controller.tar"
name=xui-controller
root=${XUI_HOME:-"$HOME/.local/share/xui-controller"}
case "$root" in /*) ;; *) echo 'XUI_HOME 需要绝对路径' >&2; exit 1;; esac
umask 077
mkdir -p "$root"
root=$(cd "$root" && pwd -P)
key="$root/secrets/controller-key.b64"

matches_bundle() {
    case "$1" in "$image_id"|"$manifest_id") return 0;; esac
    return 1
}

# Serialize first-time key generation and container creation in this installation.
exec 9>"$root/.install.lock"
flock 9

container=$(docker container ls --all --no-trunc --filter "name=^/$name\$" --format '{{.ID}}')
if [ -n "$container" ]; then
    owner=$(docker container inspect --format '{{index .Config.Labels "org.xui.install-dir"}}' "$container")
    container_image=$(docker container inspect --format '{{.Image}}' "$container")
    if [ "$owner" != "$root" ] || ! matches_bundle "$container_image"; then
        echo '已有同名容器属于其他安装目录或版本。请核对原安装。' >&2; exit 1
    fi
fi

tagged_image=$(docker image ls --no-trunc --format '{{.ID}}' "$image")
if [ -z "$tagged_image" ]; then
    docker load -i "$archive"
fi
loaded_id=$(docker image inspect --format '{{.Id}}' "$image")
if ! matches_bundle "$loaded_id"; then
    echo '本地同名镜像与指定版本不同' >&2; exit 1
fi

mkdir -p "$root/data" "$root/secrets"
if [ ! -e "$key" ]; then
    if [ -n "$container" ] || [ -n "$(ls -A "$root/data")" ]; then
        echo '已有数据，缺少原密钥。请恢复原 controller-key.b64 后重试。' >&2
        exit 1
    fi
    tmp=$(mktemp "$root/secrets/.key.XXXXXX")
    trap 'rm -f "$tmp"' EXIT
    openssl rand -base64 32 > "$tmp"
    mv "$tmp" "$key"
fi

if [ -n "$container" ]; then
    docker start "$container" >/dev/null
else
    container=$(docker run -d --name "$name" --pull never --restart unless-stopped \
        --label "org.xui.install-dir=$root" \
        --publish "${XUI_BIND:-127.0.0.1}:18032:80" \
        --mount "type=bind,src=$root/data,dst=/var/lib/xui" \
        --mount "type=bind,src=$key,dst=/run/secrets/xui-controller-secret-key,readonly" \
        --env XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 "$loaded_id")
fi
echo "中心监听 $(docker port "$container" 80/tcp)，浏览器打开 /nodes；数据目录 $root"
