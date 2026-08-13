# ZSB-R05 xnode help/version snapshots

Deterministic, read-only output captures of the already-accepted `xnode` CLI
(`cmd/xnode`, package `main`) built from the frozen, read-only source base.

## Build provenance

| field | value |
|---|---|
| source commit (read-only base) | `f6f51dc66ed19dd08b32d64231741a7752e895d3` |
| build entry point | `./cmd/xnode` (`package main`) |
| go version | `go1.25.0 linux/amd64` |
| build command | `GOCACHE=/root/r05-gocache GOPATH=/root/r05-gopath CGO_ENABLED=0 go build -trimpath -o /root/r05-build/xnode ./cmd/xnode` |
| binary sha-256 | `a0f5e6a39e5b13fb52fb01a7c9ccec07b093b76805bfeea6fbbc026a2eee045e` |

The binary, the Go module/build caches and all temp files live OUTSIDE the
repository (under `/root/r05-build`, `/root/r05-gocache`, `/root/r05-gopath`).
Only the captures and this index are committed, under
`zcode_docs/artifacts/ZSB-R05/xnode/**`.

## Allowlisted invocations

Only the purely read-only forms were executed. `init`, `upgrade`, `detect` and
every other stateful path were NEVER run.

| argv | exit | stdout sha-256 |
|---|---|---|
| `xnode help`     | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` |
| `xnode -h`       | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` |
| `xnode --help`   | 0 | `0b6c162c83b4206033066351727308a65a3339d7a9c7a172ae243b5df40b2c7c` |
| `xnode version`  | 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |
| `xnode -v`       | 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |
| `xnode --version`| 0 | `33e7d3fe20c5fb9e336db5ab7374267d8b598149f0e0a30f5004f7440504914b` |

Every invocation's stderr is empty (sha-256 of the empty string:
`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`).
`-h`/`--help` produce the same usage text as `help`; `-v`/`--version` produce
the same text as `version`.

## Determinism proof

Two consecutive runs of each invocation were captured; all six pairs are
byte-identical (stdout, stderr and exit code). See `determinism.md`.

## Layout

```
xnode/
  README.md            # this index
  run_snapshots.sh     # reproducible capture runner (read-only invocations only)
  build.json           # (provenance inlined in manifest.json + this file)
  manifest.json        # machine-readable summary of all invocations
  determinism.md       # run1 vs run2 byte-identity proof
  invocations/
    <label>/
      run1.meta.txt    # argv, exit_code, stdout/stderr sha-256 + byte counts
      run1.stdout
      run1.stderr
      run2.meta.txt
      run2.stdout
      run2.stderr
```
