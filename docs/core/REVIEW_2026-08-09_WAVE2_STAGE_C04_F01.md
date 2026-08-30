# Wave 2 ownership/API/catalog conflict review: C04-F01 CreateCredential (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`origin/main@0f7904cee9302e9bcf169cfd5adf2a8ed239d1ca`、canonical Reviewer route、XUI delivery skill、完整用户要求与 Supervisor 摘要、产品/架构/交付/状态、PM02 README、tracking [#38](https://github.com/wcyws/xui/issues/38#issuecomment-5230760645)、Reviewer issue [#104](https://github.com/wcyws/xui/issues/104)、C04-F01/C04-F05/C02-F72/C01-F57 source 与 active contracts/call edges，以及已合并的 entity/codec/repository/projection 代码。
- 结论：这是 active catalog drift。C04-F01 服务端拥有 opaque credential ID 生成，请求仍精确只有 `name/type/username/secret`；服务经 `Encode -> Create -> MaskCredential` 后返回现有三字段 `CredentialView`，不返回 persistence `SSHCredential`。
- PM/Wave 建议：现有正式 PM02 task `019fe5cd-137b-7d93-ba37-2bb1cbab3587` 保持 active/contract-blocked 并等待本纯 docs/catalog 裁决；PR #105 合并后 Supervisor 恢复同一 PM Session，由该 PM 冻结 C04-F01 contract 并创建唯一 Worker。Reviewer 不创建 Worker、不实现产品代码、不启动 C02-F72 或其他 Function。
- 接口或路径决定：PM02 service/domain 层在 repository 成功返回实际 UTC timestamps 后调用唯一 C04-F05 projection；C02-F72/PM00 common serializer 只消费 safe view，不过滤 entity，也不直接调用 C04-F05。
- Reference 动作：无。当前 XUI contract 与真实 provider/consumer 代码足以裁决，无需拉取外部源码。
- 真实阻塞：本 PR 只解除 Worker 前 contract/catalog blocker；C04-F01 product implementation、C02-F72、router/process 与用户可见 REST 闭环仍未完成。
- 下一步：Supervisor 合并本 PR 后恢复现有 PM02 task `019fe5cd-137b-7d93-ba37-2bb1cbab3587`；该 PM 创建唯一 C04-F01 Worker。PM 自主决定 constructor、private ID generator seam 与最小测试组织，但不得改变下述可观察合同。

## Evidence and conflict

```text
CreateCredentialInput{Name, Type, Username, Secret}
  -> C04-F01 generates opaque credential ID
  -> C04-F06 SecretCodec.Encode(Secret)
  -> C01-F57 Repository.Create(SSHCredential)
       preserves caller ID and generates CreatedAt == UpdatedAt in UTC
  -> C04-F05 MaskCredential(created entity)
  -> CredentialView{Name, Type, UpdatedAt}
  -> C02-F72 / C02-F03 serialize only the safe view
```

- Source 与 active C04-F01 input 都不包含 ID，因此 C02-F72/request DTO 不应临时扩展 caller-provided ID。
- 已合并 C01-F57 严格要求 caller-provided exact ID，不生成 ID；它只忽略 caller timestamps，单次生成同一 UTC `CreatedAt/UpdatedAt`。
- `SSHCredential` 是 persistence entity，包含 ID、Username、EncryptedSecret 和 CreatedAt；将它返回 HTTP caller 会违反凭据不泄漏的最低产品边界。
- 已合并 C04-F05 是唯一 entity-to-public-view provider，`CredentialView` 精确只有 JSON `name/type/updated_at`。C04-F08 和 C04-F09 已真实复用它，PM00 serializer 只包装 envelope。
- C02-F72 要求 view output，但原 active C04-F01 却返回 entity 且只登记 Encode/Create；Worker 无法在不泄漏 entity、复制 projection 或增加未登记调用的情况下同时满足全部合同。

## Frozen ID ownership

1. C04-F01 owns server-side ID generation. Logical request input remains exactly `name/type/username/secret`; neither C02-F72 nor C01-F57 invents another ownership rule.
2. The generated ID is opaque, non-empty, has no surrounding whitespace, is independent of name/username/secret, and is generated once per valid create attempt. The algorithm/library and a private injectable test seam are PM implementation details, not a new Function ID or product call edge.
3. C04-F01 supplies that exact ID to C01-F57. C01-F57 continues to preserve it byte-for-byte, reject invalid/duplicate IDs, and generate only UTC timestamps.
4. No collision retry is added to this minimal contract. A repository conflict remains a failed create attempt; a later requirement may add explicit retry policy without changing repository ownership.
5. The generated ID remains internal under the already-frozen three-field `CredentialView`. This ruling does not reopen C04-F05's public-field whitelist or add a parallel DTO.

