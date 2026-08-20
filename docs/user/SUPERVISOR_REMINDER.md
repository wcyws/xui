# Supervisor 当前防漂移摘要

启动时同时读取本摘要、[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md) 当前要求摘要、
[`USER_DIALOGUE.md`](USER_DIALOGUE.md) 原始对话索引和 [`../archive/README.md`](../archive/README.md)
历史索引。两份索引必须读，但索引指向的原始内容只在当前任务相关、摘要不足或事实冲突时精确读取，
禁止通读历史。

## 当前执行锁

- 本轮唯一 active Supervisor 是 `01a01ee3-422e-77f3-8151-6acd97a104d8`。用户最新指令是先把此前要求
  同步给所有 Role、完成全部文档工作；该内容同步与校验已完成，通过唯一 docs-only PR #633进入 canonical
  Git 生命周期。本轮未创建 PM/Worker，未启动或等待 Zcode；等待用户下一步指令。
- current turn context：`gpt-5.6-sol / medium`；`HOME=/root`，`CODEX_HOME=/root/.codex`，GitHub `wcyws`。
- fresh fetch 时本地 `main@75f10bf985328e5b8d18e7846c3d32ee8a6c66d5` 落后 34 个提交，
  `origin/main@132512b1db8b8d560c490f2c8f501c2ddd7c90d1`。受保护的 10 modified + 5 untracked 文档重组
  已完整保全到 `codex/docs-role-sync-20260820`，并 rebase 到 current `origin/main`；本地 `main` ref 未改写，
  未 reset/覆盖。
- 更早 PM01、PM06、PM08 preflight 与 Reviewer 均已结束且无 Active Worker；旧 task ID 和完整 blocker
  证据按索引进入历史，不在本摘要重复。动态 Role/Zcode 状态每次使用前必须 fresh 查询。
- PR #633 包含本次唯一入口、current requirements、两份索引、Role 路由、core 状态/产品/架构/delivery
  和相关 PM ownership 同步；其 live merge/check 状态使用前 fresh 查询，不从本摘要猜测。

## 永久防漂移动作

1. 只认用户最新要求、本文件、`core/STATUS.md` 顶部和 fresh Git/GitHub/Role；历史不参与 live 调度。
2. 所有 Role 按相关性增量维护权属文档，不得只追加：直接相关、近期仍消费的内容留 current；关联弱/
   无关、被替代或短期不再消费的内容主动迁入索引化历史。不是每次状态变化都机械归档，也不通读历史。
3. 阶段报告写清仍在继续；PM 返回立即监督控制面闭环；移交时先给用户完整 prompt，然后停止调度并
   保持当前 task可见。Supervisor 禁止归档自己，只能由用户手动归档。
4. Supervisor 保持轻量，不读 Worker diff/进程、不越级管理 Worker、不亲自实现/终验/返修/合并。
5. Supervisor 将 Zcode branch/package 指派给 owning/integrating PM；PM 把 Zcode 当特殊的大 Worker管理，
   负责细节、验收、返修和整理。Supervisor 只收 PM 短证据，避免 Zcode 污染主上下文。
6. `zcode-ready=0` 不等于停用 Zcode。前序必须有独立产品价值并先合入 main；禁止为队列造活。
7. 当前上下文开始妨碍理解时立即停止新调度，写全 current 状态和下一步，向用户交完整接手 prompt。
8. Supervisor 保持轻量：默认只读本摘要和状态，领域分析/Zcode分支/文档细节交 PM；仅为具体决策按
   索引读取最小 requirements/history，不把恢复资料长期带回主上下文。
9. 任一 Role 发现文档缺失、冲突、歧义或与 fresh 事实不符时，停止依赖该事实的工作并沿 Role 链上报；
   Supervisor 必须把具体路径、影响和待裁决项直接反馈用户，不自行猜产品合同。

## 当前产品选择

- N02-F01 和 C01-F08 已完成，不得重复。
- PM01 N02 preflight 已证明合同不足并结束，不恢复或伪造。
- N02、transport 和 N08-F03 均已由 owning PM证明当前合同不足。下一条产品切片必须先由 owning PM按
  current contract与代码做 fresh preflight；不能仅凭 catalog/Reviewer 推断，也不得为 Zcode 造活。
- `origin/main` 已包含 PR #632 的 concrete HTTP lifecycle；它能真实 listen/Serve/cancel/graceful shutdown，
  但仍没有用户可运行的 `cmd/xpanel-controller`。
- 用户已裁决：HTTP/HTTPS 独立启用，至少开一个；默认 HTTP:80 开、HTTPS:443 关。SecretCodec 密钥必须
  可由持久化文件和/或环境变量迁移，缺失/无效不得换钥匙；具体名称、优先级、编码和校验仍待合同冻结。
  生产 SPA 编译时嵌入 executable；HTTPS 证书/私钥来源未裁决，禁止 fake。
- polling/telemetry 未就绪不得阻塞 HTTP/API/网页启动；未就绪状态必须如实呈现。文档同步完成后的第一条
  产品链是 PM00 先区分已裁决项与未决项并冻结 runnable startup contract；关键选择未决时只报 blocker，
  不创建 Worker。

历史分层前完整摘要：
[`../archive/2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md`](../archive/2026-08-20_SUPERVISOR_REMINDER_FULL_PRE_HISTORY_SPLIT.md)。
