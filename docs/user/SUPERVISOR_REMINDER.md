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

- 正式 Supervisor Session `01a03e3b-d7f1-7b53-9b10-a031dd5aaedc` 已完成 fresh 接管，前任已归档；当前
  无 Active Reviewer、PM 或 Worker。N03-F06 lifecycle 已完整闭环，具体 GitHub、SHA、Role 与验证证据见
  `STATUS.md` 后再 fresh 核验。
- 唯一当前消费 blocker 是 PM01-owned N03-F02 production composition 尚未显式消费 PM08 slot Definitions；
  composition 合入前不得声称 N07-F01 或 callers 可用。下一步新建 PM01/唯一 Worker 完成该最小闭环，不
  恢复旧 PM/Worker。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 未启用。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报不代替执行；换届与文档整理使用各自 canonical，不在本文件维护第二套规则。
