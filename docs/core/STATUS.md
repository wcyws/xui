# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-24
- GitHub：`wcyws/xui`
- 当前产品阶段：runnable Controller、HTTP/HTTPS lifecycle、compile-time embedded SPA 与 retained
  production binary 已完成真实 smoke；Node IPC、Xray compiler/runtime、polling/NodeSnapshot、deployment、
  流量/配额及 Node 自治主链仍未整体闭环。

## 当前工作锁

2026-08-24 继任 Supervisor 已从 `origin/main@e4e18279d5a8696dc8d97a66527aa4ba64656c49` 完成 fresh
接管，换届冻结已解除。Issue #761 / PR #762 已把 TrafficPolicy provider catalog 集成合入
`main@d69c03d5fb62e1b0db2f841a90451ce6bd0fd453`；Reviewer 已归档。当前无 Active Reviewer/Worker；正式
PM10 Session 已返回 catalog ownership blocker 后 idle，未创建 N03-F23/N03-F24 Issue、产品 branch 或
Worker。下一步恢复该 PM10 Session，串行交付同一 deep module 内的 N03-F23/N03-F24，再按 fresh 依赖闭合
后续 consumer；不得提前启动 N05-F01。

XUI 明确没有商业计费、余额、订单、价格、套餐或支付功能；三种 mode 仅是节点流量用量的统计/计量口径。
不得再用“计费功能”描述或扩大这一能力。

2026-08-24 fresh Reviewer 已在独立 worktree 从 `origin/main@a8c4f6a919fcb076e004aa09cd22e38171294ee0`
核验 Git/GitHub/catalog/代码。Issue #759 / PR #760 已闭环 N03-F12/N05-F04 raw+boot 原子写回，PM08
N04-F10 production provider 与 N05-F05 三种节点流量计量模式也已完成；当前真实产品代码仍没有 node-local
TrafficPolicy store/provider、稳定 user→client identity seam 与最小 report DTO，因此不得启动或宣称 N05-F01。

active catalog 现将 PM10-owned shared `TrafficPolicyDocument`/`NodeUsageMode` 和 singleton current-policy
lifecycle 收敛为 N03-F23 replace/store 与 N03-F24 `CurrentNodeUsageMode(ctx)` 两个 repository Function。
N08-F04 必须 decode/validate 后调用 N03-F23；N05-F01 必须首先调用 N03-F24。生产 policy 显式携带有效
三值；缺失/非法直接失败且不做 Agent runtime fallback。上述两个 Function 仅完成 catalog/contract 分配，
尚未实现。未经用户明确要求仍不得读取、恢复或管理 Zcode。

本次交接以仓库 current 文档为主载体：职责、状态、阻塞、依赖和下一步必须能从 current 与 fresh 事实
独立恢复；启动提示只作入口和核验对象路由，不作为唯一事实来源。

任何旧状态、task ID、commit、Issue、PR、Role 或队列记录都只是历史证据。产品行为和优先级服从用户
最新裁决；代码、Git、GitHub、Role 等客观运行状态必须在执行前 fresh 查询，旧快照与 fresh 客观事实
冲突时修正旧快照，不得反向覆盖用户产品裁决。

## 当前 blocker 与下一步

