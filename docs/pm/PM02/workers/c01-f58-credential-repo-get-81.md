# C01-F58 `CredentialRepo.Get` — Worker handoff

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#81](https://github.com/wcyws/xui/issues/81)（OPEN，等待 PR review）
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)（OPEN）
- Function：`C01-F58 CredentialRepo.Get(ctx, credentialID)`，既有 2 points；没有新增 Function、points 或 active call edge
- Baseline：`2b263a2d4bd0543339eeaf6f47bfb3aebe136ee5`
- Branch：`codex/pm02-c01-f58-credential-get`
- PR：[#82](https://github.com/wcyws/xui/pull/82)，READY、OPEN、未合并；正文含 `Closes #81` 与 `Refs #38`
- Product GREEN head：`0438e5b`; current PR head also includes the handoff-document commits below（最终 exact head 以 `git rev-parse HEAD` 为准）

## Scope and frozen seam

本 Worker 只实现 C01-F58，产品与测试改动严格位于：

- `internal/controller/store/credentials/get.go`
- `internal/controller/store/credentials/get_test.go`

没有修改 entity、schema/migration、codec、PM00 core/app、Node、SSH、Client、Draft、Xray、Bundle、HTTP、`go.mod` 或 `go.sum`。Worker 没有实现 C04-F04 ResolveAuth、C04-F02/F08、C04-F01、Node repository/endpoint、SSH transport 或 Controller entrypoint。

Public seam 保持冻结：

```go
func (r *Repository) Get(
    ctx context.Context,
    credentialID string,
) (credentials.SSHCredential, error)
```

`Get` 只使用 caller-owned `r.db`，不读取或检查 `r.tx`，因此 nil/typed-nil `TxRunner` 均允许且零调用。正常路径恰好执行一次参数化 `QueryRowContext`，固定读取 `id, name, kind, username, encrypted_secret, created_at, updated_at`；无 `SELECT *`、transaction、write、open/close、migration、codec/decrypt/mask/signer 或 cache。ID 不 trim/normalize；invalid、unavailable、not-found、context/query、timestamp parse 均返回稳定 structured `DomainError` 与底层 cause（适用时），诊断 context 仅含 `event`、`phase`、`credential_id`。成功返回独立 ciphertext bytes，RFC3339Nano timestamps parse 后统一 UTC；所有失败返回 zero entity。

## TDD commits

1. `a10df4d test(pm02): add C01-F58 credential get RED contract`
   - 在缺少 `Repository.Get` 的基线上只增加 focused RED 测试。
   - `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryGetReadsExistingCredential$' -count=1` 明确失败：`repo.Get undefined`。
2. `0438e5b feat(pm02): implement C01-F58 credential get`
   - 增加只读 Get 实现与 focused/integration/error/no-write/bytes-isolation tests。

## Fresh verification evidence

以下命令均在 Linux/root、固定工作树 `/root/.codex/worktrees/worker-c01-f58/xui`、product GREEN head `0438e5b` 执行；文档同步只修改本 handoff 与 PM02 README，最终 branch/PR exact head 以 `git rev-parse HEAD` 为准：

```text
go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryGet' -count=100  PASS
go test -race ./internal/controller/store/credentials -run '^TestCredentialRepositoryGet' -count=1  PASS
test -z "$(gofmt -l internal/controller/store/credentials)"  PASS (empty)
git diff --check 2b263a2..HEAD  PASS
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23 OK)
active catalog audit  PASS (541 rows / 541 unique IDs / 1598 points / 645 unique edges / 0 missing endpoints)
go vet ./...  PASS
go test -count=1 ./...  PASS (all packages)
```

Real success coverage is `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.NewTransactor -> C01-F57 Create -> close/reopen -> NewRepository(reopened, nil) -> C01-F58 Get`. The no-write test compares `sqlite_master`, migration rows, credential row count and exact credential row snapshots before/after Get. Timestamp fixtures are narrowed updates after a real Create and assert `*time.ParseError`, exact parse phase, preserved DB snapshot and zero entity.

## Active/open handoff

PR #82 is Ready and unmerged. PM review should inspect the fixed head and the two allowed product diff paths. If findings arrive, fixes must continue on this same branch/PR, with each thread answered and resolved; do not create another Worker or merge from this handoff. Until merge, C01-F58 is an active/open implementation, not a merged product capability.

After merge, the next Stage Reviewer must re-evaluate C04-F04 ResolveAuth, C04-F08/C04-F05 masked read, C04-F01 ID/view, Node repository/schema/endpoint/FK policy, or another higher-value provider. No automatic Function continuation is claimed here.
