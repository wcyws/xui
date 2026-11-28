#!/usr/bin/env bash
# Integrating PM only: publish a new immutable candidate, never replace assets.
set -euo pipefail
if [[ $# -ne 2 || ! $2 =~ ^[0-9a-f]{40}$ ]]; then
 printf 'usage: %s <new-tag> <exact-source-commit>\n' "${0##*/}" >&2
 exit 2
fi
tag=$1
expected_commit=$2
if [[ $tag == management-v0.1.7-pm07.17 || $tag == management-v0.1.7-pm07.18 || $tag == management-v0.1.7-pm07.19 ||
      $tag == management-v0.1.7-pm07.21 || $tag == management-v0.1.7-pm07.22 ||
      $tag == management-v0.1.7-pm07.23 ]]; then
  candidate_use='Candidate for explicit managed Node component updates.'
elif [[ $tag == bootstrap-v0.1.7-pm07.20 || $tag == bootstrap-v0.1.7-pm07.24 ||
        $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$ ]]; then
  candidate_use='Candidate pending Bootstrap acceptance.'
else
  printf 'invalid exact release tag: %s\n' "$tag" >&2
  exit 2
fi
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
cd "$repo_root"
[[ $(git rev-parse HEAD) == "$expected_commit" ]] || { printf 'source commit differs\n' >&2; exit 1; }
[[ -z $(git status --porcelain) ]] || { printf 'source checkout must be clean\n' >&2; exit 1; }
# Query the exact ref before any remote mutation; transport errors stop here.
existing=$(git ls-remote --tags https://github.com/wcyws/xui-releases.git "refs/tags/$tag" "refs/tags/$tag^{}")
[[ -z $existing ]] || { printf 'tag already exists; choose a new version\n' >&2; exit 1; }
if git show-ref --verify --quiet "refs/tags/$tag"; then printf 'local tag already exists\n' >&2; exit 1; fi
out_dir="$repo_root/.local/releases/$tag"
"$script_dir/build-artifacts.sh" "$tag" "$out_dir"
# Publish only manifest bytes via Contents API. Omitting sha makes this a
# create-only operation: an existing metadata file fails instead of overwriting.
# No private Git object or source tree is sent to the public repository.
metadata_payload=$(python3 - "$out_dir/manifest.json" "$tag" <<'PYMETA'
import base64,json,pathlib,sys
print(json.dumps({'message':'Release metadata '+sys.argv[2],
 'content':base64.b64encode(pathlib.Path(sys.argv[1]).read_bytes()).decode('ascii')}))
PYMETA
)
metadata_commit=$(gh api --method PUT "repos/wcyws/xui-releases/contents/releases/$tag.json" --input - --jq '.commit.sha' <<<"$metadata_payload")
[[ $metadata_commit =~ ^[0-9a-f]{40}$ ]] || { printf 'invalid public metadata commit\n' >&2; exit 1; }
gh api --method POST repos/wcyws/xui-releases/git/refs -f "ref=refs/tags/$tag" -f "sha=$metadata_commit" >/dev/null
gh release create "$tag" --repo wcyws/xui-releases --verify-tag --draft --prerelease --latest=false \
 --title "$tag" --notes "XUI Node artifacts built from $expected_commit. $candidate_use" "$out_dir/"*
# The by-tag endpoint only resolves published releases. Authenticated release
# listing includes drafts for a publisher; require one exact tag, then read ID.
release_id=$(gh api 'repos/wcyws/xui-releases/releases?per_page=100' --paginate --jq ".[] | select(.tag_name == \"$tag\") | .id")
[[ $release_id =~ ^[0-9]+$ ]] || { printf 'expected one release ID for exact tag\n' >&2; exit 1; }
gh api "repos/wcyws/xui-releases/releases/$release_id" > "$out_dir/release-draft.json"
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
gh release edit "$tag" --repo wcyws/xui-releases --draft=false --prerelease --latest=false
printf 'Published explicit prerelease %s: source H=%s metadata R=%s; acceptance and promotion remain PM-owned.\n' "$tag" "$expected_commit" "$metadata_commit"
