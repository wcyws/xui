#!/usr/bin/env bash
set -euo pipefail
if [[ $# -ne 2 || ! $1 =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
 printf 'usage: %s <version> <outDir>\n' "${0##*/}" >&2
 exit 2
fi
version=$1
out_dir=$2
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
source_commit=$(git -C "$repo_root" rev-parse HEAD)
stage_dir=$(mktemp -d)
trap 'rm -rf -- "$stage_dir"' EXIT
for arch in amd64 arm64; do
 for binary in xnode xnode-agent; do
  version_var=xnodeVersion
  [[ $binary != xnode-agent ]] || version_var=agentVersion
  (
   cd "$repo_root"
   # Go otherwise discovers the enclosing shared checkout in linked worktrees.
   export GIT_DIR GIT_WORK_TREE
   GIT_DIR=$(git rev-parse --absolute-git-dir)
   GIT_WORK_TREE=$repo_root
   CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath \
    -ldflags "-X main.${version_var}=${version}" \
    -o "$stage_dir/${binary}-${version}-linux-${arch}" "./cmd/$binary"
  )
 done
done
python3 - "$stage_dir" "$version" "$source_commit" <<'PY'
import hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1]);version=sys.argv[2];commit=sys.argv[3]
assets=[]
for binary in ('xnode','xnode-agent'):
 for arch in ('amd64','arm64'):
  name=f'{binary}-{version}-linux-{arch}'
  assets.append({'name':name,'sha256':hashlib.sha256((root/name).read_bytes()).hexdigest()})
(root/'manifest.json').write_text(json.dumps({'version':version,'source_commit':commit,'assets':assets},separators=(',',':'))+'\n')
(root/'SHA256SUMS').write_text(''.join(f'{a["sha256"]}  {a["name"]}\n' for a in assets))
PY
mkdir -p -- "$out_dir"
find "$out_dir" -mindepth 1 -maxdepth 1 -exec rm -rf -- {} +
mv -- "$stage_dir/"* "$out_dir/"
