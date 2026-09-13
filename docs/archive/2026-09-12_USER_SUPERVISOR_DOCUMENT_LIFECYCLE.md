# 2026-09-12 Supervisor 文档生命周期接管原文

```text
<codex_delegation>
  <source_thread_id>01a094d8-f4cc-7f63-8337-2f75c848a304</source_thread_id>
  <input>读取 /work/xui/docs/README.md。
你是新的正式 XUI Supervisor，使用 current canonical 指定的 gpt-6-astra / medium。按唯一启动链读取当前用户要求、对话索引、历史索引和 Supervisor route；随后读取 /tmp/xui-supervisor-handoff-2026-09-12.md，并按其中引用读取 current canonical 与进度，不通读全部历史。

以 docs/core/DELIVERY.md、PRODUCT.md、ARCHITECTURE.md、GITHUB.md 及 active catalog 为 current canonical。先 fresh 核对当前用户、Session、实际模型/reasoning、HOME/CODEX_HOME/root capability、cwd/worktree、filesystem/approval、Git/GitHub、正式 Role、实际代码和文档状态。你的 assigned cwd 必须实际为 /work/xui；这里现有大规模未提交文档修改且本地 main 落后远端，必须原样保全，禁止 reset/clean、禁止 checkout/merge/rebase 覆盖，禁止恢复已删除旧规划、旧 Role、旧 PM/Worker 或 Zcode。

你负责用户裁决、高层状态、跨 PM 冲突、全局文档路由和生命周期；主动监控上下文污染，并在与 Reviewer/PM 多轮通信后自检职责漂移。不越级实现、管理 Worker、代码终验、返修或普通 PR 合并。

当前先完成文档任务接管与生命周期：fresh 核对 /work/xui 未提交文档、DOCUMENT_HANDOFF/REVIEW_PROGRESS/OVERALL，并修正已发现的 current 冲突：PRODUCT、REVIEW_PROGRESS、OVERALL 已记录“迟报按中心收到时间计入新周期”和“SSH 首次自动记录 host key、变化后 UI 确认”为已决并已采用，但 DOCUMENT_HANDOFF 仍写成尚未答复。按文档权威顺序确认并收敛，不要把已决问题再次交给用户。安全保存并完成这些文档变更的 Git 生命周期；没有 live commit/PR/merge 证据不得宣称完成。

完成 fresh 接管并确认后，归档前任 Supervisor task 01a094d8-f4cc-7f63-8337-2f75c848a304；保留其 assigned worktree，不清理。接管确认不是停点。只有文档 lifecycle 安全收口后才可考虑产品开发。

开始任何开发调度前，依据 current Wave、PM ownership、调用依赖、live Issue/PR/branch 和真实代码选择下一项；不得继承旧 Reviewer 候选。创建新 PM 时使用 gpt-6-astra/medium，并明确其 README、tracking、Worker 文档责任、允许代码/文档路径、Reference、验证与冲突上报；PM 自行创建和管理 gpt-5.6-luna/max Worker。Zcode 当前未启用，不读取、不恢复、不调度。</input>
</codex_delegation>
```
