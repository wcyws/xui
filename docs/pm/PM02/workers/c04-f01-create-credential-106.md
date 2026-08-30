# C04-F01 `CreateCredential` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- Function：`C04-F01 CreateCredential(input)`；Worker issue [#106](https://github.com/wcyws/xui/issues/106)；PM tracking [#38](https://github.com/wcyws/xui/issues/38)
- Baseline：`origin/main` / `a3203d840ab1dffbe877b192b9e9ac6cd4b16b97`
- Branch：`codex/c04-f01-create-credential-106`
- Product commit：`fa8625ea0d6cbe20a9afefc9c6914e6594f016d1`
- PR creation head：`a5ac7dab62bb2c911d8ed15d6860b1c25deeec82`
- Handoff docs commit：`14f24a4ece4f7a73fef29550bc6a1f83d3ff0c16`
- Ready PR：[#107](https://github.com/wcyws/xui/pull/107)（OPEN、mergeable、非 draft、未合并）

## Delivered contract

`CreateCredentialInput` has exactly `Name`, `Type`, `Username`, and `Secret`. Valid input performs `ID generation -> SecretCodec.Encode -> Repository.Create -> MaskCredential` once, returns the existing `CredentialView`, and never returns persistence identity, username, secret material, ciphertext, or timestamps beyond the existing `UpdatedAt` view field. Invalid input and nil/typed-nil dependencies stop before durable work; failures return zero view and preserve dependency causes without exposing sensitive diagnostics. There is no collision retry or adjacent Function work.

## Scope and verification

Changed only `internal/controller/credentials/create.go`, its focused `create_test.go`, this note, and the PM02 README status. The focused command passed:

```text
go test ./internal/controller/credentials -run '^TestCredentialCreator' -count=1
ok   github.com/wcyws/xui/internal/controller/credentials
```

`gofmt` was run on the two touched Go files and `git diff --check` passed. No full repository, race, vet, broad lint, security/audit, source/catalog count gate, or unrelated package command was run. PR #107 is ready for PM fixed-head review; this Worker will not merge.

## Terminal PM acceptance

- Fixed product/docs head accepted：`6e52b2bc1fe676dcf7aa970545c03c33f5b28632`
- PM review：Standards `0 actionable` / Spec `0`
- Fresh minimal gate：focused C04-F01 test PASS; gofmt clean; `git diff --check` PASS; exact four authorized files; local = remote = PR head; clean worktree
- PR [#107](https://github.com/wcyws/xui/pull/107)：Ready / OPEN / CLEAN / MERGEABLE / unmerged；issue [#106](https://github.com/wcyws/xui/issues/106) remains OPEN until merge
- Worker state：stopped/idle after handoff；no next Function is started

This terminal docs sync intentionally does not record its future commit SHA; live Git and PR metadata remain authoritative for the current branch head.
