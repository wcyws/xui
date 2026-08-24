# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本提醒只汇总
以下 Supervisor 专属 current 消费点，不替代对话索引、历史索引或 Role route：

- 用户裁决与工作原则：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical 与未决项：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 高层阶段、阻塞、下一步和最近观察：[`../core/STATUS.md`](../core/STATUS.md)；动态事实必须 fresh 查询

## 执行锁

- source、archive、旧 handoff 和旧状态都不是 live truth；只有具体冲突或追溯需要时才按索引精确读取。
- Supervisor 保持轻量，通过 PM 管理产品工作，不越级管理 Worker，不亲自实现、终验、返修或合并。
- 创建 Reviewer/PM 时必须显式提醒文档责任，并采用 `DELIVERY.md` 的启动提示清单；所有 Role 都负责
  自身文档，Supervisor 只负责全局一致性和闭环，不包办领域整理。
- 产品未决项不得猜测；会改变业务行为时直接向用户报告具体选择、影响和所需裁决。
- Zcode 只保留 `USER_REQUIREMENTS.md` 定义的条件式边界，不维护动态队列，不为并发造活。
- 主动检查上下文污染和职责漂移，尤其在与 Reviewer/PM 多轮通信后确认自己仍处于 Supervisor 边界；
  需要交接时可启动新 Supervisor，确认其接管后归档自己，或提供完整提示词由用户手动归档。
- 会话发生上下文压缩，或用户指出一次需求理解/关键术语漂移时，必须自动进入 Supervisor 交接流程；
  立即冻结新 Function 调度，等待已派 Role 返回并持久化 current，不得继续用主观判断拖延或等待用户提醒。
- 交接先保证仓库 current 正确、完整、可独立恢复，再创建继任者；提示只指向启动链、文档和 fresh 核验
  对象，不承载唯一职责、状态或下一步。继任者必须从 current 文档接管，不能依赖口头提示恢复动态结论。
- 除非需要用户产品决策或正式 Supervisor 交接，否则持续推进；中间状态说明不能代替执行或成为停点。

## 下一消费点

2026-08-24 继任 Supervisor 已从 `origin/main@e4e18279d5a8696dc8d97a66527aa4ba64656c49` 完成 fresh
接管，换届冻结已解除。Catalog Reviewer 已完成 Issue #761、PR #762，合入
`d69c03d5fb62e1b0db2f841a90451ce6bd0fd453` 后归档；当前无 Active Reviewer/Worker，正式 PM10 Session
已返回 catalog ownership blocker 并处于 idle，未创建 N03-F23/N03-F24 Issue、产品 branch 或 Worker。
下一步恢复现有 PM10 Session，串行交付同一 deep module 内的 N03-F23/N03-F24；之后按 fresh 依赖顺序
闭合 N08-F04、Controller policy/bundle、deployment/apply、identity/report seam，最后才启动 N05-F01。

