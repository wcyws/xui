# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本文件只提供
当前消费提示，不复制产品合同、交接流程或历史流水账：

- 稳定用户要求：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 当前状态、阻塞和下一步：[`../core/STATUS.md`](../core/STATUS.md)
- Supervisor 职责与换届：[`../routes/SUPERVISOR.md`](../routes/SUPERVISOR.md)
- 所有 Role 的文档整理与生命周期：[`../core/DELIVERY.md`](../core/DELIVERY.md)
- GitHub lifecycle：[`../core/GITHUB.md`](../core/GITHUB.md)

## 当前消费点

- 正式 Supervisor Session `01a045e9-a38d-7982-8ec4-b2a0f80c49ef` 已在 root saved project/host 的系统分配
  worktree `/root/.codex/worktrees/de35/xui` 完成 fresh 接管；前任 Supervisor
  `01a041e7-c3f0-76e2-88d2-e5f8a154ac83` 已归档。本 Session 已触发正式换届并冻结新增调度；current
  持久化完成后自动创建继任 Supervisor。当前无 Active Reviewer、PM 或 Worker。
- N03-F06、N03-F02 production migration composition、N07-F01、N02-F10 与 N10-F03 已顺序闭环。N02-F10 已把
  `slot.list` handler 接入既有 N02-F03 registry/`HandleCommand` wire；完整 Issue/PR/SHA、Role 与验证证据见
  `STATUS.md` 后再 fresh 核验。该能力不代表 Node IPC accept/serve loop 或 startup composition 已完成。
- N10-F03 已提供 typed `SlotSnapshotCollector`，直接且恰一次消费 N07-F01，并原样返回既有 SlotPair/error；
  N10-F06 与其他 telemetry collectors 仍未实现。
- N05-F01 canonical Reviewer PR #810 已合入 `main@f6329eca8c6ab5585f1d3b65b38ff5e350c79bad`，Reviewer
  已归档。N05-F01 仍 blocked：必须先完成 PM04 typed identity view、compiler-applied maps 与完整 collection
  policy apply/read；active catalog 现为 650 edges。
- 自动交接后的第一条产品链已闭环：PM10 Session `01a045ee-a92a-7c11-a7a5-31406f58af3d` 与唯一 Worker
  `01a045f3-94a7-7ff3-b30f-81ff97eaac5d` 均已归档；N03-F12/N05-F04 independent cycle delta correction
  通过 Issue #813 / PR #814 合入，merge `688aa00b5f89ec8fd580e754c15597e186676929`，durable closeout/current
  `06df7563f8009f6632c6a4058dc573d7f81cd32b`。N05-F01 未启动，仍等待 PM04 identity、compiler-applied maps
  与完整 collection-policy apply/read；不得把本 correction 误写为 collector 已解锁。
- PM01 N03-F02 production composition 已闭环到 `main@70cfc9a…`；PM10 N03-F23/N03-F24 full-policy
  correction 已通过 #820/#821/#822 闭环到 durable `main@9c51c7b…`，其 PM/Worker 均已归档。fresh
  `go test ./...` 显示 PM08 N08-F04 mode-only fixture、PM01 core migration v4 assertions、PM09 metrics v4
  assertion 尚未消费 v5；继任者接管后立即先派 PM08 full-policy apply correction，再按 ownership 收敛
  PM01/PM09 assertions，不等待用户发送“继续”，也不得顺带启动 N05-F01/C23-F09。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 未启用。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报、接管确认或单个 PM/Function 完成都不代替持续执行；新 Supervisor 确认接管后立即自动续跑，
  只在重大产品裁决、真实故障/blocker 或正式换届时暂停。换届与文档整理使用各自 canonical，不在本文件
  维护第二套流程。
