# C04-F09 `ListCredentials(ctx)` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#97](https://github.com/wcyws/xui/issues/97)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- Function：`C04-F09 ListCredentials(ctx)`，既有 3 points；没有新增 Function、points 或 active call edge
- Baseline：`5c1904f8b3ca1de494fbca23cf5fa13d2702a137`
- Branch：`codex/pm02-c04-f09-list-credentials`
- Worktree：`/home/wcyws/.codex/worktrees/worker-pm02-c04-f09-replacement/xui`

## Scope and frozen seam

本 Worker 的原始 C04-F09 产品实现和测试严格位于：

- `internal/controller/credentials/list.go`
- `internal/controller/credentials/list_test.go`

fixed-head P3 remediation 仅在同一 credentials package 增加/修改以下文件，
用于复用 package-local typed-nil helper；不改变 C04-F04/C04-F08/C04-F09
行为，也没有其他产品路径：

- `internal/controller/credentials/nil_like.go`（新增 private helper）
- `internal/controller/credentials/reader.go`（CredentialReader call site）
- `internal/controller/credentials/resolve_auth.go`（AuthResolver call site）

新增的窄依赖和 service seam 为：

```go
type CredentialLister interface {
    List(context.Context) ([]SSHCredential, error)
}

type CredentialListReader struct { /* caller-owned lister */ }

func NewCredentialListReader(lister CredentialLister) *CredentialListReader
func (r *CredentialListReader) ListCredentials(context.Context) ([]CredentialView, error)
```

`ListCredentials` 把调用方传入的 context 原样交给现有 C01-F60 `Repository.List` 兼容依赖；保持 dependency 提供的 deterministic order；对每个 entity 精确调用既有 C04-F05 `MaskCredential`；成功空结果是 non-nil empty view slice。依赖 error 原样返回且返回 nil、无 partial views。nil receiver、nil dependency、typed-nil dependency安全失败。每次调用分配新的 view slice；不返回或嵌入 `SSHCredential`，不泄漏 ID、username、ciphertext/secret 或 createdAt。

`ListCredentials` 只导入 `context` 和 PM00 errors；包内私有 `isNilLike` helper
集中拥有 typed-nil 的 `reflect` 检查。service 不拥有 DB、transaction,
migration、schema、codec/decrypt、write、cache、log、HTTP、SSH 或 lifecycle。

## TDD commits

1. `c411738 test(credentials): define CredentialListReader contract`
   - package-external RED tests先覆盖真实 persistence/serializer、order/empty/replay、entity/view isolation、exact context/error、cancel、closed DB、nil/typed-nil 和 no-partial 语义。
   - focused build按预期失败：`CredentialListReader`、`NewCredentialListReader`、`CredentialLister` 未定义。
2. `2041577 feat(credentials): add CredentialListReader`
   - 新增唯一 entity lister seam，复用唯一既有 `MaskCredential` projection，保持 error identity、order、read-only 和 fresh outputs。

## Fixed-head P3 remediation

The fixed-head PM review at `aa40a8c03201facb5ce31389b32abe3878a2f42c` found one
actionable Standards P3 in live thread
[`discussion_r3743123216`](https://github.com/wcyws/xui/pull/98#discussion_r3743123216):
`list.go` duplicated the typed-nil reflect check already used by the credential
getter paths. Remediation commit `b6ee786` (`refactor(credentials): share
nil-like dependency check`) adds the private package-local `isNilLike(any)`
helper and reuses it from `CredentialReader.GetCredential`,
`AuthResolver.ResolveAuth`, and `CredentialListReader.ListCredentials`.
The helper preserves the prior nil and typed-nil behavior; no error, context,
diagnostic, ordering, projection, or lifecycle behavior changes.

## Observable behavior evidence

- `TestCredentialListReaderRealPersistenceAndCommonSerializer` 真实走通：
  `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.Transactor/Create` 多条 -> close/reopen -> `Repository.List` -> service -> 现有 `common.WriteAPIResult`。
- 同一真实链路验证 ID deterministic order、两个 credential kind、non-secret 三字段 JSON、serializer envelope、replay isolation 与 database snapshot 不变。
- package-external tests验证空库 non-nil success、exact caller context（包括 canceled/deadline）、closed repository error identity/cause、dependency error identity、nil/typed-nil receiver/dependency、failure nil/no partial，以及 source entity 与 returned/replayed views independence。
- 未实现 C02-F71、HTTP/router/process、credential CRUD/REST、Node/SSH、其他 PM Function。

## Fresh verification evidence

Linux/root、固定 worktree `/root/.codex/worktrees/worker-pm02-c04-f09/xui`：

```text
go test ./internal/controller/credentials -run '^TestCredentialListReader' -count=100  PASS
go test -race ./internal/controller/credentials -run '^TestCredentialListReader' -count=100  PASS
go test ./internal/controller/credentials -count=1  PASS
test -z "$(gofmt -l internal/controller/credentials)"  PASS
git diff --check 5c1904f8b3ca1de494fbca23cf5fa13d2702a137...HEAD  PASS
allowed product paths/import/no-write/no-secret/no-codec/no-migration/unique-projection audits  PASS
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23 OK)
active catalog audit  PASS (ownership 541 rows / 541 unique Functions / 1598 points / 0 missing PM; calls 645 rows / 645 unique edges / 0 missing endpoints)
go vet ./...  PASS
go test -count=1 ./...  PASS
```

No source planning, active catalogs, `go.mod`/`go.sum`, migrations/schema, store List, codec or other PM paths changed.

Fresh remediation checks at code commit
`b6ee786e5d04996c7549d0bdacbd5b6470debe65` in the replacement worktree:

```text
go test ./internal/controller/credentials -run '^(TestAuthResolver|TestCredentialReader|TestCredentialListReader)' -count=1  PASS
go test ./internal/controller/credentials -run '^(TestAuthResolver|TestCredentialReader|TestCredentialListReader)' -count=100  PASS
go test -race ./internal/controller/credentials -run '^(TestAuthResolver|TestCredentialReader|TestCredentialListReader)' -count=100  PASS
go test ./internal/controller/credentials -count=1  PASS
go vet ./internal/controller/credentials  PASS
test -z "$(gofmt -l internal/controller/credentials)"  PASS
git diff --check  PASS
credentials scope/old-helper audit  PASS
```

Terminal PM-wide gates (`go vet ./...`, full repository test, catalog and
source-planning audits) were not rerun by this replacement Worker; they remain
the PM's post-remediation acceptance responsibility.

## GitHub handoff

Ready PR [#98](https://github.com/wcyws/xui/pull/98) remains OPEN/CLEAN/MERGEABLE/unmerged, with `Closes #97` and `Tracking #38`. The remediation code commit is `b6ee786e5d04996c7549d0bdacbd5b6470debe65`; the final docs-sync head is authoritative from `git rev-parse HEAD` and GitHub PR metadata. The live review thread is `PRRT_kwDOTxM8us6XlLRs` / [`discussion_r3743123216`](https://github.com/wcyws/xui/pull/98#discussion_r3743123216); Worker reply [`discussion_r3743141876`](https://github.com/wcyws/xui/pull/98#discussion_r3743141876) is posted, and GraphQL now reports `isResolved=true`, `isOutdated=true`. The Worker remains stopped after this handoff; no merge claim is made here.