2026-08-24 fresh Reviewer 已从 `origin/main@a8c4f6a919fcb076e004aa09cd22e38171294ee0`
重新走唯一启动链并核验 Git/GitHub/catalog/代码。N04-F06 已通过 Issue #734、产品 PR #739、
closeout PR #740 完整闭环；产品 merge `1083beb9786406b8e63a55d0717af282b7a62faf`，closeout/main
`c4541628d1eacc94b667371d900002ab0a284a62`，正式 PM08/Worker、branches 与 worktree 已收口。它提供真实
loopback Xray gRPC `QueryStats(ctx, pattern, reset)`，失败不返回 success-shaped stats，也不触碰 XUI 本地计量。
N03-F12 已通过 Issue #742、产品 PR #743、closeout PR #744 完整闭环；产品 merge
`ff8b7bda2ced85f7678f9170a7c4821665f0e9a2`，closeout/main
`52c0b5f918300e7bf0edf41e54d0cc06c4ddf0b5`，正式 PM10/Worker、branches 与 Worker worktree 已收口。
它提供真实 SQLite `CounterRepo.AddDelta(scope, delta)`。N05-F04 也已通过 Issue #746、产品 PR #747、
closeout PR #748 完整闭环；产品 merge `b647199092504ec06691835f81097ae32960bbdd`，closeout/main
`07dff0bab7922f20af331b423e9863db53c4cb7a`，正式 PM10/Worker、branches 与 Worker worktree 已收口。
Issue #759 / PR #760 已完成 persistent raw/boot 原子闭环；PM08 N04-F10 production provider 与 N05-F05
三种节点流量计量模式也已完成。N05-F01 仍缺 PM10 node-local TrafficPolicy store/provider、稳定
user→client identity seam 与最小 report DTO。active catalog 已分配 N03-F23 replace/store 和 N03-F24
`CurrentNodeUsageMode(ctx)`：N08-F04 decode/validate 后写入，N05-F01 首先读取；生产 policy 显式携带三值，
缺失/非法直接失败且不做 runtime fallback。两个新 Function 尚未实现。共享 `/work/xui` 只读核验为
`main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`、落后 fresh origin/main 89，未被修改。
Zcode 未启用。保守进度为 68/543 Functions（12.52%）、186/1602 points（11.61%）。

- PM10 N05-F02：Issue #716、产品 PR #717、closeout PR #718 已闭环；新增 pure
  `ParseXrayStatName(name)`，识别 user/inbound/outbound uplink/downlink，返回 typed scope/direction/id 与
  recognized bool，保留 identifier 内的 `>>>`，未知或畸形项 debug-ignore。产品 merge
  `32231e1b4690da3c9ec67814e84cfb8e49f1c7d1`，closeout/main
  `9c339a4b146277000b3a3b1f6ef6958b1903cc31`；tracking #715 保持 OPEN。该 leaf 尚未接入 N05-F01，
  不代表完整 traffic collector。
- PM10 N05-F03：Issue #722、唯一产品 PR #723 已闭环；新增 pure
  `ComputeDelta(lastRaw, currentRaw, bootChanged)`。正常递增返回差值；boot 改变或同 boot counter 意外回退
  返回 `currentRaw`，保留历史累计并计入清零后新增流量。产品/main merge
  `6c4161f9e2771a08e38f6f295b9e5eaf52f090ae`，fixed head `c02bcf5acf3fee987f8f09f82f81d3e6debad867`
  的 Standards/Spec 为 0/0；tracking #715 OPEN 且无 blocker。PM/Worker/branch/worktree 已收口。
- PM10 N05-F05：Issue #727、产品 PR #729、closeout PR #731 已闭环；新增两值 `NodeUsageMode`、
  `NodeUsageDeltas` 与 pure `ComputeNodeUsage`，只实现 inbound+outbound 和 outbound-only 两种本地 policy
  计量；用户后续明确还必须支持每 Node 的 `MAX(inbound, outbound)`，因此需要合同纠正。产品 merge
  `95764e6e8df9f462d3ffceace18c7ef04326082f`，closeout/main
  `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`；fixed-head Standards/Spec 0/0，tracking #715 OPEN。
  未接 N05-F01；PM/Worker、产品/closeout branch 和 Worker worktree 已收口。
- PM10 N03-F12：Issue #742、产品 PR #743、closeout PR #744 已闭环；新增真实
  `CounterRepo.AddDelta(scope, delta)`，以单条 SQLite upsert/returning 按复合 scope 原子创建或累加 totals/cycle，
  返回已提交 `TrafficCounter` 并保留 raw baselines/boot ID。accepted head
  `c1876bcfce99303cd4419503ea76ed322691d2d4` 的 Standards/Spec 为 0/0；tracking #715 OPEN，PM/Worker、
  Worker worktree 与产品/closeout branches 已收口，已由 N05-F04 消费。
