# C01-F58 `CredentialRepo.Get` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#81](https://github.com/wcyws/xui/issues/81)（OPEN，等待 PR review）
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)（OPEN）
- Function：`C01-F58 CredentialRepo.Get(ctx, credentialID)`，既有 2 points；没有新增 Function、points 或 active call edge
- Baseline：`2b263a2d4bd0543339eeaf6f47bfb3aebe136ee5`
- Branch：`codex/pm02-c01-f58-credential-get`
- PR：[#82](https://github.com/wcyws/xui/pull/82)，READY、OPEN、未合并；PM final Standards/Spec review complete；正文含 `Closes #81` 与 `Refs #38`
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

## TDD commits and review history

1. `a10df4d test(pm02): add C01-F58 credential get RED contract`
   - 在缺少 `Repository.Get` 的基线上只增加 focused RED 测试。
   - `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryGetReadsExistingCredential$' -count=1` 明确失败：`repo.Get undefined`。
2. `0438e5b feat(pm02): implement C01-F58 credential get`
   - 增加只读 Get 实现与 focused/integration/error/no-write/bytes-isolation tests。
3. `3966ca9 test(pm02): close C01-F58 review evidence gaps`
   - 明确记录本 handoff 是 post-RED/GREEN durable handoff；pre-start durable input 是 frozen Stage Review 与 native issue #81，未改写历史。
   - no-write snapshot 扩展为完整 `sqlite_master` metadata，而非仅按两个名称过滤。
   - ciphertext isolation 增加 mutate-first-return -> close/reopen -> Get 证明。
   - closed DB 断言稳定 concrete cause；增加 real Create 后的 controlled view-based Scan failure，断言 query phase、cause、zero entity 与 no-write。
4. `5ff5f68 test(pm02): cover nil credential repository receiver`
   - 增加 `var nilRepo *storecredentials.Repository; nilRepo.Get(...)` focused case，断言 `CodeUnavailable`、`dependencies`、完整 event/op/credential_id、nil cause、zero entity 且无 panic/query。

### Process chronology deviation

The pre-start durable input was the frozen Stage Review and native issue #81. This local Worker note was intentionally created after the RED/GREEN implementation as a post-implementation handoff, which deviates from the usual pre-task note sequence; that deviation is recorded here without rewriting history.

## Fresh verification evidence

以下命令均在 Linux/root、固定工作树 `/root/.codex/worktrees/worker-c01-f58/xui`、review remediation head `3966ca9` 执行；文档同步只修改本 handoff 与 PM02 README，最终 branch/PR exact head 以 `git rev-parse HEAD` 为准：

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

Real success coverage is `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> core.NewTransactor -> C01-F57 Create -> close/reopen -> NewRepository(reopened, nil) -> C01-F58 Get`. The no-write test compares complete `sqlite_master` metadata, migration rows, credential row count and exact credential row snapshots before/after Get. Timestamp fixtures are narrowed updates after a real Create and assert `*time.ParseError`, exact parse phase, preserved DB snapshot and zero entity. Ciphertext isolation mutates the first returned bytes, then closes/reopens the database and verifies a fresh Get remains unchanged. A controlled real Create followed by a view-based NULL scan fixture proves query-phase scan cause, zero entity and no-write without raw INSERT success seeding.

## Active/open handoff

PR #82 is Ready and unmerged. The initial fixed head `ed1bc0a` had one Standards chronology finding and three Spec evidence findings; remediation commits `3966ca9` and `5b6b040` fixed them, and all four native threads were replied to and resolved. Supervisor fixed head `127fed7` then found one nil-receiver Spec evidence gap; `5ff5f68` adds the exact nil receiver dependency/error/zero-entity/no-panic case, and native thread `discussion_r3741717028` has been replied to and resolved. Final re-review is Spec 0 and current actionable Standards 0; PR awaits Supervisor handoff only. The only retained Standards item is the truthful historical chronology exception documented above; operation-specific diagnostics and test-only exact snapshot strings were reviewed as non-actionable smell heuristics. Until merge, C01-F58 is an active/open implementation, not a merged product capability.

After merge, the next Stage Reviewer must re-evaluate C04-F04 ResolveAuth, C04-F08/C04-F05 masked read, C04-F01 ID/view, Node repository/schema/endpoint/FK policy, or another higher-value provider. No automatic Function continuation is claimed here.
