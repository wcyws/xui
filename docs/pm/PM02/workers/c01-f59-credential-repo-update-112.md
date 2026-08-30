# C01-F59 — CredentialRepo.Update(ctx, credential)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Handoff

- PM/Role：PM02 Worker；唯一 Function：`C01-F59`
- Worker issue：[#112](https://github.com/wcyws/xui/issues/112)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- Baseline：`origin/main@839c7f888156757d28aec381a6f35a8e589816b7`
- Branch：`codex/pm02-c01-f59-credential-update-112`
- Product commit：`8036906` (`feat(credentials): add repository update`)
- PR：[#113](https://github.com/wcyws/xui/pull/113)，OPEN / non-draft / Ready for PM review；未合并
- 状态：PM fixed-head acceptance 已完成；当前为 Ready for Supervisor gate。若需后续修复，继续使用本分支/本 PR；本 Worker 不 merge、不启动下一 Function。

## PM fixed-head acceptance

- Initial fixed-head review：`adde64008c0db6b3a746ce17637aaa7d897bb6af`；Standards 0 actionable findings，Spec 0 findings。
- Final fixed-head review：仍为 `adde64008c0db6b3a746ce17637aaa7d897bb6af`；Standards 0 actionable / Spec 0。
- 唯一 judgment-only P3 是 callback bookkeeping 与 Create 的可能 duplicated code/data clump；因本任务冻结为单一 Function，抽取共享 helper 会扩张切片，明确 waived / nonactionable。
- PM fresh minimal exact-head gate（只执行一次）：focused `TestCredentialRepositoryUpdate` PASS；gofmt empty；`git diff --check` PASS；exactly four authorized paths；local=remote=PR head；clean worktree。PR checks not required。
- 以上 acceptance 后，PR #113 已 Ready for Supervisor gate；仍 OPEN/non-draft/CLEAN/MERGEABLE/unmerged。

## Frozen contract implemented

`Repository.Update(ctx, SSHCredential)` 复用 caller-owned Controller DB、现有 `Repository`/`TxRunner`、entity/schema/validation 和 structured error conventions。

- 在任何 transaction work 前校验 context、context error、entity 字段和依赖；ID 是唯一 lookup key 且不改变。
- 只持久化 `name`、`kind`、`username`、opaque `encrypted_secret` 与本次 repository-owned `updated_at`；caller `CreatedAt`/`UpdatedAt` 被忽略。
- transaction 前单次生成 UTC `UpdatedAt`；SQL 与返回 entity 使用同一值。事务内读取并保留数据库原 `created_at`，返回完整 entity。
- 成功返回 ID/CreatedAt 不变、四个字段更新、UTC 新 UpdatedAt、独立 ciphertext bytes；输入与返回均不共享 ciphertext backing array。
- 缺失 ID 在现有事务 callback 内映射为 `CodeNotFound`，event 为 `CREDENTIAL_REPO_UPDATE`，不创建新行。
- 合法路径对注入的 `TxRunner` 只调用一次；begin/callback/commit 失败保留 cause，并依赖既有 runner 的 rollback 语义保持原 row 完整。
- diagnostics 与成功日志只使用安全 metadata：event、phase、credential_id、kind；不记录 name、username、plaintext、ciphertext、private key、password 或 caller timestamps。
- Repository 不 open/migrate/health-check/close caller-owned DB。

## Implementation and evidence

Product changes are limited to:

- `internal/controller/store/credentials/update.go`
- `internal/controller/store/credentials/update_test.go`

Focused tests cover the required direct proof:

1. real composed migrations → Create → Update → close/reopen → Get;
2. updated fields, immutable ID, preserved CreatedAt, newer UTC UpdatedAt, ignored caller timestamps, and returned/persisted byte isolation;
3. missing ID / stable not-found / no row creation;
4. begin, callback, and commit causes, exactly-one TxRunner call, rollback, and complete original-row preservation;
5. secret-free structured error and success log metadata, plus continued caller-owned DB usability.

Fresh command and result:

```text
go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryUpdate' -count=1
PASS
```

Also completed: touched Go `gofmt`, `git diff --check`, staged diff check, and exact allowed-path review. No full repository test, race, vet, security/source-catalog, repetition, coverage, or unrelated gate was run, per the frozen task contract.

## Boundaries and downstream handoff

This delivery does not implement C04-F02, C02-F74, service/HTTP/router/process, migration/schema/entity/codec, other CRUD, PM00 core, Node/SSH/Client/Draft/Xray/Bundle, catalogs/source/core/user/routes, `go.mod`, or `go.sum`. No cross-PM conflict was found and no Reviewer was created.

The future C04-F02 service may consume the existing repository `Update` method. It remains responsible for its own patch/codec/pool-invalidation contract; this repository slice does not decode secrets, notify SSH pools, expose HTTP, or register routes/processes.
