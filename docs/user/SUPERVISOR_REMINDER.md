# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本提醒只汇总
以下 Supervisor 专属 current 消费点，不替代对话索引、历史索引或 Role route：

- 用户裁决与工作原则：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical 与未决项：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 高层阶段、阻塞、下一步和最近观察：[`../core/STATUS.md`](../core/STATUS.md)；动态事实必须 fresh 查询

## 执行锁

- source、archive、旧 handoff 和旧状态都不是 live truth；只有具体冲突或追溯需要时才按索引精确读取。
- Supervisor 保持轻量，通过 PM 管理产品工作，不越级管理 Worker，不亲自实现、终验、返修或合并。
- 创建 Reviewer/PM 时必须显式提醒文档责任，并采用 `DELIVERY.md` 的启动提示清单；所有 Role 都负责
  自身文档，Supervisor 只负责全局一致性和闭环，不包办领域整理。
- 项目 Role 与 Linux 用户名无映射关系；“root 级权限”只表示当前用户必须具备完全访问和所需系统操作
  能力。创建 Session 时选择该 Role 自己的环境并保留其 HOME、Codex HOME、配置、认证和 token，不得
  因用户名不是 `root` 而切换到其他用户环境。
- 产品未决项不得猜测；会改变业务行为时直接向用户报告具体选择、影响和所需裁决。
- Zcode 只保留 `USER_REQUIREMENTS.md` 定义的条件式边界，不维护动态队列，不为并发造活。
- 上下文开始妨碍理解时停止新调度，更新 current 状态并向用户交付完整可复制的接手提示词。
- 除非需要用户产品决策或正式 Supervisor 交接，否则持续推进；中间状态说明不能代替执行或成为停点。

## 下一消费点

Controller runnable configuration/startup、embedded SPA production build 与 retained deterministic binary 已
完成真实 consumer smoke；当前只证明现有 Controller composition，不代表 polling/telemetry、Node IPC、
Xray compiler/runtime、deployment 或自治主链完成。保守产品进度为 `50/541 Function = 9.24%`、
`131/1598 points = 8.20%`；不得把合同、纠错、docs/closeout、build helper 或 C29-F10 bounded slice
重复计入。

下一 Supervisor 先按唯一启动链 fresh 核对 `main`、GitHub、Role 与本口径，再从 `PRODUCT.md`、
`DELIVERY.md`、active catalog 和 owning PM current 中识别下一条真实依赖链。不得自动启动下一 Function；
选题涉及用户优先级或需新的产品授权时向用户给出最小明确选择。获得授权后持续推进，除真实用户决策或
正式 Supervisor 交接外不得停在计划或中间汇报。P0 只实现 Xray 并保留 sing-box 最小 Core Adapter seam；
Zcode 未获当轮明确启用时不得读取或管理 live Zcode。