## Frozen return and masking contract

1. C04-F01's exact successful return type is the existing `credentials.CredentialView`; the prior logical `SSHCredentialView` name is the same unique realization, not a second Go type.
2. The success value is exactly `MaskCredential(createdEntity)`, using the entity returned by C01-F57 so `UpdatedAt` is the actual repository-generated UTC value.
3. C04-F01 must never return, embed, serialize, or expose `SSHCredential`, generated ID, username, plaintext secret, encrypted secret/ciphertext, or CreatedAt.
4. Masking belongs in C04-F01's PM02 service/domain path. C02-F72 calls C04-F01 and serializes the returned `CredentialView`; it must not receive an entity and redact it, duplicate the projection, or directly call C04-F05.
5. The observable provider order is ID generation before entity creation, then `Encode -> Create -> MaskCredential`. Validation and dependency checks occur before durable write; exact constructor/helper/error organization remains PM-owned.
6. Encode/generation/repository failure returns no view and does not call MaskCredential. MaskCredential runs only after repository success and is the terminal pure projection before return.

## Active versus immutable source catalog

- Correct active C04-F01 output from `SSHCredential` to `CredentialView` and direct callees from C04-F06/C01-F57 to C04-F06/C01-F57/C04-F05.
- Correct active C02-F72 output spelling from legacy `SSHCredentialView` to canonical `CredentialView`; its callees remain C04-F01/C02-F02/C02-F03 and it does **not** gain a direct C04-F05 edge.
- Add the one required active edge `C04-F01 -> C04-F05`, and add C04-F01 to C04-F05's active caller list.
- Active totals become **541 rows / 541 unique Functions / 1598 points / 646 rows / 646 unique edges**, with zero missing PM and zero missing endpoint.
- `docs/source/planning_v2.0/` remains the immutable original v2.0 snapshot: its contradictory entity output and missing mask edge are historical planning evidence, not the implementation contract. It stays at 641 source edges, 22/22 audit checks, and 23/23 hash entries; no source file or source hash manifest is rewritten.

## Allowed paths and handoff

This Reviewer delivery may change only:

- `docs/catalog/active_function_ownership.csv`
- `docs/catalog/active_call_edges.csv`
- `docs/core/REVIEW_2026-08-09_WAVE2_STAGE_C04_F01.md`
- `docs/core/STATUS.md`
- `docs/pm/PM02/README.md`

No product code, tests, immutable source planning, hash manifest, user/route/skill, other PM, Worker note, dependency, migration, router or process path is authorized.

After merge, the PM/Worker frozen contract is one C04-F01 service only. It may add the smallest required service code and focused tests under `internal/controller/credentials/**`, but must not implement C02-F72, change C01-F57/C04-F05 behavior, extend `CredentialView`, modify repository/schema/codec algorithms, add router/process wiring, or start any adjacent Function.

## Minimal verification

- `git diff --check` and exact allowed-path audit.
- Source audit 22/22; source hash manifest 23/23; source planning files unchanged from baseline.
- Active ownership: 541 rows / 541 unique IDs / 1598 points / zero missing PM.
- Active calls: 646 rows / 646 unique edges / zero duplicates / zero missing endpoints.
- C04-F01 active output/callees exact; C04-F05 callers include C04-F01/C04-F08/C04-F09; C02-F72 output is canonical `CredentialView` and has no direct C04-F05 edge.
- No full repository, race, security, vet, build, or product test gate: this PR changes only docs/catalog.

## Ready handoff

- Reviewer issue: [#104](https://github.com/wcyws/xui/issues/104).
- Sole Ready PR: [#105](https://github.com/wcyws/xui/pull/105), branch `codex/reviewer-c04-f01-contract`; exact terminal head is authoritative in live PR metadata and the final Reviewer handoff.
- Reviewer does not merge. This formal Reviewer Session ends after the exact-head/minimal-gate handoff; Supervisor owns merge and branch lifecycle, then resumes the existing contract-blocked PM02 task `019fe5cd-137b-7d93-ba37-2bb1cbab3587`. That same PM creates the sole C04-F01 Worker; no replacement PM Session is created.
