# mailbox 工具与文档最终审核

本次任务 [#1584](https://github.com/wcyws/xui/issues/1584) 仅完善 XUI 附属工具。操作唯一来源仍为
[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，职责与模型仍见 [DELIVERY](../core/DELIVERY.md)。

## 用户原文

> 本次任务. 审核mailbox工具是否已经完善(功能, 文档). 请遵守相关要求(文档), 另外有两个对话的临时任务已返回审核结果, 你最为最终把关的supervisor, 本次仅负责完善mailbox工具. 务必保证功能/文档没有问题. 后续使用顺畅

用户补充审核对话的定位：

> "给你个临时任务" 开头的

对应两个临时任务原文：

> 给你个临时任务, mailbox tool的文档是否还存在问题, 你仅review. 文档规矩不用我教你吧

> 给你个临时任务, 检测下mailbox是否完善了, 是否一切正常. 主要功能正确即可, 不要复杂化

## 审核范围与结论

已读当前启动链、Supervisor route、工具操作与 Git 收口约定；完整检查工具实现、RPC、启动/安装脚本及两份测试，
核对 canonical、工具 README 与相关文档引用。基线 `7e47ddcc` 的工具和 canonical 与共享目录 `45c1b6a5` 相同；
本次用隔离工作树交付，保留生产消息箱和产品资源。未扩展产品审核或另派产品 Role。

两个原审核均自然 completed/error=null，最终包按精确 thread/turn 读取：

- 文档：thread `01a0e76b-f9b4-7973-9307-027c891db4ea`，turn `01a0e76c-6fea-71a3-9894-44b689796862`。
- 功能：thread `01a0e76b-0214-7c72-8a68-e09fb360c09d`，turn `01a0e76b-6577-7a21-82e6-58973b6d91aa`。

功能审核的 17 项单测与真实通信证据有效，但旧 live test 为继任先登记 TEST-S2，再直接 DELETE 该行后 takeover；
因此它未证明文档要求的公开继任路径完整可用。最终审核在独立 SQLite 复现：两个 Role 分别绑定旧/新会话后，
`takeover` 报 `UNIQUE constraint failed: roles.thread_id`，原绑定保持。采纳文档审核的三个问题：

1. 补齐继任创建入口。`create --successor` 为已有管理 Role 创建未另行登记的继任，同连接启动首 turn 并保存原 ID；
   原绑定继续存在，待继任显式 takeover。Supervisor 由前任创建，PM 由其 Supervisor 创建；不复制任务、消息或旧指令。
2. 原位纠正分步创建的失败条件。跨连接不必然失败；首 turn 前打开可能缺文件，连接断开且空会话卸载后首 turn 可能失败。
   继续推荐连续 create；具体源码/复现见 [创建诊断](2026-09-28_ROLE_CREATION_ROLLOUT.md)。
3. 给出完整解释器命令，并说明从待验证 checkout 运行，依赖解释器取主工作区共享运行区。

依据[官方 App Server 协议](https://developers.openai.com/codex/app-server)核对原 thread 的 resume/start/steer 边界，
结合本机 daemon 0.158.0 实测，不引入新的 SDK、daemon、重试或消息数据库。

## 最终验证

- 20 项单元测试通过：原 17 项，加公开继任创建/显式接手/消息保持、PM 创建权限、首 turn 响应不明时保留旧管理者。
- 真实测试使用当前用户已有 daemon 与 `gpt-6-sol/max`，独立测试箱；三个 TEST 会话首 turn 均返回非空 ID、rollout 存在，
  首轮自然 completed/error=null，独立连接 resume/read 成功。模型是测试 fixture 配置，不替代正式 Role 矩阵。
- 创建、继任接手、start/steer、关联回执、安静等待、持久消息重连、交付/验收区分、去重和 reconcile 全链通过。
  继任步骤仅使用公开命令，无直接 SQL 修改 Role；reconcile 仅在测试箱隐藏响应进行定向注入，无重发。
- 原管理者与继任始终各只有准备首轮，回传报告未唤醒它们；三个 TEST 会话均已归档并从精确 cwd 的 archived 列表读回。
- canonical 用法与 CLI 对齐；相关 Markdown 本地链接/锚点和 `git diff --check` 通过。

真实命令（从本次工作树运行）：

```sh
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py \
  --run /work/xui/.local/role-mailbox/final-review-live-1584 --model gpt-6-sol --effort max
```

证据在主工作区 `.local/role-mailbox/final-review-live-1584/results.json` 和三份 `*-created.json`；
`passed`、`test_threads_archived`、`successor_public_cli_only`、`parents_not_awakened` 均为 true。
测试线程分别为 `01a0e781-f33f-78b2-8520-c0b727b0c468`、`01a0e781-f4ba-7640-b421-d79bb961c6da`、
`01a0e781-f629-7531-a8cb-73ee0125484c`。原两个审核对话未被唤醒或修改。

## 已知边界

本次已确认的问题均已修复；工具保留角色主动报告、上级显式验收的既定语义，不自动处理生产箱旧任务。
临时功能审核提及的原 Supervisor 异常和待处理产品交付仍由产品管理链判断，不以工具验证替代产品验收。
App Server 公布元数据至首次写盘之间的底层短窗口仍由上游控制；本工具消除人为分步等待，不宣称该窗口为零。
