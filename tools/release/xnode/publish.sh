#!/usr/bin/env bash
# Integrating PM only: publish a new immutable candidate, never replace assets.
set -euo pipefail
if [[ $# -ne 2 || ! $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$ || ! $2 =~ ^[0-9a-f]{40}$ ]]; then
 printf 'usage: %s <new-tag> <exact-source-commit>\n' "${0##*/}" >&2
 exit 2
fi
tag=$1
expected_commit=$2
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
cd "$repo_root"
[[ $(git rev-parse HEAD) == "$expected_commit" ]] || { printf 'source commit differs\n' >&2; exit 1; }
[[ -z $(git status --porcelain) ]] || { printf 'source checkout must be clean\n' >&2; exit 1; }
# Query the exact ref before any remote mutation; transport errors stop here.
existing=$(git ls-remote --tags https://github.com/wcyws/xui.git "refs/tags/$tag" "refs/tags/$tag^{}")
[[ -z $existing ]] || { printf 'tag already exists; choose a new version\n' >&2; exit 1; }
if git show-ref --verify --quiet "refs/tags/$tag"; then printf 'local tag already exists\n' >&2; exit 1; fi
out_dir="$repo_root/.local/releases/$tag"
"$script_dir/build-artifacts.sh" "$tag" "$out_dir"
# Create a lightweight exact-commit tag via the fixed repository API. Existing
# refs/releases are never forced or clobbered. An interrupted release is left
# for PM inspection rather than automatically replayed.
gh api --method POST repos/wcyws/xui/git/refs -f "ref=refs/tags/$tag" -f "sha=$expected_commit" >/dev/null
gh release create "$tag" --repo wcyws/xui --verify-tag --draft --prerelease --latest=false \
 --title "$tag" --notes "XUI Node artifacts built from $expected_commit. Candidate pending Bootstrap acceptance." "$out_dir/"*
# The by-tag endpoint only resolves published releases. Authenticated release
# listing includes drafts for a publisher; require one exact tag, then read ID.
release_id=$(gh api 'repos/wcyws/xui/releases?per_page=100' --paginate --jq ".[] | select(.tag_name == \"$tag\") | .id")
[[ $release_id =~ ^[0-9]+$ ]] || { printf 'expected one release ID for exact tag\n' >&2; exit 1; }
gh api "repos/wcyws/xui/releases/$release_id" > "$out_dir/release-draft.json"
python3 - "$out_dir" "$tag" <<'PY'
import hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1]);r=json.loads((root/'release-draft.json').read_text())
assert r['draft'] and r['tag_name']==sys.argv[2]
expected={p.name:p for p in root.iterdir() if p.name!='release-draft.json'}
assets={a['name']:a for a in r['assets']}
assert assets.keys()==expected.keys()
for name,p in expected.items():
 a=assets[name];data=p.read_bytes()
 assert a['size']==len(data) and a['digest']=='sha256:'+hashlib.sha256(data).hexdigest(),name
PY
gh release edit "$tag" --repo wcyws/xui --draft=false --prerelease --latest=false
printf 'Published explicit prerelease %s at %s; real Bootstrap acceptance and final release promotion remain PM-owned.\n' "$tag" "$expected_commit"
