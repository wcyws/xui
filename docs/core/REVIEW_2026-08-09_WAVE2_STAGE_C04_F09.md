# Wave 2 catalog/provider conflict review: C04-F09 ListCredentials (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`main@ecf0b4fa98b294a94325c0faaf1ce4202038ee2c` 的真实 root/Linux 干净 worktree、canonical Reviewer route 与 delivery skill、用户/产品/架构/交付/状态文档、PM02 README、C01-F60/C04-F05/C04-F09/C02-F71 active 与 immutable source contracts、API catalog/product spec，以及真实 `SSHCredential`、`CredentialView`、`Repository.List`、`MaskCredential` 和既有 single-read composition。
- 结论：active catalog 存在真实 provider 矛盾。C04-F09 的 logical output 与 C02-F71 consumer要求 masked `[]CredentialView`，C01-F60 只提供 persistence `[]SSHCredential`；唯一现有合法 projection 是 C04-F05。新增 direct `C04-F09 -> C04-F05`，并同步 C04-F09 callees 与 C04-F05 callers。
- PM/Wave 建议：本 Stage Review 发布后 C04-F09 可由 Supervisor/PM 按普通流程启动；Reviewer 不启动 PM/Worker、不实现产品代码、不合并本 PR，也不成为逐 Function gate。
- 接口或路径决定：service按 C01-F60 已保证的 deterministic ID order读取 entities，对每项调用现有 pure `MaskCredential`，以相同顺序返回现有三字段 `[]CredentialView`。repository error原样保持，整体 read-only；不得返回 entity、复制 projection或制造 fake/no-op edge。
- Reference 动作：无。canonical contracts与真实 provider/consumer代码足以裁决。
- 真实阻塞：catalog/provider blocker由本 PR解除；C04-F09实现、C02-F71、router与 Controller process仍未完成。
- 下一步：Supervisor在本 PR发布后按普通流程决定是否启动 PM02/C04-F09；PM自主决定 constructor、内部 helper/interface 与测试 mechanics。

## Why the edge is mandatory

真实数据路径只有下列一种与全部既有合同同时兼容：

```text
C01-F60 Repository.List
  -> []SSHCredential in deterministic ID order
  -> C04-F09 ListCredentials
  -> for each entity: C04-F05 MaskCredential
  -> []CredentialView{Name, Type, UpdatedAt}, same order
  -> C02-F71 HandleListCredentials
```

- `SSHCredential` 是 persistence entity，包含 ID、Name、Kind、Username、EncryptedSecret、CreatedAt、UpdatedAt。
- `CredentialView` 是已发布的唯一 public projection，精确只有 JSON `name/type/updated_at`；ID、username、ciphertext/secret、createdAt被明确排除。
- `Repository.List` 的职责是返回 entity，并已保证 deterministic `ORDER BY id ASC`、non-nil empty slice、opaque bytes isolation、read-only及失败时无 partial rows；它不拥有 public projection。
- `MaskCredential` 是现有无 error、无副作用的唯一 entity→view provider；既有 C04-F08 已真实采用相同 composition。
- C04-F09 原 active callee只有 C01-F60，却要求输出 view。若不登记 C04-F05，Worker只能泄漏 entity、在 C04-F09复制 projection，或添加 fake/no-op调用。三者都违反 active contract或既有唯一 provider seam。

因此这不是为了恢复计数而添加的边，而是实际可执行路径所必需。Reviewer介入理由是 **active catalog 与已合并 provider/consumer contract发生真实矛盾**，符合 Reviewer route 的跨 PM/interface conflict职责；不是日常实现审批。

## Active versus immutable source decision

- 新增 active edge：`C04-F09,C04,PM02,C04-F05,C04,PM02,False,false,PM02,PM02,false,PM01,PM01`。
- C04-F09 active callee list由 `C01-F60` 改为 `C01-F60;C04-F05`。
- C04-F05 active caller list由 `C04-F08` 改为 `C04-F08;C04-F09`。
- Active totals由 **644** 变为 **645 rows / 645 unique edges**；ownership保持 **541 rows / 541 unique Functions / 1598 points**。
- `docs/source/planning_v2.0/` 是 immutable planning snapshot：641 source edges、22 audit checks与23 manifest hashes均不修改。source中缺 edge正是本轮 active correction的对象，不反写原始事实库。

## Frozen cross-boundary behavior

Reviewer只冻结可观察的跨 provider/caller行为：