1. N04-F06 已通过 Issue #734、产品 PR #739 和 closeout PR #740 完整闭环；产品 merge
   `1083beb9786406b8e63a55d0717af282b7a62faf`，closeout/main
   `c4541628d1eacc94b667371d900002ab0a284a62`。正式 PM08/Worker 已归档，产品/closeout branches 与
   Worker worktree 已回收。shared `/work/xui` 保持 clean
   `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后 fresh `origin/main`；Supervisor 未修改共享
   checkout，精确远端 SHA 和距离必须在消费时重新查询。
2. 用户已冻结 Agent 与 Core 边界：官方 Core 二进制直接复用，XUI 只做外围；Agent 配置为必需的
   `/etc/xui/agent/config.json` 严格 JSON，`core.type=xray` 与 loopback `core.api_address` 必填且无默认端口。
   P0 只实现 Xray，公共合同 core-neutral，并保留未来 sing-box 的最小 adapter seam。Bundle core-neutral
   correction 与 N01-F02 均已闭环。
3. N04-F03/F04/F05/F10/F11 已完成固定 `xray.service` 的 stop/restart/status/boot-id/log leaves；N04-F02 `StartSlot`
   仍缺真实 CoreSlot/systemd environment/symlink 合同，不得猜测或把单个叶子升级为完整 runtime 编排。
4. N01-F02/F04、N02-F02/F03/F04/F06/F07 已闭环；N02-F03 只完成一个 accepted connection 的 unary
   NDJSON command dispatch，不包含 accept/serve loop、startup composition、CLI 或用户可达 IPC。
5. N01-F01 仍 blocked：N01-F03 及其 N05-F01/N06-F01/N09-F04/N12-F06 providers 尚未实现。N05-F01
   的 N03-F10 baseline read、N03-F12/N05-F04 raw+boot 原子写回、PM08 N04-F10 production provider 与
   N05-F05 三模式计算已完成；仍需实现 N03-F23/N03-F24 node-local policy store/provider，并固化
   Client ID→Xray user email 与最小 report DTO。产品语义已明确，无用户裁决 blocker。

## 已完成能力

- Controller 已具备真实 SQLite core、migration/transaction 基础、Node/Credential repository 与 HTTP 领域
  能力，以及 concrete HTTP server/router 和 Dashboard read route/consumer；production mock 已移除。
- concrete server 已证明真实 listener/SPA 可用，Dashboard provider 缺失时诚实返回 unavailable，而不是伪造
  成功状态。
- `cmd/xpanel-controller` 已闭合 config/key/TLS/embed preflight、DB/migrations、Controller/router、真实
  HTTP/HTTPS listeners、signal cancellation 与 caller-owned DB close；PM16 production build 产出的 retained
  binary 已在移除外置 `web/dist` 后完成 SPA `200`、Dashboard `503 UNAVAILABLE`、未知路由 `404` 与
  `SIGTERM` 退出 `0` 的真实 smoke。
- Node 已具备 state DB/meta、初始化写入 `node.id`、Bundle inspect/target validation 等基础叶子；
  `ListenUnixSocket`、command registry/version/panic leaves、N01-F04 AgentHealth provider、N02-F07 handler 与
  N02-F03 单连接 unary dispatch 已完成，但不代表 N01 lifecycle、accept/serve loop、startup composition 或
  用户可达 IPC 完成。
- PM10 N05-F02 已提供 pure `ParseXrayStatName`：识别 Xray user/inbound/outbound 的 uplink/downlink traffic
  名称，返回 typed scope/direction/id 与 recognized bool，保留 identifier 内的 `>>>`；未知或畸形名称只做
  debug-ignore。该 leaf 尚未接入 N05-F01，不代表完整 traffic collector。
- PM10 N05-F03 已提供 pure `ComputeDelta(lastRaw, currentRaw, bootChanged)`：正常递增返回差值；Xray boot
  改变或同 boot 原始 counter 意外回退时返回 `currentRaw`，保留既有历史累计并计入清零后新增流量；用户
  主动 cycle reset 仍是独立流程。该 leaf 尚未接入 N05-F01/N05-F04，不代表完整 traffic collector。
- PM10 N05-F05 已通过 Issue #752 / PR #756 合入
  `57813c539946bb7922dd91a783c1e65ef4b408fe`，提供三值 `NodeUsageMode`、`NodeUsageDeltas` 与 pure
  `ComputeNodeUsage`，支持 `MAX(inbound, outbound)`、`SUM(inbound, outbound)` 与仅 outbound。它无 callee、
  尚未接入 N05-F01，不代表完整 traffic collector。
- PM08 N04-F06 已提供真实 `StatsProvider.QueryStats(ctx, pattern, reset)`：通过 loopback Xray gRPC Stats API
  原样转发 pattern/reset，映射 `[]RawStat{Name, Value}`；失败返回 nil stats 并保留 cause/context，不读取、
  修改或清空 XUI 本地计量。该 provider 尚未接入 N05-F01，不代表完整 traffic collector。
- PM10 N03-F12 已提供真实 `CounterRepo.AddDelta(scope, delta)`：单条 SQLite
  `INSERT ... ON CONFLICT ... DO UPDATE ... RETURNING` 按复合 scope 原子创建/累加 uplink/downlink totals 与
  cycle usage，返回已提交 `TrafficCounter` 并保留 raw baselines/boot ID。该 repository 只解除 N05-F04 的
  provider 依赖，现已由 N05-F04 thin service 消费，但尚未接入 N05-F01。
- PM10 N05-F04 已提供 `NewCounterService(repo)` 与 `ApplyCounterDelta(scope, delta)`：薄层直接把 exact
  `TrafficScope`/`TrafficDelta` 交给 N03-F12 `CounterRepo.AddDelta` 并返回 committed `TrafficCounter`，
  保留 provider DomainError identity/cause，不新增 wrapper、log、retry、config 或额外 validation。
- 文档已建立唯一入口、Role 路由、current/history 分层、所有 Role 文档责任和按需读取原则。

## 截至 2026-08-24 的最近观察

- N05-F05 三模式 correction 已通过 Issue #752 / PR #756 合入
  `57813c539946bb7922dd91a783c1e65ef4b408fe`；N03-F10 已通过 Issue #757 / PR #758 合入
  `e1b9588de93ce26d446d5388b2edc7b2056e164c`；raw/boot 原子写回 correction 已通过 Issue #759 / PR #760
  合入 `a8c4f6a919fcb076e004aa09cd22e38171294ee0`。对应 Worker、branch 与 worktree 均已回收。
- TrafficPolicy catalog 集成已通过 Issue #761 / PR #762 合入
  `d69c03d5fb62e1b0db2f841a90451ce6bd0fd453`：新增 N03-F23/N03-F24 各 2 points，active catalog 为
  543 Functions / 1602 points / 649 call edges；fixed-head Standards/Spec 均 0 findings。该 PR 只分配合同，
  两个 Function 均尚未实现。
- N05-F02 已通过 Issue #716、产品 PR #717 和 closeout PR #718 闭环；产品 merge
  `32231e1b4690da3c9ec67814e84cfb8e49f1c7d1`，closeout/main
  `9c339a4b146277000b3a3b1f6ef6958b1903cc31`。fixed head `760fc77b7e819af9078490f2e9bd13451a535361`
  的 Standards/Spec 均为 0 findings，merged-main focused test、package vet、gofmt 与 diff check 通过。
  tracking #715 保持 OPEN；正式 PM10/Worker、产品/closeout branches 与 Worker worktree 已收口。
- N05-F03 已通过 Issue #722 / PR #723 合入 `main@6c4161f9e2771a08e38f6f295b9e5eaf52f090ae`；稳定
  implementation commit `58f4d6ab2a178a22259f7dceaf52b49d0ebce3c5`，fixed head
  `c02bcf5acf3fee987f8f09f82f81d3e6debad867` 的 Standards/Spec 均为 0 findings。merged-main focused test、
  package vet、gofmt 与 diff check 通过；全仓只复现既有 root permission-probe baseline failure。tracking #715
  保持 OPEN 且无 blocker；正式 PM10/Worker、唯一产品 branch 与 Worker worktree 已收口，未启动下一 Function。
- N05-F05 已通过 Issue #727 / PR #729 合入 `main@95764e6e8df9f462d3ffceace18c7ef04326082f`；accepted
  head `c098d564333e09c2d4da25803ac6d03817c8319a` 的 Standards/Spec 均为 0 findings，focused test、vet、
  gofmt 与 diff/path check 通过。closeout PR #731 合入 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`；
  Issue #727 CLOSED，tracking #715 OPEN，正式 PM10/Worker 和产品生命周期已收口。
