# C03-F01 — CreateNode(input) / Issue #311

任务：实现 PM02 C03-F01 `CreateNode(input)`，保持唯一调用链
`C02-F09 HandleCreateNode -> C03-F01 CreateNode -> C01-F06 NodeRepo.Create`。

目标：校验最小节点创建输入，生成一次本地 opaque Node ID，调用 caller-owned
Node repository exactly once，并原样返回 repository 返回的 `Node`。

包含的 Function IDs：C03-F01。

输入/输出与调用接口：

- `CreateNodeInput{Alias, Host, Port, Credential}`，输出 `Node`。
- `NodeCreatorRepository.Create(context.Context, Node) (Node, error)` 是唯一
  persistence seam；输入映射为 `Alias/Host/SSHPort/CredentialID`。
- service 不拥有 DB、TxRunner、migration、HTTP 或远端连接生命周期。

主要代码路径：

- `internal/controller/nodes/create.go`
- `internal/controller/nodes/create_test.go`
- `internal/controller/nodes/create_integration_test.go`
- 本任务文件与 `docs/pm/PM02/README.md`

需要保持的错误/日志行为：

- nil context、空/首尾空白 alias/host/credential、port 非 `1..65535` 在
  ID/repository 前停止；nil/typed-nil repository 与缺失 ID generator 也在
  ID 前停止。
- valid path 只生成一次 opaque ID、只调用一次 repository；ID/repository
  failure 返回 zero `Node` 并保留 cause。
- 成功返回 repository 的 exact `Node`；`NODE_CREATED` 仅记录 opaque
  `node_id`/`credential_id` 等上下文，不记录 alias/host。
- 不做 DNS/IP reachability、SSH、deploy、Probe、Snapshot、retry 或 shared ID
  abstraction。

Reference 文件：无。以 Issue [#311](https://github.com/wcyws/xui/issues/311)、
PM tracking [#38](https://github.com/wcyws/xui/issues/38)、C01-F06/C01-F07
已合入的 repository contract 和现有 PM02 service 风格为准。

完成后如何证明行为：

- fake repository：success/exact entity、invalid/dependency/ID/repository
  stop points、call counts 与 causes；
- real `OpenControllerDB -> RunControllerMigrations -> credential repository
  create -> C03-F01 -> C01-F06 -> close/reopen -> C01-F07`；
- focused nodes/store/app tests、`gofmt`、`git diff --check`、allowed-path
  audit；不运行 broad/full、race、vet、coverage 或 security 矩阵。

修改链路、调用关系与数据流闭环：`CreateNodeInput -> validate -> one local
opaque ID -> one Node entity -> C01-F06 Create -> exact returned Node -> safe
NODE_CREATED log`。C01-F06 继续拥有 Node entity、timestamps、credential FK、
caller-owned DB/TxRunner 与 persistence；C01-F07 仅用于 close/reopen read proof。

GitHub PM issue / Worker issue：tracking [#38](https://github.com/wcyws/xui/issues/38)；
Worker [#311](https://github.com/wcyws/xui/issues/311)。

PM/Worker 启动证据：

- Worker Session `019ffa5c-3693-7061-aacb-e4f83e8fe0b1`，`gpt-5.6-luna` /
  reasoning `max`，启动时 live `active` 且完全访问；terminal Standards 等待阶段
  以 `systemError` 结束，当前不再是 Active Worker；
- worktree `/root/.codex/worktrees/ca75/xui`，唯一分支
  `pm02/c03-f01-create-node-311`，baseline
  `d546eda0d19b8821c4e4643a4d93fd67bd71d2da`，fresh `origin/main` 同值；
- root/uid 0，`HOME=/root`，`CODEX_HOME=/root/.codex`，filesystem
  unrestricted。

当前状态：Worker lifecycle blocker / RED。实现与 focused nodes/store/app tests、gofmt、
diff/path audit 已 GREEN；首轮 Spec review 的唯一 call-count evidence gap 已在同一 PR 修复，
terminal Spec re-review PASS。唯一 Draft PR [#312](https://github.com/wcyws/xui/pull/312)
与 `origin/pm02/c03-f01-create-node-311` 保持 OPEN，clean local/remote/PR head 均为
`85549b72c62d833952a6e60c6798d4cfdbe94204`。Worker Session 在等待 terminal Standards
终态时以 `systemError` 结束，exact error 为 `Selected model is at capacity. Please try a
different model.`；terminal Standards、PM fixed-head acceptance 与 Draft→Ready 尚未完成。
Supervisor 随后授权的唯一有界同 Session 恢复 turn
`019ffa74-1639-7a40-a0fc-62d4640812ab` 在约 4.5 秒后再次以完全相同的
model-capacity `systemError` 失败，从未恢复为 live `active`；该恢复额度已用尽。
按 lifecycle 规则继续保全现有 branch/worktree，不再恢复、不创建替代 Worker、不合并、
不转 Ready、不启动相邻 Function。
