# XUI 用户原始表达路由

本文件不是启动必读，也不复述原始对话。当前有效要求先读
[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)；只有需要核对用户原话或解决摘要冲突时，才按下面专题到
[`../archive/README.md`](../archive/README.md) 查一份相关记录。

## 专题

- 实现原则：最短路径、最小边界、禁止无需求复杂兜底、删除业务 fallback 前先确认。
- 文档治理：唯一入口、current/history 分层、去重、失效内容删除、所有 Role 的日常文档责任。2026-08-30
  原始修正见 archive 的 `USER_DOCUMENT_GOVERNANCE_AND_SSH_HOST_KEY`。
- Role 与环境：Supervisor/Reviewer/PM/Worker 边界、正式 Session、同用户交接、root 权限和 token 边界。
  独立 worktree 只约束项目工作，不禁止读取 `/etc/conf/codex/skills` 等机器级公共工具的最新纠正见
  [`2026-09-11_USER_WORKTREE_TOOL_SCOPE.md`](../archive/2026-09-11_USER_WORKTREE_TOOL_SCOPE.md)。
- Supervisor 连续执行与换届：不停在阶段汇报、污染触发换届、前任创建继任者后停止执行并保持可见、
  继任者 fresh 接管后归档前任、用户明确暂停例外；2026-09-01 解除暂停并把连续执行授权延续到后续
  Supervisor 的原始授权见
  [`2026-09-01_USER_AUTONOMOUS_CONTINUATION.md`](../archive/2026-09-01_USER_AUTONOMOUS_CONTINUATION.md)；
  2026-09-06 对阶段汇报停顿和正式换届的再次纠正见
  [`2026-09-06_USER_SUPERVISOR_CONTINUATION_CORRECTION.md`](../archive/2026-09-06_USER_SUPERVISOR_CONTINUATION_CORRECTION.md)；
  2026-09-09 对反复自动停顿的最新纠正见
  [`2026-09-09_USER_NO_AUTOMATIC_STOP.md`](../archive/2026-09-09_USER_NO_AUTOMATIC_STOP.md)；2026-09-12 要求在
  `C17-F05` 完整收口后暂停、不得启动下一 Function/Role 的原始裁决见
  [`2026-09-12_USER_PAUSE_AFTER_C17_F05.md`](../archive/2026-09-12_USER_PAUSE_AFTER_C17_F05.md)，随后解除该暂停并
  恢复连续执行的原始表达见
  [`2026-09-12_USER_RESUME_AFTER_C17_F05.md`](../archive/2026-09-12_USER_RESUME_AFTER_C17_F05.md)。
- 产品裁决：Core 复用、Agent 配置、traffic counter、Node usage mode、gRPC surface 等已落实决定；入口身份与
  内部中转凭据分离的最新原话见
  [`2026-08-31_USER_RELAY_ENTRY_IDENTITY.md`](../archive/2026-08-31_USER_RELAY_ENTRY_IDENTITY.md)；VPS 节点
  自行下载并在校验通过后才安装/执行的原话见
  [`2026-08-31_USER_NODE_SELF_DOWNLOAD.md`](../archive/2026-08-31_USER_NODE_SELF_DOWNLOAD.md)。
  C28-F04 后续 HTTP/UI adoption 由 PM00 通用 Task-list API 承接、Dashboard 复用且不新增专用 endpoint 的
  最新选择见 [`2026-09-08_USER_TASK_LIST_API_OWNERSHIP.md`](../archive/2026-09-08_USER_TASK_LIST_API_OWNERSHIP.md)。
  Node 修改的 patch/no-op 与 SSH connection invalidation 最新裁决见
  [`2026-09-08_USER_NODE_UPDATE_CONTRACT.md`](../archive/2026-09-08_USER_NODE_UPDATE_CONTRACT.md)；PATCH 字段
  必须先核对其他项目、不得自行编造且需区分 Xray/sing-box 代理语义的最新原话见
  [`2026-09-09_USER_NODE_PATCH_FIELD_NAMING.md`](../archive/2026-09-09_USER_NODE_PATCH_FIELD_NAMING.md)。
  Dashboard 无可信节点快照必须为 unavailable、普通事实语义先查 Xboard/1Panel 等 Reference 后自行收敛的
  最新纠正见 [`2026-09-11_USER_REFERENCE_FIRST_UNAVAILABLE.md`](../archive/2026-09-11_USER_REFERENCE_FIRST_UNAVAILABLE.md)。
- SSH 自动化：host key 首次自动保存、变化时自动替换、由 Controller 持久数据库保存且不打扰用户；原始
  选择见 archive 的 `USER_DOCUMENT_GOVERNANCE_AND_SSH_HOST_KEY`。
- Zcode：已启用、异步投递和回收、Codex 主线不等待；Supervisor 主动核对并汇报 live 队列与 Reserve
  解锁情况的最新原话见
  [`2026-09-06_USER_ZCODE_UNLOCK_VISIBILITY.md`](../archive/2026-09-06_USER_ZCODE_UNLOCK_VISIBILITY.md)。

查询时使用专题、日期、Function ID、Issue/PR 或关键词定位；读取后仍以 current canonical 和 fresh 事实
为准。新增用户原始表达时，只登记一份原始记录并更新相关专题；仍有效含义压缩进 owning canonical，禁止
在本文件重建时间线或复制文件清单。
