#!/usr/bin/env bash
# Verification entrypoint for ZSB-E10: reconciles the generator's
# object-identity codec index against an INDEPENDENT import-aware AST-only
# scan (astscan, go/parser — no go/types) and against an INDEPENDENT shell
# recomputation of the artifact's input hashes (git show + sha256sum).
#
# Usage:
#   verify.sh <source-checkout> <source-commit> <artifact.json> <out-reconciliation.json>
#
# Exits non-zero (and still writes the reconciliation JSON with pass=false)
# when any check fails. All intermediate outputs live in a temp dir OUTSIDE
# the repository; only <out-reconciliation.json> is written at the given path.
set -euo pipefail

if [[ "$#" -ne 4 ]]; then
	echo "usage: $0 <source-checkout> <source-commit> <artifact.json> <out-reconciliation.json>" >&2
	exit 2
fi

SOURCE="$1"
SOURCE_COMMIT="$2"
ARTIFACT="$3"
OUT="$4"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

TMP="$(mktemp -d -t zsb-e10-verify-XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

CACHE_DIR="${ZSB_E10_CACHE_DIR:-}"
OWN_CACHE=""
if [[ -z "$CACHE_DIR" ]]; then
	OWN_CACHE="$(mktemp -d -t zsb-e10-verify-cache-XXXXXX)"
	trap 'rm -rf "$OWN_CACHE" "$TMP"' EXIT
	CACHE_DIR="$OWN_CACHE"
fi
export GOCACHE="$CACHE_DIR/gocache"
export GOMODCACHE="$CACHE_DIR/gomodcache"
export GOPATH="$CACHE_DIR/gopath"
mkdir -p "$GOCACHE" "$GOMODCACHE" "$GOPATH"

# 1. Independent AST scan (stdlib-only; same provenance gate inside).
( cd "$SCRIPT_DIR" && go build -o "$TMP/astscan" ./astscan )
"$TMP/astscan" -source "$SOURCE" -source-commit "$SOURCE_COMMIT" -out "$TMP/astscan.json"

# 2. Independent input-hash recomputation with git show + sha256sum.
git -C "$SOURCE" ls-tree -r --name-only "$SOURCE_COMMIT" | grep '\.go$' \
	| grep -v '_test\.go$' | grep -v '^vendor/' | grep -v '^zcode_docs/' | sort >"$TMP/files.txt"

# Classify each candidate file as "gen" (generated header marker before the
# package clause — same rule as the generator) or "prod"; print "<status> <path>".
while IFS= read -r p; do
	status="$(git -C "$SOURCE" show "$SOURCE_COMMIT:$p" | awk 'NF {if ($0 ~ /^package /) {print "prod"; exit} if ($0 ~ /^\/\/ Code generated .* DO NOT EDIT\.$/) {print "gen"; exit}}')"
	printf '%s %s\n' "$status" "$p"
done <"$TMP/files.txt" >"$TMP/status.txt"

GEN_COUNT="$(grep -c '^gen ' "$TMP/status.txt" || true)"
PROD_COUNT="$(grep -c '^prod ' "$TMP/status.txt" || true)"

: >"$TMP/prodhashes.txt"
while IFS= read -r p; do
	[[ "$p" == prod* ]] || continue
	path="${p#prod }"
	h="$(git -C "$SOURCE" show "$SOURCE_COMMIT:$path" | sha256sum | cut -d' ' -f1)"
	printf '%s\n%s\n' "$path" "$h" >>"$TMP/prodhashes.txt"
done <"$TMP/status.txt"
PROD_HASH="$(sha256sum <"$TMP/prodhashes.txt" | cut -d' ' -f1)"
GOMOD_HASH="$(git -C "$SOURCE" show "$SOURCE_COMMIT:go.mod" | sha256sum | cut -d' ' -f1)"
GOSUM_HASH="$(git -C "$SOURCE" show "$SOURCE_COMMIT:go.sum" | sha256sum | cut -d' ' -f1)"
INPUTS_HASH="$( { cat "$TMP/prodhashes.txt"; printf 'go.mod\n%s\ngo.sum\n%s\n' "$GOMOD_HASH" "$GOSUM_HASH"; } | sha256sum | cut -d' ' -f1)"

