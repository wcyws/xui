# C02-F72 `HandleCreateCredential` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#109](https://github.com/wcyws/xui/issues/109)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- PR：[#110](https://github.com/wcyws/xui/pull/110)，OPEN / Ready / CLEAN / MERGEABLE / unmerged；terminal PM review 已接受，当前 Ready for Supervisor gate
- Worker 状态：已停止/idle；terminal docs-only acceptance sync 已完成，未启动下一 Function
- Function：`C02-F72 HandleCreateCredential(w,r)`，3 points；没有新增 Function、points 或 active call edge
- Baseline：`origin/main@89f963b2d3917801cc4e508a72e6af3d4ebf515c`
- Product commit：`296aec360b407ef783f081724486ee5c4bd64981` (`feat(pm02): add credential create HTTP handler`)
- Branch：`codex/pm02-c02-f72-create-credential`
- Worktree：`/home/wcyws/.codex/worktrees/e02c/xui`

## Fixed-head review and docs-only remediation

- Initial PM fixed-head review：head `bf05396f1fb9c8db817d3b7405466aa884553f72`；Standards `1 actionable P2` / Spec `0`。
- 唯一 P2：`docs/pm/PM02/README.md` 将 C02-F72 handoff 插入在完整 C02-F73 block 与其后 Supervisor P3 round 之间，容易把该段落误归因于 F72。
- Docs-only remediation：将 C02-F72 handoff 移到完整 C02-F73 block（包括 Supervisor P3 round）之后，并同步本 note 与 PM02 README 的 review/remediation/current-truth 记录；只修改本 note 与 PM02 README，不改产品代码或测试。
- Current truth：terminal PM review accepted at head `0263aeb05f8e3dc5dd33df4e5502f733850f5e62`, Standards `0` / Spec `0`；PR #110 仍为 OPEN、非 draft、CLEAN、MERGEABLE、未合并，当前 Ready for Supervisor gate。PM 不负责 merge，未启动下一 Function；Worker 已停止/idle。

## Scope and frozen seam

本 Worker 只实现 C02-F72；产品改动严格位于：

- `internal/controller/httpapi/credentials/handler.go`
- `internal/controller/httpapi/credentials/handler_test.go`

新增窄 C04-F01 seam：

```go
type CredentialCreator interface {
    CreateCredential(context.Context, credentials.CreateCredentialInput) (credentials.CredentialView, error)
}
```

`CreateCredentialRequest` 精确只有 `name`、`type`、`username`、`secret` 四个 JSON 字段。`NewCreateHandler` 注入既有 C04-F01 creator；`HandleCreateCredential` 使用现有 C02-F02 `common.DecodeJSON`，将 `secret` 做最薄的 `string -> []byte` 转换，把 exact `r.Context()` 与 `credentials.CreateCredentialInput{Name, Type, Username, Secret}` 传给 creator，合法请求恰好调用一次。

成功与错误都通过既有 C02-F03 `common.WriteAPIResultContext` 写统一 envelope；成功只消费既有 `CredentialView{Name, Type, UpdatedAt}`，data 精确为 `name/type/updated_at`。HTTP/common 不接收 `SSHCredential`、不调用 `MaskCredential`、不复制 projection；service/decode cause 与 writer failure 沿本包既有 `joinErrors` 模式保留。

本 Worker 未注册 router/process，未实现其他 credential CRUD，未修改 common、domain/service/entity、repository/schema/migration、codec、catalog、source、core、user 或 route 文档。

## Focused verification

```text
go test ./internal/controller/httpapi/credentials -run '^TestHandleCreateCredential' -count=1  PASS
gofmt -l internal/controller/httpapi/credentials/handler.go internal/controller/httpapi/credentials/handler_test.go  PASS (empty)
git diff --check  PASS
allowed product-path check  PASS
```

Focused tests cover representative password/private-key bodies, exact request context and translated input, one service call on success/business error, zero service calls after bad JSON, `API_BAD_JSON` and service error mapping, exact three-field success data, forbidden ID/username/secret/ciphertext/encrypted_secret/created_at fields and values, plus one broken-writer case proving service and writer causes remain observable. Existing GET/LIST credential handler focused regression also passed before the product commit.

Per Issue #109 and the direct Worker instructions, no full suite, race, vet, security audit, source/catalog/hash/count audit, repetition loop, coverage, or unrelated gate was run.

## Remaining limits

PR #110 is intentionally Ready, non-draft, OPEN and unmerged for the Supervisor gate; PM does not merge. Router/process registration, user-visible REST closure, other credential CRUD, Node endpoint/repository work, SSH transport/signer, and controller process work remain outside this Function. No next Function was started.
