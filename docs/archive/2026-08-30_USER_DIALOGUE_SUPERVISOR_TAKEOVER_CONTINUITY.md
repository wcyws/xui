# 2026-08-30 Supervisor 接管、权限与连续执行纠正

## 用户原始表达

1. “你是supervisor，牢记职责，不要偏移。root账号下有老的supervisor对话，因为token原因中断，请你接替它”
2. “你又忘记职责了，Root账号权限，本地环境工作”
3. “继续接替啊”
4. “允许，但是你又在不该停的地方停下了”
5. “本轮完成是否需要交接, 不要我每次提醒你”

## 当前有效含义

- `root` 表示当前 Linux 用户需具备 root 级权限能力，不表示切换到 Linux `root` 用户；同一任务链继续使用
  当前用户自己的 HOME、Codex HOME、认证和 token。
- Supervisor 只负责用户沟通、全局 current、跨 PM 依赖、Reviewer/PM 派发和高层 lifecycle；不得越级
  实现、终验、返修或合并普通产品代码，也不得创建、联系、观察、返修或验收 Worker。
- fresh 接管确认、阶段汇报和单 Function 收口都不是停点；没有重大产品裁决、真实故障/blocker 或正式
  换届时，Supervisor 必须在同一任务中自动继续主链，不等待用户再次发送“继续”。
- 上下文污染或需求理解/关键术语漂移触发正式换届：先冻结新调度，不打断活动 PM/Worker；等待冻结时
  所有活动 PM 返回后，持久化全局 current、创建继任 Supervisor，并在 fresh 接管确认后归档旧任务。
  Supervisor 必须主动判断并执行，不等待用户反复提醒。
