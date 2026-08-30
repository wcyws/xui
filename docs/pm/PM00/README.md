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

- 当前唯一 Active Worker 处理 [#974](https://github.com/wcyws/xui/issues/974)：在 PM02
  `pm02/c05-f02-host-key-provider` 精确 head `9b3bddc4a6a89a66bebeba41a60357af1c8ff211`
  上，只修复 PM00-owned `internal/controller/app/migrations_test.go` 对 Node migration 2005 的硬编码期望。
  branch 为 `pm00/c05-f02-host-key-migration-integration`，stacked PR target 必须保持 PM02 branch；本链不改
  production、PM02 资产或 Zcode，也不宣称 provider/C05-F02 收口。Role 活动状态以 fresh Session 与 GitHub
  tracking [#17](https://github.com/wcyws/xui/issues/17) 为准。
- runnable Controller、持久 SecretCodec 输入、HTTP/HTTPS、embedded SPA、真实命令与关停链已合入；精确
  行为只认 [`PRODUCT.md`](../../core/PRODUCT.md)、[`ARCHITECTURE.md`](../../core/ARCHITECTURE.md) 和代码。
- 不从本文件选择下一 Function。恢复时先查 active catalog、tracking issue、main 和代码，再建立一个最小
  Worker 任务；已完成 PR/commit/test 流水只去 GitHub、Git 或对应 `workers/` 文件查。

## 完成责任

PM00 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；只有已落实且
仍值得追溯的证据才保留，禁止继续在本文件堆 PR、Session、hash 和测试流水。