1. C04-F09 调用 C01-F60读取 entities；不直接读 SQL，不拥有 DB、transaction、migration或 lifecycle。
2. 对每一项精确消费现有 C04-F05 `MaskCredential` 语义，返回现有 `CredentialView`，保持 repository提供的顺序；不得 sort、filter、deduplicate、normalize或重新生成时间。
3. 空列表保持成功的 non-nil empty view slice；repository失败保持 error与无 partial output语义，不 swallow、wrap成新不兼容错误或继续 projection。
4. 整条 service路径read-only，无 secret decode/log/cache/HTTP/SSH side effect。
5. 输出不得含 ID、username、EncryptedSecret/secret/ciphertext或CreatedAt，也不得通过 entity embedding、parallel DTO、map/custom marshaler或 debug metadata旁路携带。
6. C02-F71、router与 process不是 C04-F09 Worker范围；完成 C04-F09不等于用户可见 REST闭环。

PM02自主决定 constructor签名、窄 repository interface、internal helper、nil/typed-nil与context mechanics、测试文件/fixture/call-count组织及 RED/GREEN顺序。只要 observable behavior与上述边界相同，Reviewer不规定具体实现。

## Scope and handoff

本 PR 只修改两个 direct active catalogs、`docs/core/STATUS.md`、`docs/pm/PM02/README.md` 与本文；不修改 product code、immutable source planning、API/product spec、Worker notes或其他 PM文档。

C04-F09 后续实现必须消费真实 C01-F60与现有 C04-F05，禁止：

- 将 `[]SSHCredential` 直接返回给 HTTP consumer；
- 在 service内复制三字段 struct/map projection以绕开 C04-F05；
- 为满足 catalog制造 fake/no-op `MaskCredential` call；
- 扩展 `CredentialView`，或引入第二套 `SSHCredentialView`；
- 吞并 C02-F71、router/process、repository/schema或 credential CRUD。

本 Reviewer停止于本次 catalog/provider裁决与纯 docs PR；不实现、不启动 PM/Worker、不合并。

## Fresh verification

- 首轮 exact diff `ecf0b4fa98b294a94325c0faaf1ce4202038ee2c...fb58dc88293dd18a70f22f319c1b8b8dcfb06af2` 的独立双轴复审为 **Standards 1 / Spec 0**。唯一 Standards finding是本节仍以未来式列验证门槛、没有附已执行结果；`c7f7c49e53ee239c3318d9b94be67864fa518771` 补齐运行证据后复审仍为 **Standards 1 / Spec 0**，唯一 remaining是 terminal PR/head/worktree证据仍写成待执行。下列终态记录修复该 docs-only finding。Spec两轮均确认 direct edge、caller/callee同步、冻结边界、五文件scope与“不实现/不启动/不合并”完整，无 scope creep。
- `83c2a0c9ab64eca5d38bca93d6420d9708956314` 的 Supervisor复审为 **Spec 0 / Standards 1 P2**。唯一 actionable finding由 byte evidence精确收窄：active call catalog中两条未发生语义变化的既有 records（C04-F09→C01-F60、C05-F02→C04-F04）被 patch context意外改成 LF。它们已恢复为 baseline CRLF；新增 C04-F09→C04-F05保持 LF，使 mandatory `git diff baseline...HEAD --check`通过。ownership rows C04-F05/C04-F09本身发生语义修改，按 PR #91 precedent保持 LF，因为把已修改行写回 CRLF会被 diff check判 trailing whitespace；不采用“所有 touched rows一律CRLF”的宽泛规则。
- `git diff --check`：通过；baseline diff精确为两个 direct active catalogs、`docs/core/STATUS.md`、`docs/pm/PM02/README.md` 与本文，无 product code、immutable source planning或API/product spec修改。
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`：**22/22 checks passed**；source `call_edges.csv`保持 **641** rows。
- 在 `docs/source/planning_v2.0` 执行 `sha256sum -c ../../catalog/source_planning_v2.0.sha256`：**23/23 entries OK**；`docs/source/` diff为空。
- strict active catalog audit：ownership **541 rows / 541 unique Functions / 1598 points / 0 missing PM**；calls **645 rows / 645 unique edges / 0 missing endpoint**；C04-F09 callees精确为 C01-F60/C04-F05，C04-F05 callers同步包含 C04-F08/C04-F09。
- `go vet ./...` 与 `go test -count=1 ./...`：全仓通过。
- PR [#96](https://github.com/wcyws/xui/pull/96) 已发布为 Ready；remediation head `c7f7c49e53ee239c3318d9b94be67864fa518771` 的 fresh metadata为 **OPEN/CLEAN/MERGEABLE/unmerged**，local HEAD、upstream与 GitHub `headRefOid`三者相等，worktree clean。其后的 terminal record commit只追加本段已执行证据与review chronology，不改变 catalog、scope或冻结合同；交接前再次外部核验最终 local=remote、clean与 PR metadata。
