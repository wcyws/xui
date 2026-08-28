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

- 正式 Supervisor Session `01a041e7-c3f0-76e2-88d2-e5f8a154ac83` 已完成 fresh 接管；前任 Supervisor
  `01a03e3b-d7f1-7b53-9b10-a031dd5aaedc` 已归档。当前无 Active Reviewer、PM 或 Worker。
- N03-F06、N03-F02 production migration composition、N07-F01、N02-F10 与 N10-F03 已顺序闭环。N02-F10 已把
  `slot.list` handler 接入既有 N02-F03 registry/`HandleCommand` wire；完整 Issue/PR/SHA、Role 与验证证据见
  `STATUS.md` 后再 fresh 核验。该能力不代表 Node IPC accept/serve loop 或 startup composition 已完成。
- N10-F03 已提供 typed `SlotSnapshotCollector`，直接且恰一次消费 N07-F01，并原样返回既有 SlotPair/error；
  N10-F06 与其他 telemetry collectors 仍未实现。
- N05-F01 canonical Reviewer PR #810 已合入 `main@f6329eca8c6ab5585f1d3b65b38ff5e350c79bad`，Reviewer
  已归档。N05-F01 仍 blocked：必须先完成 PM04 typed identity view、完整 collection policy apply/read 与
  N03-F12/N05-F04 independent cycle delta correction；active catalog 现为 650 edges。
- 用户已把本轮“只给交接提示词”明确覆盖为自动交接。当前冻结新产品调度；自动创建新的正式 Supervisor，
  待其 fresh 接管后本 Session 才归档。继任者接管后的第一条产品链是新建正式 PM10/唯一 Worker，先做
  N03-F12/N05-F04 independent cycle delta correction；不得直接启动 N05-F01。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 未启用。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报不代替执行；换届与文档整理使用各自 canonical，不在本文件维护第二套规则。
