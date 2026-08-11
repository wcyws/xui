# C04-F03 DeleteCredential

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