- PM10 N05-F04：Issue #746、产品 PR #747、closeout PR #748 已闭环；新增 thin
  `CounterService.ApplyCounterDelta`，直接转发 exact scope/delta 到 N03-F12 并返回 committed counter，
  保留 provider error identity/cause。accepted head `8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc` 的
  Standards/Spec 为 0/0；tracking #715 OPEN，PM/Worker、Worker worktree 与产品/closeout branches 已收口。

- PM07 Bundle correction（不计 Function）：Issue #689、产品 PR #690、closeout PR #691 已闭环；Bundle
  manifest 已改为 `CoreType/CoreVersion`（wire `core_type/core_version`），通用 API 为 `KindCoreConfig`、
  `MediaTypeCoreConfig`、`Bundle.CoreConfig()`，Xray-named API 已删除且无 alias。closeout merge
  `8b245f25e285f819ab8720701f57498eeac56aa5`。
- PM08 N04-F05：Issue #692、产品 PR #693、closeout PR #694 已闭环；新增 Xray systemd/process
  `GetRuntimeStatus`。closeout merge `fb0c70c434483035e24522fccd6d8d5f8008e038`。
- PM08 N04-F03：Issue #695、产品 PR #696、closeout PR #697 已闭环；新增固定 `xray.service` 的
  `StopActive`。closeout merge `b5ced4c6df08026e4bfd51a284864116fb640baa`。
- PM08 N04-F04：Issue #698、产品 PR #699、closeout PR #700 已闭环；新增 `RestartActive` 并复用状态读取。
  closeout merge `b17be6afb056efb116b687ba043aa8b1a2bfb334`。
- PM08 N04-F11：Issue #701、产品 PR #702、closeout PR #703 已闭环；新增只读
  `ReadRecentLogs(ctx, lines)`，精确执行 `journalctl -u xray.service -n {lines} --no-pager`。产品 merge
  `424ce04043a992ddfd89f4656e1ea1e5a0ff9a8a`，closeout merge `598bfd8f4235d27b1768a1d5943fb7dd66494643`。
- PM01 N02-F03：Issue #707、产品 PR #708、closeout PR #709 已闭环；accepted head
  `8d2c812e3d5725e74f4ecf35f98fdd334f964c1e`，product merge
  `067bbf8dc79059a9870de8dbf2f314bde80ed6a8`，closeout/main
  `c8acc103eb421a5a4d7abc496fb7ec16b037fdfe`。tracking #21 保持 OPEN。
- PM08 N04-F10：Issue #711、产品 PR #712、closeout PR #713 已闭环；产品 merge
  `ba79692402de28ecf0452212ca772cb0193cf7ab`，closeout/main
  `9ada45c705da73cd8b9cd4b9b410f9062750d90a`。tracking #41 保持 OPEN。

上一轮四个 N04 Function 均已完成 PM fixed-head review、测试和生命周期回收；tracking #41 保持 OPEN。
N04-F02 `StartSlot` 仍缺真实 CoreSlot/systemd environment/symlink 合同，不得从现有 stop/restart/status API
反推。N01-F01/F03/F05/F06、N02 serve loop/用户可达 IPC、N08-F03 staging、compiler、runtime 编排、
scheduler、stats、user mutation 和 sing-box adapter 仍未整体完成。实际代码仍没有 `cmd/xnode-agent`；
N01-F01 已 fresh 确认为 blocked：N01-F03 及其 N05-F01/N06-F01/N09-F04/N12-F06 providers 尚未实现；
N04-F10、N04-F06、N05-F02、N05-F03、N05-F05、N03-F10、N03-F12/N05-F04 已完成；N05-F01 的
N03-F23/N03-F24 与 user→client/report prerequisites 尚未实现，不能声明直接 provider 已闭合。后续 Supervisor
必须 fresh 核验 catalog、Issue/PR 和代码后，再按依赖顺序调度 PM10。
