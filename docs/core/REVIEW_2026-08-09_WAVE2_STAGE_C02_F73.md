# Wave 2 API/ownership conflict review: C02-F73 HandleGetCredential (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`main@38e3b55ca00d3279e4c386a70f5aba94dad4d977` 的真实 root/Linux 干净 worktree、Reviewer route 与 delivery skill、PRODUCT/ARCHITECTURE/DELIVERY/REFERENCES/STATUS、PM00/PM02 README、active ownership/call catalogs、原始 C02-F73 contract/call graph/API catalog，以及实际 Go 1.25、PM00 `DecodeJSON`/`WriteAPIResultContext` 和 PM02 C04-F08 代码。
- 结论：active owner 维持 **PM02**；`GET /api/v1/credentials/{id}` 的唯一 transport input 是 path variable `id`，不读取 JSON body。删除 active `C02-F73 -> C02-F02 DecodeJSON`；保留 `C02-F73 -> C04-F08` 与 `C02-F73 -> C02-F03`。原始 source 641-edge 事实库保持不可变。
- PM/Wave 建议：**C02-F73 可启动**。本 PR 只发布一项 global active-catalog correction，不是 per-function approval gate；合同发布后由 Supervisor/PM 按普通流程启动 Worker，PM02 自主决定 implementation 与 test mechanics。
- 接口或路径决定：canonical transport contract 是 bodyless `GET /api/v1/credentials/{id}`，logical input 来自 path variable `id`；当前 Go 1.25 原生支持 `Request.PathValue`，因此无需 router 提供新的 extraction seam。active direct callees精确为 C04-F08/C02-F03；具体 constructor、handler/function shape与内部错误观察组织由 PM02决定。
- Reference 动作：无。canonical API、原始逻辑输入和当前 Go/common/service 代码已经足以裁决。
- 真实阻塞：C02-F73 本身无 provider/path-extraction blocker；C02-F01 router 与 Controller process entrypoint仍未实现，因此完成本 handler 不等于用户可访问的 REST route 已闭环。
- 下一步：本 global contract correction 合并发布后，Supervisor/PM 按普通交付流程创建 PM02/Worker Session；Reviewer 不继续充当该 Function 的 gate。router、process与其他 credential handlers仍按各自 ownership后续实现。

## Source versus active catalog decision

原始 planning 同时记录了三项事实：

1. API route 是 `GET /api/v1/credentials/{id}`；
2. C02-F73 logical input 是 `credential_id`；
3. generated common-handler call list包含 `DecodeJSON`。

前两项是具体 route/input contract；第三项来自对全部 C02 handlers 套用统一 body-decode sequence 的机械生成。实际 `DecodeJSON` 明确要求 request body恰有一个 JSON value，空 body返回 `API_BAD_JSON`。在 GET-by-path handler调用它只能产生 GET body要求、synthetic payload、no-op 或 fake call，都会违反 canonical route，且没有产品语义。

因此 active catalog以具体 route/input contract为准：

```text
GET /api/v1/credentials/{id}
  -> path credential_id
  -> C04-F08 GetCredential
  -> C02-F03 WriteAPIResult
```

- `docs/source/planning_v2.0/` 不修改，source audit 仍是 22/22，manifest仍是 23 hashes，原始 `call_edges.csv` 仍有 641 rows。
- active baseline 原有 645 unique edges；删除 `C02-F73 -> C02-F02` 这一条后精确变为 **644 unique edges**。原始 source 641 edges 是独立的 immutable snapshot；active catalog 此前已有多组有增有减的裁决边，不能用 source 总数加减单一类别推导 active 集合。
- ownership仍是 **541 unique Functions / 1598 points**；C02-F73 仍由 PM02 实现，C02-F02/C02-F03 仍由 PM00拥有。
- active ownership row 同步删除 C02-F73 的 `C02-F02` callee，C02-F02 的 active caller list 同步删除 C02-F73；source rows和source hash不变。

## Published boundary and observable compatibility

本次 Reviewer 只冻结跨 ownership/API/catalog 的可观察边界：

- PM02 owns C02-F73 and `internal/controller/httpapi/credentials`；PM00继续唯一拥有 common HTTP adapters；
- request语义是 bodyless `GET /api/v1/credentials/{id}`，credential ID来自 canonical path input，不得为了保留计数制造 GET JSON body、synthetic DecodeJSON、no-op或 fake call；
- C02-F73 的 active direct callees精确为 C04-F08/C02-F03；不直接越过 C04-F08读取 repository或重做 masking；
- HTTP output继续兼容 PM00 common envelope、`request_id`、domain-error mapping与写失败可观察性；credential data继续使用既有无 secret 的 C04-F08 view；
- 重复 GET保持只读兼容，断连/写失败不产生额外业务 mutation；
- C02-F01 router与 Controller process entrypoint仍未完成，不能由 isolated handler完成度替代。

PM02 自主决定 constructor dependency、`http.Handler` 或 function/method shape、path-value test fixture、调用次数断言、nil/typed-nil处理、context/cancel与 broken-writer mechanics、replay测试组织和 scope命令。Reviewer不规定这些实现/测试细节，只要求最终 HTTP 行为与上述已发布合同兼容。

Completion of C02-F73 只表示 isolated handler行为完成并验证，不声称 route registration、Controller startup、credential CRUD或用户可见端到端 REST已经闭环。

## Candidate decision and exact counts

- Candidate：**PM02 C02-F73 HandleGetCredential — startable after this review merges**。
- Active owner：PM02；legacy/source owner：PM00。
- Direct active callees：exactly C04-F08 and C02-F03。
- Catalog totals after correction：**541 rows / 541 unique Functions / 1598 points / 644 rows / 644 unique active edges / 0 missing PM / 0 missing endpoint**。
- Immutable source totals：**641 source edges; audit 22/22; hash manifest 23/23**。

## Fresh review and verification

- Review chronology：pre-PR review修正 PM02 current-state drift 与 active/source count推导；Supervisor PR review随后收敛 Reviewer 对 handler/test mechanics 的过细规定。初始 EOL concern要求 edited rows恢复CRLF，但 final mandatory `git diff ... --check` 直接证明 changed CRLF records会被判 trailing whitespace，因此该 concern被终态 gate evidence supersede；本次 touched rows 49/539采用与既有 changed N00-F01 row 305相同的 bare-LF precedent。final fixed-diff 独立复审为 **Standards 0 / Spec 0**。
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`：**22/22 checks passed**；source `call_edges.csv` 保持 641。
- 在 `docs/source/planning_v2.0` 执行 `sha256sum -c ../../catalog/source_planning_v2.0.sha256`：**23/23 entries OK**；`docs/source/` diff为空。
- strict active catalog audit：**541 rows / 541 unique IDs / 1598 points / 0 missing PM；644 rows / 644 unique edges / 0 missing endpoint**；C02-F73 edges精确为 C04-F08/C02-F03。
- 为避免无语义的 542-line EOL normalization，ownership catalog只将本次 touched rows 49/539写为LF，并保留既有 N00-F01 row 305 LF；其余历史CRLF不改。终态为 539 CRLF / 3 localized bare-LF；标准 `git diff 38e3b55ca00d3279e4c386a70f5aba94dad4d977...HEAD --check`、`go vet ./...`、`go test -count=1 ./...`：全部通过。
- baseline diff只包含两个 active catalogs、`docs/core/STATUS.md`、`docs/pm/PM02/README.md` 与本文；无产品代码、source planning、router、process或 Worker task修改。
