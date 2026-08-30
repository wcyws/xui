# XUI 用户原始表达专题导航

本文件是所有 Role 默认必读的轻量专题导航，不保存文件级历史清单，也不替代
[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md) 的 current 要求摘要。历史与原始证据文件的唯一清单、
关键词和读取条件维护在 [`../archive/README.md`](../archive/README.md)。

启动时先读 current 要求摘要和本导航；只有当前任务相关、摘要不足或与 fresh 事实冲突时，才到 archive
索引按专题、日期、Function ID、Issue/PR 或关键词精确读取原始内容，禁止默认通读历史。

## 专题入口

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
  2026-08-24 对应专题。PM/Function 完成本身不触发交接、收口后继续推进，以及察觉污染可能影响理解时
  先冻结新调度、等待活动 PM 返回后再交接、交接优先保证 current 文档正确而不依赖口头提示的最新纠正，
  也见 2026-08-24 对应专题。商业计费/节点流量计量边界、Supervisor 不等待用户提醒主动换届，以及所有
  Role 尤其 PM/Reviewer 的有效文档整理、去重与索引责任，也见同日专题；具体 current 规则只读产品
  canonical、Supervisor route 与 DELIVERY。同一 Role/任务链交接不得因 token/usage 不可用自行迁到另一
  Linux 用户，以及“先处理好文档再交接”的 2026-08-25 原始纠正见 archive 对应专题。接管后不得停在
  确认、N08-F03 中断时只恢复同一链、该 lifecycle 完成后正式交接的 2026-08-26 原始要求也见 archive
  对应专题。继任 Supervisor 接管确认后不得等待用户手动发送“继续”，并只在重大决策、真实故障/blocker
  或正式换届时暂停新增推进的 2026-08-28 再次纠正，也见 archive 对应专题。
  2026-08-30 关于接替旧 Supervisor、root 权限含义、不得职责漂移、接管后继续推进、换届无需反复提醒、
  本轮再次询问是否应准备交接，以及 token/额度失败不归档、不记项目 blocker、等待用户重置后继续同一
  Session；用户发送“继续”即表示同用户额度恢复并直接续跑、不再询问的原始表达，见 archive 同日专题。
  C16-F07 自然收口后暂停的最新指令也见 archive 同日专题。
- **产品与架构裁决**：P0 范围、Controller/Node 边界、runnable Controller startup、SecretCodec、SPA、
  HTTPS、IPC、Xray IR/compiler、deployment 与自治能力。出现合同缺口时先查已登记 Reference，并按需
  横向抽查同类高关注项目；把可复用事实与架构差异整理后，再将真正剩余的产品选择交给用户。官方
  Xray/sing-box Core 复用、XUI 只做外围、P0 Xray-only、最小 Core Adapter，以及 C14-F07 gRPC 八字段
  完整 surface 裁决见 archive 索引对应专题。
- **Zcode 协作裁决**：Zcode 已由用户启用并持续到明确关闭；唯一 Supervisor 保持 Codex 主线，PM 在正常
  工作中低成本投递非下一步依赖的隔离任务，返回后异步回收，冲突时 Zcode 让路。性价比、一个
  Supervisor、提 Issue 后跳过并继续 Codex、自然化/自动化/异步化的 2026-08-30 原始表达见 archive
  对应专题；同日进一步要求全局覆盖全部 Zcode/PM/Worker/mirror 文档、PM 必读协议并多角度复核，指令
  清楚精简且不漂移。历史队列和计数仍不构成 live 事实。
- **历史 Function 与交付证据**：按 Function ID、日期、Issue/PR、commit 或模块关键词读取 Reviewer、PM、
  Worker 和状态快照；读取后仍须以 fresh 代码/Git/GitHub/Role 事实为准。

以后新增用户原始表达时，按日期写入 archive 数据文件并登记到 archive 唯一索引；同时只把仍有效含义
增量合并到 `USER_REQUIREMENTS.md` 和相关 current 文档，不在本文件复制文件清单或重建完整历史摘要。