jq -S -n \
	--arg source_commit "$SOURCE_COMMIT" \
	--arg prod_hash "$PROD_HASH" --arg gomod_hash "$GOMOD_HASH" \
	--arg gosum_hash "$GOSUM_HASH" --arg inputs_hash "$INPUTS_HASH" \
	--argjson prod_count "$PROD_COUNT" --argjson gen_count "$GEN_COUNT" \
	--slurpfile art "$ARTIFACT" --slurpfile scan "$TMP/astscan.json" '
	( $art[0].meta.source_base_commit == $source_commit ) as $commit_ok
	| ( $art[0].meta.prod_go_files_sha256 == $prod_hash ) as $prodhash_ok
	| ( $art[0].meta.go_mod_sha256 == $gomod_hash ) as $gomodhash_ok
	| ( $art[0].meta.go_sum_sha256 == $gosum_hash ) as $gosumhash_ok
	| ( $art[0].meta.inputs_sha256 == $inputs_hash ) as $inputshash_ok
	| ( $art[0].meta.prod_go_file_count == $prod_count ) as $prodcount_ok
	| ( [$art[0].codec_sites[] | select(.kind == "marshal" and .function == "encoding/json.Marshal")] | length ) as $gen_marshal
	| ( [$art[0].codec_sites[] | select(.kind == "marshal" and .function == "encoding/json.MarshalIndent")] | length ) as $gen_marshalindent
	| ( [$art[0].codec_sites[] | select(.kind == "unmarshal")] | length ) as $gen_unmarshal
	| ( [$art[0].codec_sites[] | select(.kind == "new_encoder")] | length ) as $gen_new_encoder
	| ( [$art[0].codec_sites[] | select(.kind == "new_decoder")] | length ) as $gen_new_decoder
	| ( [$art[0].codec_sites[] | select(.kind == "encoder_encode")] | length ) as $gen_encode
	| ( [$art[0].codec_sites[] | select(.kind == "decoder_decode")] | length ) as $gen_decode
	| ( [$art[0].other_encoding_json_calls[] | select(.function == "encoding/json.Valid")] | length ) as $gen_valid
	| ( [$art[0].other_encoding_json_calls[] | select(.function == "(*encoding/json.Decoder).UseNumber")] | length ) as $gen_usenumber
	| ( $art[0].raw_message_sites | length ) as $gen_rawmessage
	| {
		task_id: "ZSB-E10",
		source_base_commit: $source_commit,
		method: "independent import-aware AST scan (go/parser, no go/types) + independent shell hash recomputation (git show + sha256sum)",
		independent_input_hashes: {
			prod_go_files_sha256: $prod_hash,
			go_mod_sha256: $gomod_hash,
			go_sum_sha256: $gosum_hash,
			inputs_sha256: $inputs_hash,
			prod_go_file_count: $prod_count,
			generated_excluded: $gen_count
		},
		artifact_meta_matches: {
			source_base_commit: $commit_ok,
			prod_go_files_sha256: $prodhash_ok,
			go_mod_sha256: $gomodhash_ok,
			go_sum_sha256: $gosumhash_ok,
			inputs_sha256: $inputshash_ok,
			prod_go_file_count: $prodcount_ok
		},
		reconciliation: {
			encoding_json_Marshal:          {ast_scan: ($scan[0].package_selector_call_counts.Marshal // 0), generator: $gen_marshal},
			encoding_json_MarshalIndent:    {ast_scan: ($scan[0].package_selector_call_counts.MarshalIndent // 0), generator: $gen_marshalindent},
			encoding_json_Unmarshal:        {ast_scan: ($scan[0].package_selector_call_counts.Unmarshal // 0), generator: $gen_unmarshal},
			encoding_json_NewEncoder:       {ast_scan: ($scan[0].package_selector_call_counts.NewEncoder // 0), generator: $gen_new_encoder},
			encoding_json_NewDecoder:       {ast_scan: ($scan[0].package_selector_call_counts.NewDecoder // 0), generator: $gen_new_decoder},
			encoding_json_Valid:            {ast_scan: ($scan[0].package_selector_call_counts.Valid // 0), generator: $gen_valid},
			Decoder_UseNumber:              {ast_scan: ($scan[0].method_call_candidate_counts.UseNumber // 0), generator: $gen_usenumber},
			Encoder_Encode_method_calls:    {ast_scan: ($scan[0].method_call_candidate_counts.Encode // 0), generator: $gen_encode},
			Decoder_Decode_method_calls:    {ast_scan: ($scan[0].method_call_candidate_counts.Decode // 0), generator: $gen_decode},
			RawMessage_selector_references: {ast_scan: ($scan[0].package_selector_ref_counts.RawMessage // 0), generator: $gen_rawmessage}
		},
		ast_scan: {
			importer_files: $scan[0].meta.importer_files,
			package_selector_call_counts: $scan[0].package_selector_call_counts,
			package_selector_reference_counts: $scan[0].package_selector_ref_counts,
			method_call_candidate_counts: $scan[0].method_call_candidate_counts
		}
	}
	| .reconciliation |= with_entries(.value = (.value + {match: (.value.ast_scan == .value.generator)}))
	| .pass = (([.artifact_meta_matches[]] | all) and ([.reconciliation[].match] | all))
	' >"$OUT"

if ! jq -e '.pass == true' "$OUT" >/dev/null; then
	echo "zsb-e10-verify: RECONCILIATION FAILED" >&2
	jq '.artifact_meta_matches, .reconciliation' "$OUT" >&2
	exit 1
fi
echo "zsb-e10-verify: all checks passed" >&2
