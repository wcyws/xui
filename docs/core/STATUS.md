# XUI 当前状态

更新时间：2026-09-13。以下是 Supervisor 最近核对的高层事实；Git/GitHub/Role 和代码状态使用前仍须 fresh 查询。

## 当前任务与角色

- Supervisor：`01a098b7-7cf0-7c71-a06c-d12f867b6f29`，assigned `afd7/xui`，capi 自身环境。实际 Astra medium、完全访问、approval never 已核验。前任 `01a09821-6930-72f2-a5d8-9f81ae36058a` 已归档，共享 `/work/xui` 保留。
- 单运行状态迁移 PM08 `01a098c6-64a8-7bb0-8271-9c35d129b354` 已返回最终短证据包、completed/idle 并归档，干净 e08c 工作区已回收。Worker 由 PM 完成归档、回收，无待返回的上轮 PM。
- 新 PM08 `01a098df-4146-7210-92b1-d3ea9f00f187` 已正式 active，执行 [#1185](https://github.com/wcyws/xui/issues/1185) / N04-F02 真实启动原语；assigned `ea70/xui`，真实 Astra medium、完全访问、approval never、当前用户环境及 Go1.27.1 已核验。Supervisor 仅核对高层生命周期，PM 管理 Worker、独立验收及合并。

- PM01 `01a098e2-68dd-78e2-adcd-7c539adbca80` 已返回最终证据，completed/idle、归档，干净327c工作区已回收。[#1194](https://github.com/wcyws/xui/pull/1194) 已合并 `dfdac1a7092ad7753c5e8b229df9a089e27b5486`，#1188 CLOSED，Worker/分支/临时工作区已收口。N00-F03真实service绑定与reload provider已交PM08；共享catalog写权交回PM08，#1185继续原链。

## 已交付能力

- [PR #1184](https://github.com/wcyws/xui/pull/1184) 已合并，merge `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，#1182 CLOSED。N03-F07/F08、N07-F01、N02-F10、N10-F03 已迁移为单运行状态持久化及可调用的 IPC/PM09 读取链。
- v6 前向事务保留唯一 active 元数据为未核实来源，删除旧槽表/索引/非 active 元数据；v1-v5 历史迁移和公共 runner 保持原样。旧 Slot Go API/slot.list 已替换，无兼容别名。其他 state、计数/raw baseline、配置/二进制文件、当前服务及失败恢复能力保留。
- PM 独立 Go1.27.1 六包验证、最后 repository 清理复验、gofmt/diff-check 通过；新库/旧 v4-v5 库升级→repo→service→真实 registry/handler 与同 service collector、重开一致、未核实不变成功、其他数据保留/回滚、失败不推进标识和元数据均有证据。验收树与合并树相同。具体路径、Reference 和测试见 [PM08 任务](../pm/PM08/workers/running-state-1182.md)、PM08 README/#41、PM09 #805、PM01 #21。Supervisor 未代替 PM 逐行终验。
- Bundle v2、N08-F02/直接消费者 [#1172](https://github.com/wcyws/xui/pull/1172)，候选检查 [#1174](https://github.com/wcyws/xui/pull/1174)，Bundle 检查 [#1176](https://github.com/wcyws/xui/pull/1176) 已合并；先前 PM/Worker/任务分支与干净工作区均已收口。检查链不代表完整 Apply。
- 文档集成/阶段审查/继任与最新批准见 #1168、#1170、#1178、#1180、[#1183](https://github.com/wcyws/xui/pull/1183)；原文及相关审查按 archive 索引定位，不恢复旧任务。

## 下一步与真实边界

PM08 已精读官方 Xray-install/Xray-core，确认缺少 binary/config→xray.service 的生产绑定 provider。PM01 #1188 先提供 N00-F03 最小绑定与 daemon-reload，PM08 #1185 随后消费并启动、核对真实状态。双方直接对齐接口、单文件配置语义与实际 drop-in/confdir 影响；不引入下载、Core配置生成或空provider。N04-F02不能忽略配置输入、仅执行systemctl start后因nil报成功；绑定成功也不表示服务已启动。

完整 Apply、真实运行确认 writer、PM10 资格/限制执行、生产 Agent composition 与中心 polling/Dashboard 仍未由本片交付。配置文件/服务命令成功、policy 存储和 unknown 回执都不能冒充完整运行与限制成功。

用户[已批准](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)本片旧 A/B API/数据迁移；这些已交付，不重问、不重复实现。失败恢复、整个数据库和物理旧文件删除不在批准内。实现细节先仔细审核参考源码，结合 XUI 自主选择；重大冲突才问用户。Zcode 未启用。

## 共享工作区保全

共享 `/work/xui` 的本地 main 仍为旧 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，不是产品最新基线；禁止 reset/clean/checkout/merge/rebase 覆盖原 main/index 和已有成果。保留 `/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`，以及 root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828`。其他历史 worktree/Zcode 队列不恢复、不清理。

当前用户 Go 位于 `/home/capi/.local/go1.27.1`，使用前自行核验。各正式 Role 只在自己的 assigned worktree 工作；临时直接消费者授权不改变永久 ownership。

## Supervisor 上下文交接准备

当前 Supervisor 经接管、删除裁决、迁移交付及多轮跨 PM 通信后，识别旧状态与授权边界混用风险，已冻结新增 Function，协调 [#1192](https://github.com/wcyws/xui/issues/1192)。PM01 #1188已返回，目前只待PM08 #1185返回最终短证据；允许两条已派链自然实现、验收、合并与收口，不催促或强停。PM08 在 provider 合并后创建原任务 Worker 属于原链继续。

只有冻结时的两 PM 全部返回后才 fresh 持久化并正式移交；这不是因单轮 Function 完成停止项目。继任者按唯一启动链继续推进，保留用户已批准删除与参考源码优先规则，不重复索取常规调度授权。

已发现并交接原 #1184 的单项测试回归：PM10 `internal/node/state/trafficpolicy/repository_test.go` 的 v3→current 升级测试仍期待版本5；PM01已在97a47e5c单跑复现实际6。当前PM08原链获仅该测试版本断言的文件级修正例外，保留policy断言、单跑验证并通知#715；不改业务、不新增Function。待其返回修复证据。

PM01独立install/cmd/xnode包、systemd255特殊路径verify、无shell环境清理、错误cause与覆盖拒绝验证通过；验收树与merge相同。没有启动真实systemd/Xray，不作实际运行成功声明；精确证据见PM01 workers/n00-f03-xray-service-1188.md。

PM08独立验收发现测试import cycle：install内部bootstrap_test→deploy→xray→真实install provider，生产代码无环。Supervisor已授予原#1185同一Worker两个测试路径例外：bootstrap_test.go与新bootstrap_contract_test.go，仅将现有跨包validator证明移到install_test外部包，保留全部内部identity/replay/fail-forward与等价真实消费验证，不改PM01产品；由PM08通知#21并验证。仍不新增Function。
