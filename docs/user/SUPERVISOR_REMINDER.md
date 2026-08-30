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

- 正式 Supervisor Session `01a04e57-bba7-7011-aca9-05635f867eb0` 位于 root saved project/host 的系统分配
  worktree `/root/.codex/worktrees/4c0b/xui`，已完成 fresh 接管并自动续跑；前任已确认交接并归档。当前无
  Active Reviewer、PM 或 Worker。
- PM08 N08-F04 full `TrafficPolicyDocument` apply 已通过 #824/#825 闭环；PM01/PM09 v5 consumer assertions
  已通过 #826–#829 闭环；相关 Role 与资源均已归档/回收，不恢复旧 correction。
- PM04 C09-F08 已通过 Function #845、产品 PR #846 与 durable closeout PR #847 闭环；实现
  `2e6730959b9d7dd3cf2590089879d61ea869127e`，产品 merge
  `93f228e7e22747185967d8e025a9b8467ab454ec`，current main
  `621074bd9c5e66b68634f45712399d36d1fe626a`。PM/Worker 已归档，产品 branch 与 clean Worker worktree 已回收。
- C17 compiler identity map Review 已通过 docs-only PR #849 冻结：唯一 provider 是 C17-F01
  `CompileNode -> CompiledNode.AppliedIdentities`，active edge 为 `C23-F09 -> C17-F01`。fresh code 尚无 compiler
  package，且 C17-F01/完整 NodeIR 依赖未就绪；下一条最小 Function 是 PM06 C17-F08
  `RenderCanonicalJSON`。PM10 C23-F09 与 N05-F01 继续 blocked，不得直接跳转。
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
