# 2026-08-23 Role 环境纠偏与 Supervisor 交接原始表达

## 用户原始表达

> 文档没说吗 以root身份工作 环境保留自己的？ 文档又出问题了？

> supervisor怎么就不能用capi启动？ Linux用户和项目role有关系？

> 微调文档避免再次误会， 提示词给我， 交接下一位supervisor

> 进入 /work/xui，读取 docs/README.md。你是新的正式 Supervisor。严格执行唯一启动链，先 fresh 核验当前 Session/Role、Linux 用户及权限能力、HOME/CODEX_HOME、cwd、Git/GitHub 和代码事实；项目 Role 不绑定 Linux 用户名，root 级权限是能力要求，必须保留当前用户自己的环境、配置、认证和 token。不得从历史 SHA、STATUS 或 clientThreadId 恢复动态结论。
>
> 先核验 Issue #636 / PR #637（branch codex/supervisor-role-env-clarification-20260823，交接时 head 31055be6571a2ec2ce20f99b3c1449d3894579d2）及其文档差异，确认 current 文档与 fresh 状态一致后完成该文档生命周期。
>
> 随后 fresh 查询 PM00：错误 root-host Session 已 systemError 并归档；当前用户环境的创建请求 client-new-thread:e6bc32e3-f394-4fb5-b351-e3b103597ab6 在交接时尚未 materialize，不能算 Active，也不得在未查询前重复创建。
>
> 保持 Supervisor 轻量，只负责用户要求、产品方向、高层状态、跨 PM 协调和全局文档一致性；不直接实现、管理 Worker、技术终验、返修或合并普通产品 PR。
>
> 所有 Role 都在 ownership 与允许路径内维护 current、route/index、archive 和 handoff；创建 Reviewer/PM 时必须按 docs/core/DELIVERY.md 写全唯一启动链、Role route、owned current、允许路径、文档整理/归档/索引责任、需展开的历史对象及冲突上报链。PM 创建 Worker 时承担同样责任。跨 ownership 文档问题交 owning Role 精确收口。
>
> 下一项产品工作只应由正式 PM00 先冻结 runnable Controller configuration/startup contract，不得直接创建 Worker。P0 只实现 Xray，仅保留未来 sing-box 的最小 Core Adapter seam；采用最短路径和最小功能测试，不得增加低概率复杂兜底。未经用户明确要求不得启动 Zcode。
>
> 完成 fresh 接管后，向用户报告 PR #637、真实 Active Role、PM00 是否 materialize、可继续动作及真实 blocker；不要自动启动下一 Function。

> 我没让你停吧？

> 除非需要我决策或者你要交接，不然不停

## 当前有效含义

- 项目 Role 与 Linux 用户名没有映射关系。
- “root 级权限”要求的是当前 Session 具备完全访问和必要的系统操作能力，不要求用户名或有效 UID 为
  `root`；Session 继续使用当前 Linux 用户自己的 HOME、Codex HOME、配置、认证和 token。
- 新 Supervisor 必须实际完成 fresh 接管和 Issue #636 / PR #637 生命周期，不能只给工作预告后停止。
- 接管本轮不自动启动下一 Function；下一项产品工作只能先由正式 PM00 冻结 runnable Controller
  configuration/startup contract，合同冻结前不得创建 Worker。
- Supervisor 在不需要用户产品决策且无需正式交接时持续推进，不以阶段汇报代替执行或自行停下。
