# C02-F71 `HandleListCredentials` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#101](https://github.com/wcyws/xui/issues/101)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- PR：[#102](https://github.com/wcyws/xui/pull/102)，OPEN / Ready / CLEAN / MERGEABLE / unmerged；PM fixed-head review 已完成，不得 merge
- Worker 状态：产品实现、最小 focused 验证、文档同步、push、PR 创建与 PM fixed-head acceptance 均已完成；Worker stopped，Ready for Supervisor
- Function：`C02-F71 HandleListCredentials(w,r)`，3 points；没有新增 Function、points 或 active call edge
- Baseline：`cd58d716c02cfebe650699d096796fa54ec9e101` (`origin/main`)
- Product commit：`bb848edc5998af542707cdee24583ebda5e1cd88` (`feat(pm02): add credential list HTTP handler`)
- Docs sync commit：`6545dffccfba8d3036aeb66c7603f7a917e3287e` (`docs(pm02): hand off credential list handler`)
- Branch：`codex/pm02-c02-f71-list-credentials`
- Worktree：`/home/wcyws/.codex/worktrees/e3ca/xui`

## Scope and frozen seam

本 Worker 只实现 C02-F71；产品改动严格位于：

- `internal/controller/httpapi/credentials/handler.go`
- `internal/controller/httpapi/credentials/handler_test.go`

新增窄 C04-F09 seam：

```go
type CredentialListReader interface {
	ListCredentials(context.Context) ([]credentials.CredentialView, error)
}
```

`NewListHandler` 注入该 seam，`HandleListCredentials` 只消费既有 masked `CredentialView`。精确把 `r.Context()` 传给服务且每次请求只调用一次；不读取 request body、path 或 query，不注册 route，不拥有 DB、repository、transaction、cache 或生命周期。

成功通过既有 `common.WriteAPIResultContext` 写统一 envelope；服务返回 nil 成功列表时在 transport 边界规范为 JSON `[]`。服务错误沿既有 error mapping 写安全 envelope，并原样返回服务 cause；writer failure 与 service/dependency cause 通过既有 `errors.Join` 观察。nil/typed-nil dependency 安全映射为 `UNAVAILABLE`，不 panic。

响应只包含现有 `CredentialView{name,type,updated_at}`；focused tests 覆盖 secret、ciphertext、ID、username、created_at 以及 query 干扰值不进入响应，错误 envelope 不泄漏 internal cause。handler 不修改服务返回 view，固定 request ID 下重复只产生只读 service calls 和相同响应。

明确排除：router、Controller process/app、C02-F72/F73/F74/F75、其他 credential CRUD、domain/store/schema/migration、common refactor、go.mod/go.sum、catalog/source/core/user/route 以及额外安全/审计工作。

## Focused verification

Linux/Go 1.25 当前 Worker worktree：

```text
id; sudo -n true; printf 'sudo=%s\n' "$?"  -> uid=1001(wcyws), gid=0(root), groups=0(root),10(uucp),27(sudo); sudo=0
go test ./internal/controller/httpapi/credentials -run '^TestHandleListCredentials' -count=1  PASS
go test ./internal/controller/httpapi/credentials -run '^TestHandle(Get|List)Credential' -count=1  PASS
gofmt -l internal/controller/httpapi/credentials/handler.go internal/controller/httpapi/credentials/handler_test.go  PASS (empty)
git diff --check  PASS
```

Focused behavior includes success/non-empty list, empty list as `[]`, exact context, one service call, existing success/error serializer mapping, service and writer cause observation, nil/typed-nil safety, forbidden-field checks, and read-only replay. Per issue #101, no full-repo test, race, repetition-count, coverage, unrelated lint/security/audit gate was run.

## PM fixed-head acceptance

- Review fixed head：`0f3f9e0536df38eb85fdd9575d7cc024d3562b68`
- Terminal PM decision：Standards `0` actionable / Spec `0`。
- Waived judgement 1：broken-writer、nil/typed-nil 与 replay focused cases 是 issue #101 明确要求的最小 direct set，因此保持，不做测试删减或产品修改。
- Waived judgement 2：C04-F09 contract 已保证 diagnostics 不含 credential material；issue #101 要求 preserve service cause，且 C02-F73 已建立相同 return pattern。因此不基于 artificial serializer-redaction sentinel 引入 wrapper 或 error-contract change。
- PM fresh exact-head gate：`go test ./internal/controller/httpapi/credentials -run '^TestHandle(Get|List)Credential' -count=1` PASS；`gofmt -l` empty；`git diff --check` PASS；exactly 4 authorized files；docs-only request 前 worktree clean。
- 本次后续只允许更新本 handoff 与 PM02 README；不改 product code/tests、不加 tests、不碰 issue/catalog/core/user/route、不 merge、不启动下一 Function/Reviewer。

## Environment and remaining limits

当前用户保留自己的 `HOME=/home/wcyws` 与 `CODEX_HOME=/home/wcyws/.codex`；未借用其他用户的 Codex 状态。`sudo -n` 已按 PM02 live-host 指令复核为成功；本任务无需 privileged mutation。PM fixed-head acceptance 已完成，Worker stopped/Ready for Supervisor；不得启动下一 Function 或 Reviewer。本 handoff 不声称 route registration、process wiring 或用户可见 REST 闭环完成。
