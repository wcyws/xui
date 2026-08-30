# PM08 Worker handoff: N08-F02 `ValidateBundleTarget(manifest)`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- Role: unique formal PM08 Worker; Function ID: N08-F02; points: 2.
- PM tracking issue: [#41](https://github.com/wcyws/xui/issues/41).
- Worker issue: [#63](https://github.com/wcyws/xui/issues/63).
- Baseline: `fbccf84153c54fea2c806df34148049f90a37b23` (`origin/main`).
- Branch: `pm08/n08-f02-validate-bundle-target-63`.
- Frozen review: `docs/core/REVIEW_2026-08-08_WAVE2_STAGE_N08_F02.md`.

## Exact contract and boundary

Implement only the Node-local bundle target validation seam in
`internal/node/deploy`:

```go
type MetaReader interface {
	GetMeta(key string) (string, error)
}

func NewBundleTargetValidator(meta MetaReader) *BundleTargetValidator
func (v *BundleTargetValidator) ValidateBundleTarget(manifest bundle.Manifest) error
```

The implementation consumes `internal/contracts/bundle.Manifest` without
copying or changing that contract. It validates schema v1, a nonblank target
Node ID, Slot A/B, then performs exactly one read of the deploy-owned
`node.id` metadata key and exact-matches the local identity. It is read-only,
does not inspect component payloads, and does not own DB lifecycle, seeding,
slot state, Xray, policy, Controller, or IPC behavior.

Stable structured errors use the `NODE_BUNDLE_TARGET_VALIDATE` diagnostic
identity. Field failures are distinguishable; metadata reader failures retain
their `errors.Is`/`errors.As` causes and are never reported as target
mismatch. Nil receiver and nil reader fail safely.

## TDD and verification record

- RED recorded before production code:

  ```text
  $ go test -count=1 ./internal/node/deploy/...
  FAIL github.com/wcyws/xui/internal/node/deploy [build failed]
  undefined: NewBundleTargetValidator
  undefined: CodeBundleTargetSchemaUnsupported
  undefined: CodeBundleTargetNodeIDBlank
  undefined: CodeBundleTargetSlotInvalid
  undefined: CodeBundleTargetMismatch
  undefined: BundleTargetValidationError
  ```

- The RED table covers v1/A and v1/B, schema/node/slot validation order,
  exact metadata key and call count, nil receiver/reader, mismatch, cause
  preservation, payload non-disclosure, manifest immutability, and the
  temporary Node DB path through OpenStateDB/MigrateStateDB/MetaRepository.
- GREEN recorded after adding `internal/node/deploy/bundle_target.go`:

  ```text
  $ go test -count=1 ./internal/node/deploy/...
  ok   github.com/wcyws/xui/internal/node/deploy  0.023s

  $ go test -count=100 ./internal/node/deploy/...
  ok   github.com/wcyws/xui/internal/node/deploy  1.254s

  $ go test -race ./internal/node/deploy/...
  ok   github.com/wcyws/xui/internal/node/deploy  1.116s

  $ go vet ./internal/node/deploy/...
  pass

  $ git diff --check
  pass
  ```
- Final required evidence: `gofmt`, `git diff --check`, focused tests,
  focused `-count=100`, focused race, `go vet ./...`, full
  `go test -count=1 ./...`, and allowed/forbidden path audit.

## PM fixed-head correction

- P1 typed-nil reader regression was first run against the prior implementation
  and produced the intended nil-pointer panic in the focused test:

  ```text
  $ go test -run '^TestBundleTargetValidator_ValidateBundleTargetTypedNilReaderFailsSafely$' -count=1 ./internal/node/deploy/...
  panic: runtime error: invalid memory address or nil pointer dereference
  ... (*typedNilPanickingMetaReader).GetMeta ... bundle_target.go:146
  ```

- The minimal fix uses nilable-kind reflection only at the existing reader
  availability seam. Field validation still runs first; typed-nil readers now
  return `CodeBundleTargetMetaReaderUnavailable` without invoking `GetMeta`.
- P2 closed-DB integration now proves the validator retains the inner
  `core.MetaRepository.GetMeta` `DomainError`, its underlying SQL cause, and
  `errors.Is` reaches that cause without comparing error strings. The fake
  reader cause also retains `errors.As` and `errors.Is(sql.ErrConnDone)`.
- Correction GREEN focused set:
  `go test -run '^(TestBundleTargetValidator_ValidateBundleTargetTypedNilReaderFailsSafely|TestBundleTargetValidator_ReaderErrorsRetainCauseAndNeverBecomeMismatch|TestBundleTargetValidator_MetaRepositoryIntegrationIsReadOnly)$' -count=1 ./internal/node/deploy/...` — pass.

## Changes and handoff

- Production/tests: `internal/node/deploy/**` only.
- Durable handoff: this file is Worker-owned evidence; PM acceptance is recorded
  in `docs/pm/PM08/README.md`.
- PR: [#64](https://github.com/wcyws/xui/pull/64), titled
  `[PM08][N08-F02] Validate bundle target against local node identity`; it
  links #63 and #41. The Worker stopped with it Draft; PM fixed-head re-review
  passed at `3ea376e07fbc2c5c40eb86f2f23608b2adc89520` and the PM advanced the same
  PR to Ready without merging it.
- PM review closure: initial Standards review had no production hard finding;
  Spec findings for typed-nil safety and closed-DB cause evidence were returned
  to this same Worker/branch/PR. Revised-head review passed with Standards 0
  hard findings and Spec 0 findings. The remaining duplicated test assertion
  note was a non-blocking smell judgement and was intentionally not expanded
  into low-value refactoring.
- Known follow-up: production lifecycle does not yet write `node.id`; missing
  identity must fail honestly and is outside N08-F02.
