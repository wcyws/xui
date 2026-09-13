# XUI 用户原始表达专题导航

本文件是所有 Role 默认必读的轻量专题导航，不保存文件级历史清单，也不替代
[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md) 的 current 要求摘要。历史与原始证据文件的唯一清单、
关键词和读取条件维护在 [`../archive/README.md`](../archive/README.md)。

启动时先读 current 要求摘要和本导航；只有当前任务相关、摘要不足或与 fresh 事实冲突时，才到 archive
索引按专题、日期、Function ID、Issue/PR 或关键词精确读取原始内容，禁止默认通读历史。

## 专题入口

- **2026-09-13 当前进度询问**：用户要求不中断工作并询问项目进度；原文见 archive 同日专题，持续推进规则不变。

- **2026-09-13 编译交付后 Supervisor 正式继任**：核对恢复交接、归档前任、保全 851f 和自主继续；原文见 archive 同日专题。

- **2026-09-13 自动交接恢复**：用户指出意外停止，重申Supervisor自动交接职责并要求继续完成；原文见archive同日自动交接恢复专题。

- **2026-09-13 VLESS 交付后 Supervisor 正式继任**：#1206 合并后 fresh 接管、回报归档前任并保留 3bfa，自主选择真实依赖闭合任务；原文见 archive 同日 VLESS 交付后继任专题。

- **2026-09-13 运行状态交付后 Supervisor 正式继任**：#1193 合并后 fresh 接管、归档前任、保全工作区并持续推进；原文见 archive 同日运行状态交付后继任专题。

- **2026-09-13 单运行状态删除批准与参考源码优先**：用户批准具体 A/B 状态/查询迁移，并重申实现细节先仔细审核参考源码、结合 XUI 自主选择；重大冲突才询问。原文见 archive 同日专题。

- **2026-09-13 Supervisor 正式继任与继续推进**：全部已派 PM 自然返回后交接；fresh 核验、回报并归档前任，保留共享工作区与备份，继任后自主推进；原文见 archive 同日正式继任专题。

- **2026-09-13 capi 接替 root Supervisor**：用户因前任 token 中断要求接替；当前 capi 环境接手文档任务，收口后用户要求继续履行 Supervisor 职责，并纠正不得停在常规派遣，随后明确同意首片旧 Bundle 合同删除方案；原文与身份核对见 archive 同日专题。

- **2026-09-12 Supervisor 文档生命周期接管**：保全共享工作树、收敛已决冲突、完成 Git 生命周期，确认后归档前任并保留 worktree；原文见 archive 同日接管专题。

- **2026-09-12 全面文档处理**：本任务专门处理文档，覆盖产品与各 Role 职责，使用 agent 防止上下文过长；必须据实际阅读范围报告完成度；无效/过时/错误内容直接删除，不以标记和堆历史代替清理。原文见 archive 同日全面文档专题。

- **2026-09-12 审查任务接管**：上一任务报错后继续，接管原文与核对结果见 archive 同日系统审查专题指向的 REVIEW_PROGRESS。

- **2026-09-12 中心配置与跨节点用户流量纠正**：中心存配置/Push、节点一套运行配置、节点额度独立、用户额度跨节点；已接受中心离线继续服务、恢复补账并同步限制，可能超额；必须读 1Panel/Xboard 并分批仔细读完文档，必要时新对话继续。原文按 archive 同日专题定位。
- **2026-09-12 模型升级与系统性文档审查**：Supervisor/Reviewer/PM 改为 Astra medium，其他不变；
  产品 spec、函数与整体框架分项审查，允许 agent/分对话，先查参考再问用户。原文按 archive 同日专题定位。
- **全局实现准则与最小原则**：最短路径、最小边界、先验证再设计、禁止无需求抽象和低概率复杂兜底；
  删除业务 fallback、备用流程或降级逻辑前必须询问用户。
- **文档优先与防漂移**：开始新工作前先整理非具体工作文档；保持唯一入口、Role 路由、current/history
  分层和按需读取；所有 Role 维护各自权属文档，创建下级 Role 时显式提醒文档责任，文档冲突或歧义
  直接沿 Role 链反馈用户。
- **Supervisor 与正式 Role 边界**：Supervisor 保持轻量，PM 管理 Worker；项目 Role 不绑定 Linux 用户名，
  root 级权限是能力要求，Session 保留当前用户自己的环境；正式 Role、模型、权限、并发和生命周期以
  current 路由与交付规则为准，不从旧 task 快照恢复动态状态。2026-08-23 fresh 接管、持续交付和防漂移
  原文见 archive 索引对应专题；本轮“不停在计划/中间汇报”与“等待当前工作自然完成后交接”的原文也见
  同日专题。Supervisor 主动识别污染、通信后自检职责漂移及新旧 Supervisor 直接交接的最新原文见
  2026-08-24 对应专题；旧 Supervisor 创建继任对话后停止、由新 Supervisor 确认接管后归档旧任务的最新
  纠正见 2026-08-26 对应专题。PM/Function 完成本身不触发交接、收口后继续推进，以及察觉污染可能影响理解时
  先冻结新调度、等待活动 PM 自然收口后再交接的最新纠正，也见 2026-08-24 对应专题。
- **产品与架构裁决**：P0 范围、Controller/Node 边界、runnable Controller startup、SecretCodec、SPA、
  HTTPS、IPC、Xray IR/compiler、deployment 与自治能力。出现合同缺口时先查已登记 Reference，并按需
  横向抽查同类高关注项目；把可复用事实与架构差异整理后，再将真正剩余的产品选择交给用户。官方
  Xray/sing-box Core 复用、XUI 只做外围、P0 Xray-only 及最小 Core Adapter 裁决见 archive 索引对应专题。
- **Zcode 协作裁决**：只有用户当轮明确要求时才管理 live Zcode；历史队列、计数和称谓不构成当前授权。
- **历史 Function 与交付证据**：按 Function ID、日期、Issue/PR、commit 或模块关键词读取 Reviewer、PM、
  Worker 和状态快照；读取后仍须以 fresh 代码/Git/GitHub/Role 事实为准。

以后新增用户原始表达时，按日期写入 archive 数据文件并登记到 archive 唯一索引；同时只把仍有效含义
增量合并到 `USER_REQUIREMENTS.md` 和相关 current 文档，不在本文件复制文件清单或重建完整历史摘要。
