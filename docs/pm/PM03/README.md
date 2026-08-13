# PM03 — SSH Transport & Node Bootstrap

- 建议波次：Wave 2
- 范围规模：20 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。

## 边界

**负责：**
- `internal/controller/sshtransport`
- `internal/controller/bootstrap`
- `internal/controller/httpapi/bootstrap`

**不负责：**
- 节点业务对象建模
- Xray 配置编译
- 系统运维与 DD

## 输入与交付

**主要输入：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

**主要交付：**
- 实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **SSH 连接、执行与 SFTP** — C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10
2. **Bootstrap 计划与阶段** — C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09
3. **Bootstrap REST adapter** — C02-F15

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F15 |
| C05 | 10 | C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10 |
| C07 | 9 | C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

**主要调用方：** PM13(11), PM12(7), PM14(7), PM07(6), PM02(4)

**主要被调用方：** PM00(3), PM02(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 提供 `CredentialRef` / `AuthMaterial`，PM03 不读取 Controller Repository 细节。
- PM03 提供 `Dial/Run/Ping` interface，PM02 的连接测试直接消费。
- 两个 PM 可从各自 Repository/transport 基础并行开始。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Bootstrap 安装结果 | `XTLS/Xray-install` | 观察目录、systemd 和安装幂等；SSH transport 自行实现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C05-F01` — `Dial(ctx, endpoint, auth)`
2. `C05-F03` — `CloseConnection(nodeID)`
3. `C05-F02` — `GetConnection(nodeID)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

### C05-F01 Reviewer handoff（Issue #181）

`C05-F01` 的最小实现合同已由
[`REVIEW_2026-08-11_C05_F01_SSH_DIAL.md`](../../core/REVIEW_2026-08-11_C05_F01_SSH_DIAL.md)
冻结：只实现 context-aware DNS/TCP + authenticated SSH Dial、mandatory injected
host-key verifier、PM03-owned password/private-key signer construction、stable
`SSH_DNS/SSH_CONNECT/SSH_AUTH` cause chain，以及 caller-owned/idempotently closeable
`SSHConnection`。本切片使用唯一 `golang.org/x/crypto/ssh v0.53.0` dependency，
不启动 keepalive，不实现 C05-F02/F04、pool、Run、SFTP 或 bootstrap。

C05-F01 已由 Supervisor 按 accepted head
`030848e77fc27a710bf9627eccd5312198ff8890` 合并；PR #185 的 merge commit 为
`b07575281965d76ee546663eb0b81b2e710101c4`，Issue #184 已随合并关闭。Worker
Session `019ff052-f358-7da1-ac9c-2662f4cf430a` 已归档且不在 PM03 Active list；
远端产品分支 `pm03/c05-f01-ssh-dial-184` 已删除。merged main 上 focused test
`go test -count=1 ./internal/controller/sshtransport` 通过（`ok ... 0.241s`）。
本轮只做 PM03 docs-only post-merge closeout，不启动 Worker 或下一 Function；
Supervisor 负责 closeout PR 合并及最终 PM/worktree/local-branch cleanup。C05-F02
仍需 production Node endpoint、CredentialRef、host-key trust source 与 pool
ownership 合同，不能用 insecure default、隐藏 map 或 fake provider 绕过。

### C05-F02 Reviewer handoff（Issue #188）

[`REVIEW_2026-08-11_C05_F02_CONNECTION_POOL_SEAMS.md`](../../core/REVIEW_2026-08-11_C05_F02_CONNECTION_POOL_SEAMS.md)
已确认缺失的 production edge 是 `C05-F02→C01-F07`；该 edge 与 PM02 C01-F07 现均已
合入。C05-F02 后续必须消费 Node 的 exact endpoint和
`CredentialRef`、C04-F04、C05-F01与 mandatory trust provider。PM03拥有 pool、
keepalive、per-node C05-F03 eviction/Close和 connection ownership；`connect_count`
只计成功纳入 pool 的新 authenticated connection，cache hit/failed attempt不计且不
持久化。现有 requirements/code 尚不足以冻结 host-key persistence shape、health probe、
keepalive阈值、`GetConnection(nodeID)` context ownership、concurrent dial
cancellation/coalescing、retry或 whole-pool shutdown API，
因此不得启动 C05-F02 Worker或发明 map/goroutine/config/schema。

post-C01-F07 收敛见
[`REVIEW_2026-08-13_C05_F02_POST_C01_F07.md`](../../core/REVIEW_2026-08-13_C05_F02_POST_C01_F07.md)：
下一唯一 implementation leaf 改为 PM03 `C05-F03 CloseConnection(nodeID)`，只实现 exact
Node cached connection 的 atomic eviction、保护外幂等 Close 与 focused concurrent/error
proof；不实现 publish/Dial/keepalive/health/connect_count/event wiring或 whole-pool shutdown。
C05-F02 仍需用户先裁决首次 host-key enrollment 与 key/endpoint变化后的 re-accept规则。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C05-F01 与 C05-F03 均已合并到 `main`。C05-F03 accepted product head
  `bb41786a18321f42dbe77ab7e58b837139331c78`、Ready head
  `43f4efaed49dfaf62389738d844083ef8fa65fac` 已由 PR
  [#294](https://github.com/wcyws/xui/pull/294) 以 merge commit
  `8979f8e0952d31efb235650496152ed2114d66f2` 合入；Worker Issue
  [#270](https://github.com/wcyws/xui/issues/270) 已 completed/closed。PM03 Session
  `019ff9c9-39a8-7d50-99b9-e206fb92468a`（`gpt-5.6-sol / medium`）已在
  `uid=0(root)`、`HOME=/root`、独立 worktree
  `/root/.codex/worktrees/ee15/xui`、baseline
  `HEAD == main == origin/main == 7b24f2dcbcf8d0be53bf8f8c57bc7beb985daeab`、GitHub
  `wcyws` admin/push 权限下完成启动自验。
- 当前任务：仅完成 C05-F03 post-merge docs/GitHub lifecycle closeout；PM tracking
  [#269](https://github.com/wcyws/xui/issues/269) 保持开放。没有 Active Worker，不启动 Worker、
  不选择下一 Function；closeout PR 交 Supervisor 后等待合并与 PM lifecycle 回收。
- 已完成能力：context-aware SSH Dial, password/private-key auth, mandatory host-key verifier,
  staged DomainErrors, caller-owned idempotent Close，以及 C05-F03 exact per-Node atomic cache
  eviction + lock-outside idempotent Close；missing/repeated/concurrent close no-op，close error
  保留 cause 且 connection 永久保持 evicted。
- 阻塞/待协作：C05-F02 仍缺用户对 Node 首次 host-key enrollment 与 key/endpoint 变化后
  re-accept 规则的产品裁决；裁决后再冻结 PM02 concrete trust contract 与 PM03 health/
  keepalive/context ownership/concurrency/whole-pool lifecycle 最小合同。C05-F03 已完成，
  不用 fake/no-op provider 绕过该 C05-F02 blocker。
- 生命周期：Worker Session `019ff9cd-1f6a-7a21-a3fd-3faa8e8e425f`
  （`gpt-5.6-luna / max`）曾在 `uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、
  unrestricted/full access、approval `never`、独立 worktree
  `/root/.codex/worktrees/b5eb/xui`、baseline
  `430ac52483922bafd7517817308e2e9de83ad64b`（parent
  `7b24f2dcbcf8d0be53bf8f8c57bc7beb985daeab`）下通过启动验收；完成后已 clean
  detach 到 product commit、停止并归档；正式 task 列表已核实无 Active Worker。PM03 只保留
  本 docs-only closeout Session，交 Supervisor 后不启动下一 Worker。

## C05-F03 Worker handoff — Issue #270

任务说明：[`workers/C05-F03-CLOSE-CONNECTION-270.md`](workers/C05-F03-CLOSE-CONNECTION-270.md)。
Worker 只允许修改 `internal/controller/sshtransport/**` 与自己的任务说明/Issue/PR 证据；
PM 维护本 README 与 tracking #269。Worker product commit 是
`bb41786a18321f42dbe77ab7e58b837139331c78`，唯一产品 PR 是
[#294](https://github.com/wcyws/xui/pull/294)，已以 merge commit
`8979f8e0952d31efb235650496152ed2114d66f2` 合入 `main`。实际 Worker diff 仅新增
`internal/controller/sshtransport/manager.go`、`manager_test.go` 并更新自己的 note；PM 启动/
Ready 状态在本 README。PM fresh `go test -count=1 ./internal/controller/sshtransport` PASS
（`ok ... 0.219s`），Supervisor merged-main `go test -count=1
./internal/controller/sshtransport` 亦 PASS；PR metadata 为 MERGED，Issue #270 closed，代码审查
0 findings。未实现 C05-F02 trust/publish/keepalive/concurrent dial/whole-pool shutdown、
C05-F04、Run 或 SFTP。

## C05-F01 Worker handoff — Issue #184

已归档且不在 PM03 Active list 的 Worker Session 是
`019ff052-f358-7da1-ac9c-2662f4cf430a`，曾向 PM03 Session
`019ff04e-4edf-73e1-96ad-65233ab3b915` 汇报，正式分配为
`gpt-5.6-luna / max`。该 Worker 曾在
`remote-ssh-codex-managed:wcyws` 的独立 worktree
`/home/wcyws/.codex/worktrees/f0f7/xui` 中运行，运行时 Linux 身份为
`uid=1001(wcyws) gid=0(root)`，`HOME=/home/wcyws`、
`CODEX_HOME=/home/wcyws/.codex`；`sudo -n id` 已验证返回 root，文件系统为
unrestricted，approval policy 为 `never`。remote-root 的含义是可验证可用的
sudo root/full access，不是切换 Linux 用户或借用 root 用户的 Codex
HOME/CODEX_HOME/auth/quota；该 Worker 使用的 `wcyws` 身份保持独立状态。

启动基线为 `HEAD == origin/main ==
66e709fab6cb96c0bfcc66a2bceb8793947bd087`，实现提交为
`0cc4eab155ea133d3256ce5f60e8198803510aa7`，最终 accepted head 为
`030848e77fc27a710bf9627eccd5312198ff8890`。GitHub Function Issue
[#184](https://github.com/wcyws/xui/issues/184) 已关闭，冻结合同与 Reviewer 记录为
[#181](https://github.com/wcyws/xui/issues/181)；产品 PR
[#185](https://github.com/wcyws/xui/pull/185) 已以 merge commit
`b07575281965d76ee546663eb0b81b2e710101c4` 合并。远端产品分支已删除。

实现路径严格限定为 `internal/controller/sshtransport/**`、`go.mod`、`go.sum`
及 focused tests；本次没有修改 credentials/errors 契约或任何相邻 PM 路径。
数据流为：`Endpoint + AuthMaterial + mandatory HostKeyVerifier` → 输入/依赖
校验与 password/private-key auth 构造 → `net.Dialer.DialContext` → 带 caller
context 的 SSH handshake watcher + `ssh.NewClientConn` → `ssh.NewClient` →
caller-owned、并发安全、幂等 `SSHConnection.Close`。错误阶段保持
`SSH_DNS`/`SSH_CONNECT`/`SSH_AUTH`，仅携带 `event`、`phase`、`host`、decimal
`port` context 并保留 cause；没有 secret/key logging、keepalive、pool、Run、
SFTP 或 bootstrap。

Worker task note：[`workers/C05-F01-SSH-DIAL-184.md`](workers/C05-F01-SSH-DIAL-184.md)。
