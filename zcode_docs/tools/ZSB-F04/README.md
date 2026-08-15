# ZSB-F04 — offline code-symbol explorer (tool)

Self-contained static explorer over the three accepted batch-C artifacts.
Open `zcode_docs/artifacts/ZSB-F04/index.html` directly via `file://`:
no server, no network, no analytics, no external fonts, no CDN — every
asset is inline or relative inside the artifact directory.

## Query classes (factual lookups only, no inference)

| tab | fact class | input | lookup |
| --- | --- | --- | --- |
| Go declarations & references | Go declaration/reference | ZSB-C01 `references.json` | package + receiver + name + kind → declaration site + all reference sites (`call`/`read`/`type`/`selector`/`conversion`) |
| TS exports & consumers | TypeScript export/consumer | ZSB-C03 `consumers.json` | module + name + kind → export + all consumer sites (`value`/`type`/`reexport`) |
| Interface satisfaction | interface satisfaction | ZSB-C02 `interface_satisfaction.json` | interface package + name → every (interface, type, form) satisfaction record with required/provided method signatures |

Every rendered record is a verbatim pass-through of one record from the
frozen inputs; unknown facts stay as-is; nothing is guessed or joined across
artifacts.

## Files

- `build_data.py` — provenance-gated deterministic generator. Gate: repo is
  a git work tree; declared source commit exists; every input path below
  exists **in that commit** with sha256 equal to the frozen expectation;
  the working-tree copies hash identically; JSON inputs parse with the
  expected `meta.task_id`; C01 `sum(reference_count)` ==
  `sum(len(reference_sites))` == `references.tsv` data-row count. Any
  failure exits 1 with **no output**. Emits `data.js` + `summary.json`
  (explicit sort keys, compact JSON, ascii-only, no timestamps / host
  paths / env ordering).
- `run.sh` — orchestrator: mailbox-base ancestor check, two gated builds,
  byte-identity proof of both generated files, install into the artifact
  dir, zero-match grep for `http://`, `https://`, `fetch(`,
  `XMLHttpRequest`, `WebSocket`, `importmap`, `integrity=` over all
  generated assets, headless node exercise (`verify.mjs`), parse checks,
  sha256 printout.
- `verify.mjs` — headless exercise. No browser build service is used: the
  page's logic is plain JS, so the script evaluates the shipped `data.js`
  in global scope (the same IIFE assignment the browser performs) and
  `require`s the shipped `explorer.js`, whose pure query/render functions
  are exported via CommonJS. It runs one real query per fact class and
  compares rendered counts against the raw input artifacts:
  `errors.New` (C01, references), `src/api/types.ts::Task` (C03,
  consumers), `TxRunner` in `internal/controller/store/credentials` (C02,
  satisfaction pairs), plus full-dataset pass-through totals.
- `gate-mismatch-test.sh` — mismatch-rejection proof: wrong source commit
  (one predating the artifacts) and a tampered working-tree input (in a
  throwaway detached worktree) each fail the gate with exit 1 and no
  output.

## Provenance

- Source base (must contain the frozen inputs):
  `147231777d3e84e2519df8f27f4166bd506cc8be`
- Mailbox base (worktree HEAD): `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- Input hashes are recorded in `data.js`/`summary.json` → `meta.inputs`
  and re-verified on every build.

## Run

```sh
./run.sh                    # full proof; writes artifacts/ZSB-F04/{data.js,summary.json}
./gate-mismatch-test.sh     # gate rejection proof
```
