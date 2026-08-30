# 2026-08-13 Zcode 产品 Stacks 阶段评审

> **历史归档，已被取代，不得执行。** 本文保留当时评审原文，不定义当前 Zcode 选题、职责或启动方式；
> current 规则只认 [`../../core/ZCODE_COLLABORATION.md`](../../core/ZCODE_COLLABORATION.md)。

## 检查范围与固定证据

- Reviewer 环境：`uid=0(root)`，`HOME=/root`，cwd
  `/root/.codex/worktrees/886b/xui`；worktree 可写；GitHub 账号 `wcyws` 对
  `wcyws/xui` 具有完整仓库权限。
- 启动 baseline 为 `b42ccaaf55e8bfc8ebcd201e3f9d13ec4612558e`。评审期间
  `main` 仅因 Supervisor 文档 PR #261/#263 前进；本报告提交前重新固定 live
  `origin/main=f26ec5d3a03448a0b0ab6ef4281d9d48f9140e83`。这两次 drift
  不修改产品路径。
- Reviewer 返回后，Supervisor 又以 docs-only PR #264 把 Zcode 非阻塞 sidecar 边界合入
  `main=64218b4c614193515499385730687539bb3f3b57`；不改变本报告任一产品 finding。
- 五条 final head：PM04 #225 `23602ba0d761fc0baa22ee027ef1967258ccd909`；
  PM17 #215 `95d95cf0e869a637c1871728e0a696d32c483d46`；PM15 #235
  `47ff23b6a00ccb0aa28057f95009170b7ad55881`；PM11 #245
  `2ecf0822ce0cecc8659f0f7aad95c5722b8fe7c0`；PM12 #259
  `683feba7adbab72ecbb5732fb44991419ac7ad10`。
- 33 个 PR 均为单 commit；每个 stacked PR 的 live base branch、第一父提交和前一
  PR head 完全一致。五个 final diff 的 owned paths 两两无交集；所有根 PR 的共同
  merge-base 为 `1cc65e013ecc4d1de98a4582ffd9a4c346c13cee`。
- “未开垦”只表示当时实现为空，不表示 ownership 为空；C01-F11..F26、F40..F56
  已在 active catalog 唯一归属 PM04/PM17/PM15/PM11/PM12。

## 总结裁决

| Chain | Function IDs | 裁决 | 主要证据与返修 |
|---|---|---|---|
| PM04 #195→#225 | C01-F11..F20 | **RED** | C01-F14 合同要求删除 Client 及受控关联，但 `store/clients/repository.go:471-508` 只删 `global_clients`，而 #205 已登记该债、#225 仍称 repository 完整。C01-F16 的 `Binding` 与 migration 3005 只有 node/client/enabled（`clients/types.go:18-25`、`migrations.go:42-50`），缺 PM04 README 明定且 C09-F04 输入需要的 Inbound 关联。需在原 stack 顶部补同事务受控删除，并冻结/实现 inbound 关联 schema/type 后复审。 |
| PM17 #197→#215 | C01-F21..F26 | **RED** | C01-F22 `Save` 只更新 payload/time，却从 caller 复制 `CreatedAt` 且返回值漏掉已持久化的 `LastAppliedRevisionID`（`store/drafts/repository.go:268-351`），不满足返回态与持久态一致。C01-F26 可写不存在或属于其他 node 的 revision（`:783-825`）；其直接 caller C19-F06 没有另一个校验 service。需事务内读回不可变/应用字段并校验 revision 归属。 |
| PM15 #227→#235 | C01-F40..F44 | **RED** | C01-F42/产品规格要求更新时创建 `TemplateVersion`，但 `templates/types.go:5-18` 与 migration 3006 无版本状态，`store/templates/repository.go:317-420` 覆盖原行。需先冻结 TemplateVersion 持久模型，再改为追加版本语义。 |
| PM11 #237→#245 | C01-F45..F49 | **PASS（repository slice）** | owned paths、CRUD 输入输出、稳定 event、opaque payload 与当前 Issue 限定相符；3007 无编号/表冲突。PASS 不代表 Relay service、Draft 双端更新、deployment 或产品闭环完成。 |
| PM12 #247→#259 | C01-F50..F56 | **RED** | `CloudflareProvider.Payload` 明示含 token/zone（`certificates/types.go:5-12`），#247 将其原样存入 BLOB，#249 `ListProviders` 又原样返回（`store/cloudflare/repository.go:219-272`），不满足项目“凭据不泄露/安全存储”最低边界。须冻结密文存储和非敏感 list projection。另 7 个稳定 event 使用 `CLOUDFLARE_REPO_*`/`CERTIFICATE_REPO_*`，与 catalog 的 `CF_REPO_*`/`CERT_REPO_*` 不符，需精确更名并更新测试。 |

## Standards 与 Spec 双轴

