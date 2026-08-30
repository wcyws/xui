# C04-F03 DeleteCredential

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：PM02-owned `C04-F03 DeleteCredential(id)`；GitHub Worker issue [#155](https://github.com/wcyws/xui/issues/155)，PM tracking [#38](https://github.com/wcyws/xui/issues/38)。

目标：在 `internal/controller/credentials/**` 新增最小 service seam。合法路径把 exact `context.Context` 与 credential ID 传给现有 C01-F61 repository `Delete` exactly once；成功返回符合现有 Go 风格的最小 `DeleteReport`。

输入/输出与调用接口：唯一 direct callee 是 `CredentialRepo.Delete(ctx, credentialID)`，唯一 direct caller 是未来 C02-F75。只把 repository `derrors.CodeConflict` 映射成 service code `CREDENTIAL_IN_USE`，并以 `Unwrap` 保留 repository error；其余 repository error 按现有 service convention 保持分类/identity。invalid context/ID 与 nil/typed-nil dependency 按现有 credential service model 返回稳定 local domain error。

允许路径：

- `internal/controller/credentials/**`
- 本 Worker note
- `docs/pm/PM02/README.md`

最小证明：只运行一次 focused credential package command，直接覆盖 success/exactly-once、`CodeConflict -> CREDENTIAL_IN_USE` 与 cause preservation、非 conflict passthrough/identity、invalid/dependency；至少一个 package-external 或同 focused package 的真实 `OpenControllerDB -> RunControllerMigrations -> Repository.Delete -> service` 调用链。另做 touched-Go `gofmt`、`git diff --check`、exact allowed-path、clean/head checks。

不在本任务：SQLite/driver classification、standalone COUNT/reference precheck、fake lookup、修改 repository code/error、nodes schema/migrations、其他 CRUD、C02-F75、HTTP/router/process、SSH、catalog/global docs、相邻 Function、broad/race/vet/security/coverage/unrelated gates、merge 或下一 Function。

交接要求：使用唯一 branch `pm02/c04-f03-delete-credential`，提交并 push，创建一个 Ready non-draft PR，`Closes #155`、`Refs #38`；向 PM 返回 exact commit/PR、实际路径、focused 输出、diff/data-flow self-review 和遗留项，保持 unmerged。

## Worker handoff

- Runtime acceptance: `pwd=/root/.codex/worktrees/dd0d/xui`; `uid=0(root) gid=0(root) groups=0(root)`; `HOME=/root`; `CODEX_HOME=/root/.codex`; unrestricted filesystem / `danger-full-access` / approval `never`. The worker checkout is intentionally detached at the task baseline; `/root/.codex/worktrees/7481/xui` holds the same local branch name for PM02.
- Baseline: `9fc5092e462dd58283a11743dfb750e1daef3241`; `origin/main=0f6c8c3021829911b373ea6d71cef8f3072b30b6`; remote branch `pm02/c04-f03-delete-credential` was advanced from the baseline.
- Product commit: `a4b46cd0920d8442d665b9b080e898ce0fa3b706`; Ready PR [#156](https://github.com/wcyws/xui/pull/156), `OPEN / non-draft`, `Closes #155`, `Refs #38`; it remains unmerged.
- Changed product paths: `internal/controller/credentials/delete.go` and `internal/controller/credentials/delete_test.go`. No repository, migration, schema, HTTP, router, process, SSH, catalog, or adjacent Function files changed.
- Service flow: validate nil context and exact trimmed/non-blank ID, reject nil/typed-nil repository dependency, call `CredentialDeleterRepository.Delete(ctx, credentialID)` exactly once on the valid path, return `DeleteReport{ID: credentialID}` on success, map only repository `derrors.CodeConflict` to `CodeCredentialInUse` (`CREDENTIAL_IN_USE`) with the original repository error as the direct wrapped cause, and return every other repository error unchanged.
- Focused verification: `go test ./internal/controller/credentials -run '^TestCredentialDeleter' -count=1` — PASS (`0.012s`). It covers exact context/ID and exactly-once delegation, conflict/cause mapping, non-conflict identity passthrough, invalid/nil-like dependencies, and a real `OpenControllerDB -> RunControllerMigrations -> Repository.Delete -> service` success plus FK-conflict chain. Touched Go was formatted; staged `git diff --check` passed.
- Review: fixed point `9fc5092e462dd58283a11743dfb750e1daef3241`; Standards 0 documented violations / one non-actionable duplication judgement; Spec 0 findings. The real-test SQL is postcondition observation and FK fixture setup, not a service precheck.
- Remaining gates and limits: PM must independently verify the final PR head, allowed paths, clean state and mergeability; PM owns review and Ready handoff, while Supervisor owns the independent gate and merge. No full/race/vet/security/coverage/unrelated gates were run, and no next Function was started.

## Post-merge closeout

- PR [#156](https://github.com/wcyws/xui/pull/156) merged as `bbe16648066c3ddc1bd55420f216a2766a12edb9`; issue #155 is CLOSED/completed and remote branch `pm02/c04-f03-delete-credential` is deleted. `main==origin/main` at that merge commit.
- Supervisor post-merge `go test ./internal/controller/credentials -run '^TestCredentialDeleter' -count=1` PASS (`0.017s`). No product test was rerun during docs-only closeout.
- Worker Session `019fef74-5063-7391-970c-d85d48fe8896` is archived, absent from the live task list, and no longer Active. No C02-F75 or next Function was started.
