# Worker — C04-F06-F07 SECRET CODEC

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- GitHub PM tracking issue：#38
- GitHub Worker issue：#39 — `[PM02][C04-F06/C04-F07] implement SecretCodec Encode/Decode`
- GitHub PR：#40 — `[PM02][C04-F06/C04-F07] implement SecretCodec Encode/Decode`
- Role：formal PM02 Worker only
- Baseline：`main` @ `e71fdfbf991fc0c1b10d539a1d879bd3ba9d9141`
- Branch：`pm02/c04-f06-f07-secret-codec`

## Function IDs and seam

This worker implements only:

- C04-F06 — `SecretCodec.Encode(plain)`
- C04-F07 — `SecretCodec.Decode(stored)`

The public seam is the `credentials.SecretCodec` value. Its exact Go API is:

```go
func NewSecretCodec(key []byte) result.Result[SecretCodec]
func (SecretCodec) Encode(plain []byte) result.Result[[]byte]
func (SecretCodec) Decode(stored []byte) result.Result[[]byte]
```

The codec uses only the standard library and PM00's existing
`internal/contracts/errors` and `internal/contracts/result` contracts. It uses
AES-256-GCM with a fresh random nonce for every successful Encode. Stored bytes
are an opaque versioned binary value: one format-version byte, the GCM nonce,
then the authenticated ciphertext and tag. No repository or key-management
system is part of this worker.

## Input and error contract

- `NewSecretCodec` accepts exactly 32 key bytes. Invalid key length returns a
  failure `result.Result` with a stable credentials domain error; the key value
  is never included in the message, operation, context, or wrapped cause.
- `Encode(nil)` and `Encode([]byte{})` both return a failure. Empty secrets are
  not valid credential material for this boundary. The error is stable and
  contains no input bytes.
- `Decode(nil)` and `Decode([]byte{})` both return a failure. A missing stored
  secret is malformed input, not an empty plaintext.
- Wrong-key, truncated, unsupported-version, and tampered stored values return
  the same stable decode domain error. Its operation identifies the failing
  seam and it never includes plaintext, ciphertext, or key in its text/context.
- Successful Decode returns a fresh byte slice containing the original
  plaintext. Encode does not mutate its input. The random nonce makes equal
  plaintext values produce distinct stored values in normal operation.

## CredentialRef/AuthMaterial handoff

This worker freezes the smallest in-memory boundary needed by PM03 without
implementing C04-F04 `ResolveAuth`:

```go
type CredentialRef struct {
    ID string
}

type AuthMaterial struct {
    Username   string
    Password   []byte
    PrivateKey []byte
}
```

`CredentialRef` is an opaque repository reference. It contains no repository
handle, stored ciphertext, or secret. The future C04-F04 resolver accepts the
reference, reads the credential repository, calls `SecretCodec.Decode`, and
returns only in-memory `AuthMaterial`. Exactly one of `Password` and
`PrivateKey` is expected to be populated by that future resolver; validating and
constructing SSH signers remain outside this worker.

PM03 C05-F02 `GetConnection(nodeID)` consumes the C04-F04 resolver result and
passes the resulting in-memory `AuthMaterial` to C05-F01 `Dial(ctx, endpoint,
auth)`. PM03 must not read the Credential Repository or stored ciphertext
directly. PM03 must not log or persist the byte fields.

## Worker commit allowed paths

Only the original Worker implementation commit and the reused Worker
remediation commit may change these paths:

- `internal/controller/credentials/**`
- `docs/pm/PM02/workers/**`

## Excluded scope

Worker commits do not modify PM README files, PM00 shared contracts, Go module
files, stores, migrations, HTTP/router adapters, SSH transport, or any other
PM documentation. It does not implement C04-F01/F02/F04, Repository CRUD,
`CreateCredential`, `UpdateCredential`, `TestCredential`, `ResolveAuth`, SSH
Dial, key management, or broad security hardening.

Reference projects are not used; the catalog and existing PM00 contracts are
sufficient for this slice.

## Verification evidence

Test-first red/green evidence and final command output:

- Red slice 1: before implementation, `go test -count=1
  ./internal/controller/credentials/...` failed because the package had no
  non-test Go files.
- Green slice 1: after the minimal `SecretCodec` implementation, the same
  targeted command passed.
- Red slice 2: before adding the handoff types, the targeted command failed
  with undefined `credentials.CredentialRef` and
  `credentials.AuthMaterial`.
- Green slice 2: after adding the two public types, the targeted command
  passed.
- Subsequent behavior slices passed through the same public seam: round-trip,
  random nonce/ciphertext distinction, wrong key, tampering, stable domain
  errors, error text/message/op/context non-disclosure, nil/empty inputs,
  invalid keys, and zero-value Encode behavior.

## PR #40 remediation regression evidence

The remediation adds only public-seam tests; production API and AES-GCM
implementation are unchanged. Each slice was written before its targeted test
run and passed against the already-correct production implementation confirmed
by Reviewer overlay. Because this is a regression-test remediation rather than
a production fix, no new red result was expected or observed; the prior
implementation remained green throughout.

The added slices cover:

- truncated stored input → `CodeSecretDecode`, `SecretCodec.Decode`, and safe
  error text/context;
- unknown version → the same stable safe decode error as truncation;
- replacement of `crypto/rand.Reader` with a failing reader →
  `CodeSecretEncode`, `SecretCodec.Encode`, safe error text/context, and
  `t.Cleanup` restoration without `t.Parallel`;
- zero-value `SecretCodec.Decode` → `CodeSecretCodecInvalidKey` and
  `SecretCodec.Decode`;
- Encode plaintext input remains unchanged;
- Decode stored input remains unchanged;
- decoded bytes are independent from stored/ciphertext backing storage in both
  mutation directions.

Final checks on Go 1.25.0:

- `gofmt`
- `gofmt -l internal/controller/credentials/` → empty, exit 0
- `git diff --check` → clean, exit 0
- `go vet ./internal/controller/credentials/...` → no output, exit 0
- `go test -count=1 ./internal/controller/credentials/...` → `ok
  github.com/wcyws/xui/internal/controller/credentials`, exit 0
- `go test -count=1 ./...` → all packages passed (`cmd/xnode`, PM00
  contracts, credentials, HTTP common, node install, and xraymodel/ir), exit 0

## Worker-scope handoff

This remediation Worker commit is restricted to
`internal/controller/credentials/**` and
`docs/pm/PM02/workers/**`. Earlier PM-owned acceptance commits in PR #40 also
changed `docs/pm/PM02/README.md`; that path is outside this Worker commit and
is not claimed here. This document makes no assertion that the entire PR diff
is inside Worker allowed paths. PM README/status reconciliation remains PM
work.

## PM-owned PR integration scope

After each Worker handoff, PM02 may update `docs/pm/PM02/README.md`, this Worker
tracking document, and tests under `internal/controller/credentials/**` to
record independent acceptance, current PR state, or a narrowly scoped review
correction. Those PM-owned commits are part of the approved PR #40 scope but
are not part of, and are not judged against, the Worker commit allowlist above.