- Standards：PM04 hard RED（受控关联与 Binding 边界）；PM12 hard RED（凭据最低边界）；
  PM17/PM15/PM11 的代码风格与 owned paths 无 hard finding。PM12 的 opaque
  token JSON 是 Primitive Obsession 判断项，但凭据泄露本身是 hard finding。
- Spec：PM04、PM17、PM15 为 RED；PM11 PASS；PM12 除 event contract finding 外，
  凭据行为由产品最低边界提升为 RED。
- 空 Filter 与同形 CRUD 是已冻结签名和现有 store 风格，不另作抽象化要求；未发现共享
  store core 或 `go.mod` 越界。

## Schema、共享 contract 与调用闭环

- migration ID 唯一且连续占用为：3001 clients、3002 drafts、3003 revisions、3004
  applied revision、3005 bindings、3006 templates、3007 relay、3008 DNS providers、
  3009 hostnames、3010 certificate profiles；跨链无重复 table/column ownership。
- 五条链都只提供领域 `Definitions()`。合成 final heads 后，生产入口
  `internal/controller/app/migrations.go` 仍只注册 credentials 2001 与 nodes 2002。
  因此正常 Controller 启动不会创建 3001–3010 表；repository tests 手工执行领域
  migrations，故全绿测试没有覆盖这条生产断链。
- 该共享文件必须由 PM00 单一落盘：一次性按 `Definitions()` 接入五域，并以真实
  `RunControllerMigrations` 验证 2001→3010、reopen idempotency 和表存在。五个 PM
  不应并发争改 composition root。
- 所有五链目前都只是 repository slice，没有 service/HTTP production caller；不得称为
  PM 完成、用户能力完成或数据闭环完成。

## 并行审核、返修与合并顺序

路径上五链可以并行审核；建议返修批次为：

1. Batch A：PM04、PM17、PM12 并行返修（路径互斥）。
2. Batch B：PM15 单独完成 TemplateVersion 裁决与返修；PM11 可保持 PASS，不必等待
   无关链的代码返修。
3. Batch C：PM00 单 writer 接 production migration composition；基于所有拟合入 schema
   做一次集成 smoke。

当前不建议成批合并 RED 链。PM11 可独立进入 Supervisor merge gate，但若目标是“合入即
可由 Controller 使用”，应与 Batch C 同一收口批次。每条链内部必须严格自底向上，并在每次
合并后把下一 PR base retarget 到最新 `main`：

- PM04：`195→199→203→205→207→217→219→221→223→225`
- PM17：`197→201→209→211→213→215`
- PM15：`227→229→231→233→235`
- PM11：`237→239→241→243→245`
- PM12：`247→249→251→253→255→257→259`

若 Supervisor 要求全局单序列并保持 migration 首次落地递增，可在各链返修通过后采用：
`195→197→201→209→211→213→215→199→203→205→207→217→219→221→223→225`
`→227→229→231→233→235→237→239→241→243→245→247→249→251→253→255→257→259`。

## Fresh 验证

在独立临时 worktree 从最新文档 main 依次 clean merge 五个 final head，无路径冲突；随后：

```bash
go test -count=1 ./...
go vet ./...
git diff --check origin/main...HEAD
```

均通过。最小复审命令：

```bash
go test -count=1 \
  ./internal/controller/store/clients ./migrations/controller/clients \
  ./internal/controller/store/drafts ./migrations/controller/drafts \
  ./internal/controller/store/templates ./migrations/controller/templates \
  ./internal/controller/store/relay ./migrations/controller/relay \
  ./internal/controller/store/cloudflare ./internal/controller/store/certificates \
  ./migrations/controller/certificates
git grep -n 'migrations.Definitions' -- internal/controller/app/migrations.go
```

第二条当前只显示 credentials/nodes，是 production migration 断链的直接证据。返修后还需
对 PM04 删除关联、PM17 Save/SetApplied、PM15 version append、PM12 secret projection 各保留
一个真实 SQLite 定向测试，不扩张无关矩阵。

## 真实 finding 与 Supervisor 处置

- PM04、PM17、PM15、PM12 不可按当前 head 吸收；上述产品/contract findings 保留在原
  PR/Issue，等待未来独立返修机会，但 Codex 主线不等待它们。
- PM00 production migration composition 尚未接入 3001–3010，因此任何一链都不能声明
  Controller 可运行闭环；这不授权把 composition 前置交给 Zcode。
- 非阻塞：PR stack/base 结构、跨链路径、migration 编号、当前编译/测试、PM11 repository
  slice。
- PM11 PASS 仅表示该 repository slice 可进入未来 Supervisor 吸收 gate；当前不因它通过就
  暂停 Codex 主线、补做其 composition 或启动依赖它的 consumer。
- Reviewer 不实现、不合并、不接管 Worker。按用户最新边界，Zcode 只做不在 critical path
  的 sidecar 杂活；现有 33 个 repository PR 是已返回 intake，不是未来任务模板。Supervisor
  把 findings 写回原 PR 后结束本轮审核，继续独立 Codex 主线，不启动 Zcode、不等待返修。
