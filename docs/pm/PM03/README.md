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

- 当前无 Active PM03 Worker；实时 lifecycle 以 tracking
  [#269](https://github.com/wcyws/xui/issues/269) 为准。
- `C05-F01` authenticated Dial、`C05-F02` minimal authenticated connection pool 与 `C05-F03`
  per-node eviction 已交付。C05-F02 精确消费 PM02 的持久 Node/Auth/HostKey providers；cache hit 不建物理
  连接，只有成功 publish 的 authenticated connection 计入 `connect_count`，未 publish/race loser 会关闭，
  manager shutdown 停止 publish 并幂等关闭全池。实现证据见
  [`workers/C05-F02-CONNECTION-POOL.md`](workers/C05-F02-CONNECTION-POOL.md) 与
  [#978](https://github.com/wcyws/xui/pull/978)。
- `C05-F04 Run(ctx, nodeID, command, stdin)` 已交付，成为 C05-F02 authenticated pool 的第一个
  production-capable consumer；实现证据见 [`workers/C05-F04-RUN.md`](workers/C05-F04-RUN.md) 与
  [#981](https://github.com/wcyws/xui/pull/981)。
- `C05-F05 RunStream(ctx, nodeID, command, sink)` 已交付：它复用同一 authenticated pool、每次新建独立
  session，通过 typed `stdout|stderr` callback 串行实时送达两流并返回完整分离 `CommandResult`；sink
  failure、取消、non-zero exit 与 provider 错误均保持安全 cause/lifecycle 边界。实现证据见
  [`workers/C05-F05-RUN-STREAM.md`](workers/C05-F05-RUN-STREAM.md) 与
  [#987](https://github.com/wcyws/xui/pull/987)。
- `C05-F06 Upload(ctx, nodeID, localPath, remotePath)` 已交付：它通过 C05-F02 pooled authenticated SSH
  为每次调用创建独立 SFTP client 与本地/远端 handles，上传到 exact remote path，并返回 bytes、duration
  与速度；copy/remote-close/取消失败保留 partial bytes 与稳定 `SSH_UPLOAD` phase error，不关闭 pooled
  connection。实现证据见 [`workers/C05-F06-UPLOAD.md`](workers/C05-F06-UPLOAD.md) 与
  [#1021](https://github.com/wcyws/xui/pull/1021)。仍有效的 catalog consumers 为
  C19-F02/C21-F06/C27-F04；本次均未接入。catalog 仍把旧 C07-F03 列为 Upload consumer，但 current
  PRODUCT 已裁决 Bootstrap 二进制由 Node 自下载并校验，C07-F03 已收敛为通过 Run 执行节点侧下载/校验；
  这是待 owning catalog 集成修正的非阻断漂移，不在 PM03 产品 PR 修改。
- `C05-F07 Download(ctx, nodeID, remotePath, localPath)` 已交付：它复用 C05-F02 pooled authenticated SSH
  与现有 `TransferResult`，先打开 exact remote source 再创建/截断 exact caller-owned local destination；
  copy/取消失败保留一致的 partial bytes 与稳定 `SSH_DOWNLOAD` phase/cause，任何失败都不关闭 pool。它为
  PM14 C27-F03 提供远端状态/备份文件下载，C27-F03 的另一 direct provider C05-F04 已交付；consumer 尚未
  接入。实现证据见 [`workers/C05-F07-DOWNLOAD.md`](workers/C05-F07-DOWNLOAD.md) 与
  [#1039](https://github.com/wcyws/xui/pull/1039)。最短 root chain 是
  C05-F02 → C05-F07 → C27-F03 → C26-F02 → C26-F01 → C02-F54。
- `C07-F04 InstallNodeLayout(plan)` 已交付，成为 `RunStream` 的首个上层 production consumer：它只消费本地
  最小 `NodeID` plan，通过一次 streamed command 幂等创建 PM01 current 的七项 XUI layout，并将 typed
  stdout/stderr 原样交给 caller sink；不创建 systemd unit 目录，也不上传、安装、启动服务或初始化状态。
  实现证据见 [`workers/C07-F04-INSTALL-NODE-LAYOUT.md`](workers/C07-F04-INSTALL-NODE-LAYOUT.md) 与
  [#990](https://github.com/wcyws/xui/pull/990)。C07-F05/F07 等其他 catalog consumer 仍未接入。
- `C07-F06 InitializeNodeState(plan)` 已交付：它只消费本 Function 私有的 exact `NodeID` 与已上传 agent
  binary path，通过一次 `RunStream` 安全构造并执行 `/usr/local/bin/xnode init --json`，原样转发 typed
  stdout/stderr，复用 PM01 `install.InitResult` 并验证 provider 返回的 NodeID 与请求严格相同。真实链为
  persisted Node/Auth/HostKey → C05-F02 pool → C05-F05 RunStream → C07-F06 → N00-F01；实现证据见
  [`workers/C07-F06-INITIALIZE-NODE-STATE.md`](workers/C07-F06-INITIALIZE-NODE-STATE.md) 与
  [#993](https://github.com/wcyws/xui/pull/993)。现有 `xnode init` 同时执行 detect/layout/state/agent/unit 是
  PM01 provider 的既有副作用；C07-F06 不代表 C07-F05 或完整 Bootstrap 已完成。agent unit 与 PRODUCT
  config-only 边界的漂移仍是 PM01 owning chain 的独立完整 Bootstrap blocker。
- `C07-F02 ProbeBootstrapEnvironment(ctx, nodeID)` 已交付，成为 `Run` 的第一个真实上层 production
  caller；它按固定顺序执行五个只读命令，复用 PM01 稳定 `EnvironmentReport`，只接受 Debian 12/13 与
  known arch，并保持安全错误与取消语义。实现证据见
  [`workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md`](workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) 与
  [#984](https://github.com/wcyws/xui/pull/984)。`C07-F09` 尚未实现，因此一键 Bootstrap 编排仍未闭环。
- `C07-F09` 现在已有 C07-F02/C07-F04/C07-F06 三个真实 provider，但其余冻结依赖仍须 fresh 核对；本次不宣称
  C07-F09 或后续 C02-F15/C26-F06 已实现。下一 Function 仍须 fresh 比较真实 consumer/provider 与当前依赖；keepalive、retry/backoff、health probe、
  dead-connection eviction、concurrent-miss coalescing 与 output limits 仍未冻结。

## 完成责任

PM03 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态，不在 current
重复保存 Session 身份、branch、hash、逐次 review 或测试流水。
