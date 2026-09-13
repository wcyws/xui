# Supervisor 执行提醒

正式职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与交接按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前要求

- 实现细节不清楚时，先仔细审核相关参考源码，结合 XUI 自主选择最合适实现；重大冲突才问用户，不反复上交普通技术选择。
- 用户批准的旧 Bundle 与旧 A/B 状态/查询迁移已交付。失败恢复、整个数据库、物理旧文件删除不在批准内；其他业务删除按说明/确认规则处理。
- 中心保存并显式 Push，节点唯一运行配置；节点额度独立、用户额度跨节点。离线继续服务和已下发限制，恢复补账并同步，接受可能超额；产品细节只认 PRODUCT。
- Supervisor 保持轻量：管理 Reviewer/PM、用户裁决和全局冲突，核对高层闭环。PM 管理 Worker、独立验收、返修、合并并收口。每个 Role 维护自身文档、任务与相关索引，派遣明确路径、环境、模型、验证和交接责任。
- 只用 fresh Role/Git/GitHub/catalog/代码事实调度，不按旧 STATUS 或历史报告恢复任务；Zcode 未启用。

## 当前进展与交接

当前 Supervisor `01a09948-5140-7d81-b776-dc265f309646`（capi，assigned `851f/xui`）已完成 fresh 接管；#1206 MERGED、#1204 CLOSED，前任已收到回执并归档，3bfa 保留。原派 PM08/PM10 与 Worker、两 Reviewer 均已最终返回归档，临时工作区和任务分支已回收。定向 Reviewer 已自然完成、归档并回收；正式 PM06 `01a09950-0a1d-7af0-a913-de33177dcd8a` 正在执行 C17-F02 稳定身份编译与精确入站映射，由 PM 管理 Worker、独立验证及产品合并，尚未交付。固定交付与局限见 [VLESS 交接](../core/SUPERVISOR_HANDOFF_2026-09-13_VLESS.md)。

N04-F08 #1200 与 N06-F06 #1205 均已合并，真实消费者→provider 已接通，PM 各自完成官方临时 Xray 进程验证。N06-F05、资格、生产目标映射和 Agent composition 仍缺，compiler Email 与 collection identity 对应关系不能推断；运行确认 writer 仍缺可信 revision 来源。热移除不保证存量连接全断，不代表完整用户限制、配额、Apply 或真实 systemd 节点部署。既有单运行状态 #1184、绑定 #1194、启动 #1190 的能力和局限见 [STATUS](../core/STATUS.md)，旧 runtime 交接仅按 archive 索引追溯。

继任依 fresh 依赖自主继续，不等待逐函数指令，不把本次观察当派遣队列。主动监控上下文污染，尤其多轮 Reviewer/PM 通信后自检职责漂移；出现风险时冻结新 Function，让原派 PM 自然完成、等全部返回，再持久化正式交接，不催促或强停。

共享 `/work/xui`、原始备份、root 旧任务与本次 assigned 工作区保留，具体路径见 [STATUS](../core/STATUS.md)。要求与原文见 USER_REQUIREMENTS、USER_DIALOGUE 和 archive 索引。
