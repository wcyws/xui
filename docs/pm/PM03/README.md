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

C05-F01 Worker implementation/remediation and PM fixed-head review are complete.
Worker Session `019ff052-f358-7da1-ac9c-2662f4cf430a` is archived and absent from
the PM03 Active list. PR #185 is Ready for the Supervisor final gate and remains
open/non-draft/clean/unmerged; Issue #184 remains open. No Worker archive or Ready
handoff is pending. Do not start another Worker or claim Supervisor
acceptance/merge. Supervisor owns final merge, Issue #184, branch/worktree, and PM
lifecycle. C05-F02 仍需 production Node endpoint、CredentialRef、host-key trust
source 与 pool ownership 合同，不能用 insecure default、隐藏 map 或 fake provider
绕过。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C05-F01 Worker implementation/remediation and PM fixed-head review complete; Worker Session `019ff052-f358-7da1-ac9c-2662f4cf430a` is archived and absent from the PM03 Active list; PR #185 is Ready for the Supervisor final gate (open/non-draft/clean/unmerged); Issue #184 remains open; no Worker archive or Ready handoff is pending
- 当前任务：`pm03/c05-f01-ssh-dial-184` / Issue #184
- 已完成能力：context-aware SSH Dial, password/private-key auth, mandatory host-key verifier, staged DomainErrors, caller-owned idempotent Close
- 阻塞/待协作：C05-F01 无启动 blocker；C05-F02 仍缺 production host-key trust source 与 pool integration contract
- 当前 immutable head：`08f0dde85755a7e11f32a7ccf6f25748b680595a`
- 生命周期：post-archive closeout recorded; do not start another Worker or claim Supervisor acceptance/merge; Supervisor owns final merge, Issue #184, branch/worktree, and PM lifecycle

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

基线为 `HEAD == origin/main ==
66e709fab6cb96c0bfcc66a2bceb8793947bd087`，实现分支唯一为
`pm03/c05-f01-ssh-dial-184`。实现提交为
`0cc4eab155ea133d3256ce5f60e8198803510aa7`。GitHub Function Issue 为
[#184](https://github.com/wcyws/xui/issues/184)，冻结合同与 Reviewer 记录为
[#181](https://github.com/wcyws/xui/issues/181)；本分支只对应一个
Ready/non-draft/clean/unmerged PR：[#185](https://github.com/wcyws/xui/pull/185)。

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