- N04-F06 已通过 Issue #734 / PR #739 合入 `1083beb9786406b8e63a55d0717af282b7a62faf`；accepted
  product head `6386ce2a7619efbff6fad37d87e583d50207a20c` 的 Standards 为 0 hard/0 smell、Spec 为 0 blocker。
  closeout PR #740 合入 `c4541628d1eacc94b667371d900002ab0a284a62`；tracking #41 OPEN，正式 PM08/Worker、
  worktree 与产品/closeout branches 已收口。全量测试仅复现既有 N02-F01 root permission-probe failure。
- N03-F12 已通过 Issue #742 / PR #743 合入 `ff8b7bda2ced85f7678f9170a7c4821665f0e9a2`；accepted
  product head `c1876bcfce99303cd4419503ea76ed322691d2d4` 的 Standards 为 0 hard/0 smell、Spec 为 0。
  closeout PR #744 合入 `52c0b5f918300e7bf0edf41e54d0cc06c4ddf0b5`；tracking #715 OPEN，正式 PM10/Worker、
  Worker worktree 与产品/closeout branches 已收口。全量测试仅复现既有 root permission-probe failure。
- N05-F04 已通过 Issue #746 / PR #747 合入 `b647199092504ec06691835f81097ae32960bbdd`；accepted
  product head `8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc` 的 Standards 为 0 hard/0 smell、Spec 为 0。
  closeout PR #748 合入 `07dff0bab7922f20af331b423e9863db53c4cb7a`；tracking #715 OPEN，正式 PM10/Worker、
  Worker worktree 与产品/closeout branches 已收口。全量测试仅复现既有 root permission-probe failure。
