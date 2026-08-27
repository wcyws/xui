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

- 正式 Supervisor Session `01a03e3b-d7f1-7b53-9b10-a031dd5aaedc` 已完成 fresh 接管，前任已归档。N03-F06、
  N03-F02 slot migration composition correction 与 N07-F01 均已完整闭环；对应 PM/Worker 已归档，当前无
  Active Reviewer、PM 或 Worker。具体 GitHub、SHA、Role 与验证证据见 `STATUS.md` 后再 fresh 核验。
- 本 Supervisor 会话已发生上下文压缩，正式换届条件已经满足；当前冻结所有新调度。没有在途 PM/Worker，
  也没有创建 N02-F10 PM。新 Supervisor 必须先按唯一启动链和 fresh 事实确认接管，旧 Supervisor 才归档。
- N07-F01 provider service 已可用，但 N02-F10/N10-F03 callers 尚未实现。下一步新建 PM08/唯一 N02-F10
  Worker，把 slot list 接到已有 N02-F03 command caller；该动作只允许在新 Supervisor 确认接管后启动。
  不恢复旧 PM08/Worker，不顺带实现 N10-F03。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 未启用。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报不代替执行；换届与文档整理使用各自 canonical，不在本文件维护第二套规则。
