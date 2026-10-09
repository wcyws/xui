# Wave 2 catalog/provider conflict review: C04-F09 ListCredentials (2026-08-09)

本文保留原 provider/caller 评审证据；公开四字段投影按 [Node onboarding 合同](../pm/PM02/workers/node-onboarding.md)更新，旧核验时间不代表当前重新验收。

## Why the edge is mandatory

真实数据路径只有下列一种与全部既有合同同时兼容：

```text
C01-F60 Repository.List
  -> []SSHCredential in deterministic ID order
  -> C04-F09 ListCredentials
  -> for each entity: C04-F05 MaskCredential
  -> []CredentialView{ID, Name, Type, UpdatedAt}, same order
  -> C02-F71 HandleListCredentials
```

- `SSHCredential` 是 persistence entity，包含 ID、Name、Kind、Username、EncryptedSecret、CreatedAt、UpdatedAt。
- `CredentialView` 是已发布的唯一 public projection，精确只有 JSON `id/name/type/updated_at`；username、ciphertext/secret、createdAt被明确排除。
- `Repository.List` 的职责是返回 entity，并已保证 deterministic `ORDER BY id ASC`、non-nil empty slice、opaque bytes isolation、read-only及失败时无 partial rows；它不拥有 public projection。
- `MaskCredential` 是现有无 error、无副作用的唯一 entity→view provider；既有 C04-F08 已真实采用相同 composition。
- C04-F09 的 active callee 必须包含 C01-F60 与 C04-F05，才能沿唯一 provider seam 将 persistence entities 投影为 public views；不能泄漏 entity、复制 projection 或添加 fake/no-op 调用。

## Frozen cross-boundary behavior

跨 provider/caller 行为：

1. C04-F09 调用 C01-F60读取 entities；不直接读 SQL，不拥有 DB、transaction、migration或 lifecycle。
2. 对每一项精确消费现有 C04-F05 `MaskCredential` 语义，返回现有 `CredentialView`，保持 repository提供的顺序；不得 sort、filter、deduplicate、normalize或重新生成时间。
3. 空列表保持成功的 non-nil empty view slice；repository失败保持 error与无 partial output语义，不 swallow、wrap成新不兼容错误或继续 projection。
4. 整条 service路径read-only，无 secret decode/log/cache/HTTP/SSH side effect。
5. 输出含原持久 ID，不得含 username、EncryptedSecret/secret/ciphertext或CreatedAt，也不得通过 entity embedding、parallel DTO、map/custom marshaler或 debug metadata旁路携带。
6. C04-F09 仅承担 list service；HTTP adapter、router 与 process composition 分别由对应调用层负责。

## Fresh verification

- 首轮 exact diff `ecf0b4fa98b294a94325c0faaf1ce4202038ee2c...fb58dc88293dd18a70f22f319c1b8b8dcfb06af2` 的独立双轴复审为 **Standards 1 / Spec 0**。唯一 Standards finding是本节仍以未来式列验证门槛、没有附已执行结果；`c7f7c49e53ee239c3318d9b94be67864fa518771` 补齐运行证据后复审仍为 **Standards 1 / Spec 0**，唯一 remaining是 terminal PR/head/worktree证据仍写成待执行。下列终态记录修复该 docs-only finding。Spec两轮均确认 direct edge、caller/callee同步、冻结边界、五文件scope与“不实现/不启动/不合并”完整，无 scope creep。
- `83c2a0c9ab64eca5d38bca93d6420d9708956314` 的 Supervisor复审为 **Spec 0 / Standards 1 P2**。唯一 actionable finding由 byte evidence精确收窄：active call catalog中两条未发生语义变化的既有 records（C04-F09→C01-F60、C05-F02→C04-F04）被 patch context意外改成 LF。它们已恢复为 baseline CRLF；新增 C04-F09→C04-F05保持 LF，使 mandatory `git diff baseline...HEAD --check`通过。ownership rows C04-F05/C04-F09本身发生语义修改，按 PR #91 precedent保持 LF，因为把已修改行写回 CRLF会被 diff check判 trailing whitespace；不采用“所有 touched rows一律CRLF”的宽泛规则。
- `git diff --check`：通过；baseline diff精确为两个 direct active catalogs、`docs/core/STATUS.md`、`docs/pm/PM02/README.md` 与本文，无 product code、immutable source planning或API/product spec修改。
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`：**22/22 checks passed**；source `call_edges.csv`保持 **641** rows。
- 在 `docs/source/planning_v2.0` 执行 `sha256sum -c ../../catalog/source_planning_v2.0.sha256`：**23/23 entries OK**；`docs/source/` diff为空。
- `go vet ./...` 与 `go test -count=1 ./...`：全仓通过。
- PR [#96](https://github.com/wcyws/xui/pull/96) remediation head `c7f7c49e53ee239c3318d9b94be67864fa518771` 的验证记录：local HEAD、upstream 与 GitHub `headRefOid` 三者相等，worktree clean。
