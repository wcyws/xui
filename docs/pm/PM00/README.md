# PM00 — Controller Platform, Store Core & Task Runtime

本文件只保存 PM00 的领域边界和仍会消费的 current。Function、points 与调用边按需查询
[`active_function_ownership.csv`](../../catalog/active_function_ownership.csv) 和
[`active_call_edges.csv`](../../catalog/active_call_edges.csv)；已完成任务的细节在 `workers/`、GitHub 与 Git，
其中旧启动提示和状态不再执行。

## 负责

- Controller 配置、构造、启动、HTTP/HTTPS 生命周期与命令入口；
- shared result/error/task contracts、Task runtime 与 HTTP common；
- Controller SQLite core、migration runner、transaction 与 task repository；
- `cmd/xpanel-controller`、`internal/controller/app`、`internal/contracts/{result,errors,task}`、
  `internal/controller/{tasks,httpapi/common,httpapi/tasks,store/core,store/tasks}` 及对应 migration。

不负责领域 Repository/handler、Node runtime、Xray 模型或编译。领域 migration 由 owning PM 提供，PM00
只维护唯一 runner 和 production composition。

## 协作

- 上游无业务 PM 前置；下游 PM 消费 shared contracts、DB core、task 与 HTTP common。
- production provider 缺失时必须真实返回 unavailable，不加 mock/no-op；共享 contract 只有一个 owner。
- Reference 仅在具体问题需要时查 `remnawave/panel`，记录采用与拒绝，不做整库 intake。

## Current

- C06-F01 `CreateTask(kind, nodeID, payload)` 是唯一 Active task；Function Issue
  [#1062](https://github.com/wcyws/xui/issues/1062) 与分支 `pm00/C06-F01-create-task` 已从
  `origin/main@c589d00bf763d9c6833f780a7633bbd33711fc10` 冻结；唯一正式 Worker Session
  `01a074e6-5eaf-7250-9ff2-fcf98636dcb7` 已通过 `gpt-5.6-luna/max`、当前用户环境、独立 worktree、
  detached clean task tip、权限与 GitHub 身份的 Active gate。
  单一 draft PR 为 [#1063](https://github.com/wcyws/xui/pull/1063)。合同与 Worker current 见
  [`workers/C06-F01.md`](workers/C06-F01.md)，Role 活动状态以 fresh Session
  与 GitHub tracking [#17](https://github.com/wcyws/xui/issues/17) 为准。
- C01-F27 `TaskRepo.Create(ctx, task)` 已提供最小 Task record、Controller migration
  `2006/create_tasks` 与 caller-owned transaction Create leaf；direct consumer C06-F01 可使用 public seam，
  但 C06-F01、runner/registry、HTTP、artifact/log 均不在该能力内。实现证据见
  [`workers/C01-F27.md`](workers/C01-F27.md) 与 [#1061](https://github.com/wcyws/xui/pull/1061)。
- C01-F03 `BackupControllerDB(dest)` 已提供打开中 WAL-mode Controller SQLite 的一致性快照，返回
  C27-F01 打包所需的目标路径；不包含 Restore、HTTP、Task/artifact 或 schema。
- Controller production migration composition test 已覆盖 Node migration 2005 与 `node_ssh_host_keys`；该测试
  集成只确认既有 composition 结果，不改变 schema、provider 或 production code，也不代表 PM02 provider 或
  C05-F02 已收口。
- runnable Controller、持久 SecretCodec 输入、HTTP/HTTPS、embedded SPA、真实命令与关停链已合入；精确
  行为只认 [`PRODUCT.md`](../../core/PRODUCT.md)、[`ARCHITECTURE.md`](../../core/ARCHITECTURE.md) 和代码。
- 不从本文件选择下一 Function。恢复时先查 active catalog、tracking issue、main 和代码，再建立一个最小
  Worker 任务；已完成 PR/commit/test 流水只去 GitHub、Git 或对应 `workers/` 文件查。

## 完成责任

PM00 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；只有已落实且
仍值得追溯的证据才保留，禁止继续在本文件堆 PR、Session、hash 和测试流水。
