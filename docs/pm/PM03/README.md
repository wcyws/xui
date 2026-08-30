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

- `C05-F02` 已冻结并进入唯一 Codex Worker 派发链：Worker Issue
  [#977](https://github.com/wcyws/xui/issues/977)，唯一分支 `pm03/c05-f02-connection-pool`，任务合同见
  [`workers/C05-F02-CONNECTION-POOL.md`](workers/C05-F02-CONNECTION-POOL.md)。只有正式 Worker Session
  通过 Active gate 后才计为 Active；实时 lifecycle 以 tracking
  [#269](https://github.com/wcyws/xui/issues/269) 为准。
- `C05-F01` authenticated Dial 与 `C05-F03` per-node connection eviction 已合入；不据此声称连接池、
  keepalive、SFTP 或 Bootstrap 已闭环。细节按需查对应 Worker、PR 和代码。
- `C05-F02` 通过 PM02 的 C01-F07/credential provider 获取真实 endpoint/auth/trust source。产品已裁决首次 key 自动保存、变化时自动替换
  并继续连接；PM03 只消费该持久 provider，不自建临时 map、known-hosts 或第二套存储。完整行为见
  [`PRODUCT.md`](../../core/PRODUCT.md#ssh-节点身份自动持久化)。
- C05-F02 连接池仍须保留这些工程边界：operation context 透传到 Node/Auth/Dial；连接成功 publish 后才转为 pool ownership，未 publish 或被替代的连接必须关闭；`connect_count` 只计成功 publish 的新 authenticated physical connection，cache hit、失败/取消或竞争后未 publish 都不计；caller cancellation 只结束自己的等待，不能关闭已发布给其他 caller 的连接；manager shutdown 停止新 publish、detach 并幂等关闭全部连接，等待 manager-owned goroutine 退出，再由 PM00 process lifecycle 消费唯一 Close seam。具体 health probe、keepalive、retry/backoff 和 concurrent-miss coalescing 尚未冻结，不得从 lock/map 偶然行为推断。
- 当前尚无下游 production caller；本切片只建立 trust → authenticated Dial → pool publish seam，供
  C05-F04…C05-F10 后续消费，不宣称 SSH 用户链闭环。

## 完成责任

PM03 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态，不在 current
重复保存 Session 身份、branch、hash、逐次 review 或测试流水。
