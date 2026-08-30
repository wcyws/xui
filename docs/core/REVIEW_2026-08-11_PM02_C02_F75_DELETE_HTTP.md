# PM02 C02-F75 delete credential HTTP contract review (2026-08-11)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：clean `main==origin/main==9d76cc7479d403601049b95c1d8c7ff8c759b3c7`、Reviewer route、XUI delivery skill、相关用户红线、STATUS/DELIVERY/GITHUB/PM index、PM02 README、C02-F75/C04-F03/C02-F02/C02-F03 active rows/edges、immutable C02-F75 contract/API catalog、merged C04-F03、现有 credential handlers/focused tests/common adapters，以及 C02-F73/C02-F74 已合并 Reviewer 裁决。
- 结论：C02-F75 的 canonical transport 是 bodyless `DELETE /api/v1/credentials/{id}`；logical ID 只来自 Go 1.25 `r.PathValue("id")`。删除 active `C02-F75 -> C02-F02 DecodeJSON`，保留 `C02-F75 -> C04-F03` 与 `C02-F75 -> C02-F03`；immutable source planning 不改。
- PM/Wave 建议：本 docs/catalog PR 合并后 C02-F75 可由一个新的正式 PM02/Worker 链实现。本 Reviewer 只因真实 route/body/call-edge 冲突介入，不成为逐 Function gate，不启动实现或下一 Function。
- 接口或路径决定：handler 把 exact request context 和 exact path ID 传给 merged C04-F03 exactly once；success/error 都经 existing context-aware C02-F03 serializer 写 typed `DeleteReport` envelope；service/writer 双 cause 沿用同包 `joinErrors`。
- Reference 动作：无。canonical API、common adapter、同包 handler precedent 与 merged provider 足以裁决。
- 真实阻塞：isolated C02-F75 handler 无 provider/body blocker；C02-F01 router 与 Controller process 仍未闭合，因此 handler 完成不等于用户可访问 REST route 已闭环。
- 下一步：Supervisor 合并本 sole Ready PR 后结束 Reviewer lifecycle，再创建新的 PM02/Worker Session 实现 C02-F75。

## Source versus active catalog decision

Immutable planning 同时记录：canonical route 为 `DELETE /api/v1/credentials/{id}`，logical input 为 `credential_id`，但 generated direct-callee list 仍机械包含 C02-F02。实际 `common.DecodeJSON` 要求 body 恰有一个 JSON value，空 body 明确失败为 `API_BAD_JSON`。DELETE-by-path 没有 body DTO；保留该 edge 只能制造 synthetic payload、no-op 或 fake decode，均违反 canonical route/input。

因此 active contract 为：

```text
DELETE /api/v1/credentials/{id}
  -> r.PathValue("id")
  -> C04-F03 DeleteCredential(ctx, id)
  -> C02-F03 WriteAPIResultContext
```

- active C02-F75 owner 维持 PM02；C04-F03 provider 也由 PM02 owns，C02-F03 仍由 PM00 owns。
- active C02-F75 direct callees 精确为 C04-F03/C02-F03；C02-F02 callers 同步删除 C02-F75。
- active totals 从 647 变为 646 unique edges；ownership 保持 541 unique Functions / 1598 points。
- `docs/source/planning_v2.0/` 保持 immutable，原始 641 edges、22项 audit 与23项 hash manifest 不变。

## Frozen minimal handler contract

The narrow service seam is compatible with merged C04-F03:

```go
type CredentialDeleter interface {
	DeleteCredential(context.Context, string) (credentials.DeleteReport, error)
}
```

1. Canonical request is bodyless. Read no body and call no decoder. Read the ID exactly once from `r.PathValue("id")`; do not trim, normalize, read query, accept a body ID, or add fallback extraction.
2. Retain exact `r.Context()` and pass it with the exact path ID to C04-F03 exactly once on the valid dependency path. C04-F03 owns context/ID validation, repository delegation, deletion semantics and `DeleteReport{ID}`.
3. A nil/non-usable response writer or nil request follows the existing credential-handler preamble and must not panic. A nil/typed-nil deleter is the only adapter-owned dependency failure: use event `API_CREDENTIAL_DELETE`, operation `httpapi.credentials.HandleDeleteCredential`, phase `dependencies`, and safe `credential_id` context.
4. On service success, write the exact returned `DeleteReport` once through `common.WriteAPIResultContext(w,ctx,result.Ok(report))` and return its writer error, if any.
5. On dependency or service failure, write exactly one typed `result.Err[DeleteReport]` through the same serializer. Return the original primary cause when writing succeeds; when both primary and writer fail, preserve both through the existing package `joinErrors` behavior.
6. Do not access a repository, DB, transaction, SQLite error, node reference or driver code. Do not reclassify errors or duplicate the merged C04-F03 mapping from repository `CodeConflict` to service `CREDENTIAL_IN_USE`; pass the service error unchanged to C02-F03 and let existing `MapDomainError` own wire translation.
7. Do not add route/process registration, SSH invalidation, event-source wiring, credential-to-node lookup, common refactors, new DTO frameworks or adjacent Function behavior.

Constructor and `ServeHTTP` selector mechanics may extend the existing package shape, but cannot alter this observable contract.

## Minimal focused verification boundary

The future Worker should add only the smallest focused C02-F75 handler cases needed to prove:

- body is not read; exact path ID/context reach C04-F03 once; success serializes exact `DeleteReport`;
- dependency diagnostics use the frozen event/operation/phase and perform zero service calls;
- a representative service error, including existing `CREDENTIAL_IN_USE`, is passed unchanged to the serializer and returned unchanged when writing succeeds;
- one broken-writer case preserves both a service cause and writer cause through existing `joinErrors`.

Do not repeat repository/SQLite/FK integration already proven by C04-F03, and do not inherit the source catalog's generic stream-disconnect/replay/broad error matrix as a mandatory suite. Nil request/writer mechanics need no combinatorial expansion beyond the existing handler pattern.

## Scope and Ready handoff

- Reviewer issue: [#159](https://github.com/wcyws/xui/issues/159).
- Allowed changes: this review, `docs/core/STATUS.md`, `docs/catalog/active_function_ownership.csv`, `docs/catalog/active_call_edges.csv`, and `docs/pm/PM02/README.md`.
- Forbidden changes: product code/tests, immutable source planning, global user docs, other PMs, C02-F75 implementation, router/process or next Function.
- Branch: `codex/reviewer-c02-f75-contract`; Reviewer creates one Ready unmerged PR and reports exact terminal head to Supervisor.

## Fresh Reviewer verification

- startup/base: remote root Linux, clean detached worktree, `HEAD==origin/main==9d76cc7479d403601049b95c1d8c7ff8c759b3c7` before branch creation;
- strict active catalog audit: 541 rows / 541 unique Functions / 1598 points; 646 rows / 646 unique edges / zero missing endpoints; C02-F75 owner PM02, exact outgoing C04-F03/C02-F03, zero incoming;
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`: 22/22 PASS, source call edges remain 641;
- `(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)`: 23/23 OK; source diff against `origin/main` empty;
- `git diff --check`: PASS; exact changed paths are the two active catalogs, this review, `docs/core/STATUS.md`, and `docs/pm/PM02/README.md`;
- no product tests, full/race/vet/security/build/coverage or unrelated gates were run because this is a docs/catalog-only conflict correction.