- GitHub tracking #7、#21、#41、#715 保持 OPEN；fresh 非 Zcode 产品 PR 为空。实际代码仍没有 `cmd/xnode-agent`；
  N02-F03 已形成单连接 unary dispatch，但尚无 accept/serve loop、startup composition 或用户可达 IPC，
  不得误判为完整 Agent runtime。

- Core/Agent spec PR #683 已合并为 `3ce06d858bd9230ddcad10d63f9bb38917d86d65`；本轮产品与 PM closeout
  已核验基线为 `598bfd8f4235d27b1768a1d5943fb7dd66494643`。PR #657 已合并为
  `30c8bf4934848e264953566c880442f9d7a9fc2a`，Issue #656 已关闭，PM00 consumer closeout PR #658 已合并。
  PR #659 已关闭且未合并，不得恢复。
- 产品进度继续使用保守口径：68/543 Functions（12.52%）、186/1602 points（11.61%）；合同、纠错、文档、
  build helper 与 bounded slice 不重复计数，C29-F01/C29-F10 仍不算完整 Function。
- N02-F02 已通过 Issue #661 / PR #663 合入 `main@69334d48e173bb0e08eb25a438fba2296b7af440`；
  PM fixed-head 验收与 merged-main focused test 通过，Worker/产品分支/worktree 和 PM Session 已收口。
- N02-F04 已通过 Issue #665 / PR #666 合入 `75b7d739be7b258fd7f0d83f667666514cac0de6`，PM closeout
  PR #667 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main affected test 通过，Worker/产品分支/
  worktree 和 PM Session 已收口。
- N02-F06 已通过 Issue #669 / PR #670 合入 `5aed6467e047d83dbad4c808d7ab975049098f15`，PM closeout
  PR #671 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main focused test 通过，Worker/产品分支/
  worktree 和 PM Session 已收口。
- N01-F04 已通过 Issue #673 / PR #674 合入 `3fd6f3dcf9e37ab7ffc59223032f9470bcb5e875`，PM closeout
  PR #675 合入当前 main；最终 fixed-head Standards/Spec 0/0 与 merged-main focused/race/full tests 通过，
  Worker/产品分支/worktree 和 PM Session 已收口。
