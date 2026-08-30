# PM03 — SSH Transport & Node Bootstrap

本文件只保存 PM03 的领域边界和仍会消费的 current。Function、points 与调用边按需查询
[`active_function_ownership.csv`](../../catalog/active_function_ownership.csv) 和
[`active_call_edges.csv`](../../catalog/active_call_edges.csv)；已完成任务的细节在 `workers/`、GitHub 与 Git，
其中旧启动提示和状态不再执行。

## 负责

- SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap；
- `internal/controller/sshtransport`、`internal/controller/bootstrap` 与
  `internal/controller/httpapi/bootstrap`。

不负责 Node/Credential 数据建模、Xray 编译、系统运维或 DD。

## 协作

- 消费 PM00 task/result、PM01 Node layout、PM02 endpoint/auth/host-key trust source。
- 向其他 PM 提供小型 `Dial/Run/SFTP` 与 Bootstrap 接口；不直接读取 PM02 Repository，也不自建第二套
  host-key 数据或进程内隐藏 registry。
- Reference 仅在具体安装行为需要时查 `XTLS/Xray-install`；SSH transport 仍由本项目实现。

## Current

- `C07-F02 ProbeBootstrapEnvironment` 已从 fresh `origin/main` 冻结为当前唯一 Active task，Worker issue
  [#983](https://github.com/wcyws/xui/issues/983)，branch `pm03/c07-f02-probe-bootstrap-environment`；正式
  Worker Session 与 PR lifecycle 以 tracking [#269](https://github.com/wcyws/xui/issues/269) 为准。
- `C05-F01` authenticated Dial、`C05-F02` minimal authenticated connection pool 与 `C05-F03`
  per-node eviction 已交付。C05-F02 精确消费 PM02 的持久 Node/Auth/HostKey providers；cache hit 不建物理
  连接，只有成功 publish 的 authenticated connection 计入 `connect_count`，未 publish/race loser 会关闭，
  manager shutdown 停止 publish 并幂等关闭全池。实现证据见
  [`workers/C05-F02-CONNECTION-POOL.md`](workers/C05-F02-CONNECTION-POOL.md) 与
  [#978](https://github.com/wcyws/xui/pull/978)。
- `C05-F04 Run(ctx, nodeID, command, stdin)` 已交付，成为 C05-F02 authenticated pool 的第一个
  production-capable consumer；实现证据见 [`workers/C05-F04-RUN.md`](workers/C05-F04-RUN.md) 与
  [#981](https://github.com/wcyws/xui/pull/981)。当前仍无真实上层 production caller，不宣称 SSH 用户链闭环。
- 当前任务把 `C05-F04 Run` 接入 Bootstrap 环境探测，复用 PM01 稳定 `EnvironmentReport`；不实现其他
  C07 Function。keepalive、retry/backoff、health probe、dead-connection eviction 与 concurrent-miss
  coalescing 仍未冻结。

## 完成责任

PM03 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态，不在 current
重复保存 Session 身份、branch、hash、逐次 review 或测试流水。
