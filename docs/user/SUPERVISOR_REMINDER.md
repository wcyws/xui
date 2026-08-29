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

- 正式 Supervisor Session `01a04c09-89b8-7d73-990b-ba22d331f6f8` 位于 root saved project/host 的系统分配
  worktree `/root/.codex/worktrees/5898/xui`，已完成 fresh 接管并自动续跑。
- PM08 N08-F04 full `TrafficPolicyDocument` apply 已通过 #824/#825 闭环；PM01/PM09 v5 consumer assertions
  已通过 #826–#829 闭环；相关 Role 与资源均已归档/回收，不恢复旧 correction。
- PM04 C01-F11 与 C01-F16 已闭环到 `main@b4235916207948b290db9dc3fc2cdff1189590dd`；C01-F16 为
  `NodeClientBinding` migration/repository upsert，尚不代表 list、C09-F08、C23-F09 或 N05-F01 可用。
- C01-F18 正式 PM Session `01a04c28-9fee-79a3-a189-f7db46728019` 首轮因当前 root usage limit 失败；同
  Session 已恢复为 Active，但恢复 turn 暂无执行项且 worktree clean。保持 bounded wait；在它仍 Active 时
  不创建第二 PM，明确失败后只恢复/替换同一链，不跨用户 fallback。
- N05-F01 继续 blocked。下一条最小主链是 PM04 `C01-F18 → C09-F08`。PM06 compiler maps 派发前必须明确
  唯一 C17 provider/active call edge；随后才可
  进入 PM10 C23-F09。完整依赖与边界见 `STATUS.md`、N05-F01 canonical Review 和 fresh catalog/code。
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