- N02-F07 已通过 Issue #677 / PR #678 合入 `ead4967999aabede16ae13c9d16c056aa51f6f79`，PM closeout
  PR #679 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main tests 通过，Worker/产品分支/worktree
  和 PM Session 已收口。
- N01-F02 已通过 Issue #684 / PR #686 合入 `53370ec3c92ff9c7f2bf1349fa233c26cbf9697e`，PM closeout
  PR #687 合入当前 main。它实现 required strict Agent JSON、冻结 defaults/required Core API 与稳定错误，
  同时完成 AgentHealth core-neutral 合同纠正；accepted-head 与 merged-main tests/review 全通过，Worker、
  产品/closeout branches、Worker worktree 和 Role Session 已收口。未实现 N01-F01/F03/F05/F06 或用户可达 IPC。
- N02-F03 已通过 Issue #707 / PR #708 合入 `067bbf8dc79059a9870de8dbf2f314bde80ed6a8`，closeout
  PR #709 合入当前 main。accepted head `8d2c812e3d5725e74f4ecf35f98fdd334f964c1e` 的 Standards/Spec
  终验均为 0 findings；focused、race ×10、affected vet 与格式检查通过。全仓仅有 baseline 同样复现的
  N02-F01 root permission probe 既有失败。PM/Worker、worktree 与产品/closeout branches 均已收口。
- 最近文档整理已收口入口、索引、返回链、Role 文档 ownership 与启动提醒，交付见 PR #635。具体
  PM/Worker/Function 文件不属于本轮审核范围。上述观察不是 live 状态替代品，开始后续工作前必须 fresh 验证。
- 2026-08-23 最终交接 checkpoint：N01-F02 accepted head
  `819bd84d4e533d88962ea899038d3ab51a5042ea`，产品 merge `53370ec3c92ff9c7f2bf1349fa233c26cbf9697e`，
  closeout merge/main `2137cce51d2dccbe3180e30cc4778b773ed196a7`。Issue #684 CLOSED，tracking #21
  保持 OPEN；PM01 与 Worker 均已归档，Worker worktree 以及 local/remote 产品/closeout branches 已回收；
  PM app-owned worktree 保持 clean detached，不由 Supervisor 手工删除。
- PM07 Bundle core-neutral correction 已通过 Issue #689 / PR #690 合入
  `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e`，closeout PR #691 合入
  `8b245f25e285f819ab8720701f57498eeac56aa5`；不计 Function，未实现 compiler/runtime/sing-box。
- PM08 N04-F05/F03/F04/F11 已依次通过 Issue #692/#695/#698/#701 与产品 PR #693/#696/#699/#702
  完成；对应 closeout PR #694/#697/#700/#703 均已合并。当前 Xray runtime leaf 提供真实 systemd/process
  status、stop、restart 与只读 journal logs；不包含 StartSlot、deployment、Agent wiring、stats 或 user mutation。
  全部 PM/Worker Session、Worker worktree 和产品/closeout branch 已回收，tracking #41 保持 OPEN。
- PM08 N04-F10 已通过 Issue #711 / PR #712 合入 `ba79692402de28ecf0452212ca772cb0193cf7ab`，
  closeout PR #713 合入当前 main。`GetXrayBootID(pid, starttime)` 返回稳定 `pid:starttime` identity，供未来
  N05-F01 防止 Xray 重启后的 delta 错算；未实现 QueryStats、traffic 或完整 runtime。终验 0/0，PM/Worker
  与产品/closeout lifecycle 均已收口，tracking #41 保持 OPEN。

## 状态维护规则

本文件只保存产品阶段、current blocker/下一步、已完成能力和带明确日期的最近观察，不记录上一任 task ID、
动态 Role 清单、临时 branch/worktree 或待查询的 PR 状态。文件级历史清单唯一维护在
[`../archive/README.md`](../archive/README.md)；历史重新相关时按索引精确读取，再用 fresh 事实校验。
