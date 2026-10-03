# C03-F06 — Test persisted Node SSH readiness

任务：`C03-F06 TestNodeSSH(nodeID)`。

目标：在 Bootstrap 前，通过真实持久化 Node、Credential、SSH host-key trust、authenticated connection 与
remote command 链验证一个 Node 的 SSH 可用性。

包含的 Function IDs：仅 `C03-F06`。

输入/输出与调用接口：输入 `context.Context` 与 exact non-empty `nodeID`，不得 trim/normalize。注入窄
`Run(ctx, nodeID, command, stdin)` 与 `CloseConnection(nodeID)` seam；#1817 每次测试先 invalidate 旧cache/in-flight，close失败保错并停止，再依序以 nil stdin 执行固定只读命令 `true`、`uname`、
`cat /etc/os-release`，首次失败即停止。输出最小 typed `SSHTestResult`，只承载固定 DNS/connect/auth/command
阶段结果以及 `uname`、`/etc/os-release` stdout；不得判断 Bootstrap 支持矩阵或复制 C07-F02。

主要代码路径：`internal/controller/nodes/**`。真实 provider 链为
`C03-F06 -> C05-F04 Run -> C05-F02 GetConnection -> NodeRepo.Get / AuthResolver.ResolveAuth ->
C05-F01 Dial（callback 调用 HostKeyProvider.VerifyHostKey）`；direct consumer [C02-F13](c02-f13-handle-test-node-ssh.md) 已接入生产 HTTP。host-key 变化及legacy待确认沿cause保留 typed `SSHTrustRequired`，交HTTP安全409；[显式确认](c05-f02-host-key-provider.md)后仍需再次测试。新链证据与PM验收只见 [Node 添加与信任确认任务](node-onboarding.md)。

允许修改的代码路径：`internal/controller/nodes/**`。

允许修改的文档路径：本文件、`docs/pm/PM02/README.md`。

需要保持的错误/日志行为：已知 provider code `SSH_DNS`、`SSH_CONNECT`、`SSH_AUTH`、`SSH_RUN` 分别映射为
稳定 DNS/connect/auth/command phase，并保留底层 cause。未知 repository/credential/host-key/provider error
原样传播，不发明分类。cancel/deadline 保持可检测并停止后续命令。错误文本/context 不得泄露 credential、
secret、配置内容、stderr 或命令输出。

Reference 文件：无。

完成后如何证明行为：最小 input/dependency 检查；固定命令顺序、nil stdin、结果数据与各失败停止点；已知
四类 phase/cause 映射和不泄露；真实 repository + credential + host-key + in-process SSH 集成；只选当前合同
可稳定证明的最小 DNS/connect/auth/command/cancel negative controls；exact head fresh focused Go tests、gofmt
与 allowed-path diff。

修改链路、调用关系与数据流闭环：service 消费 C05-F03 失效与 C05-F04 执行窄 seam；integration 必须证明 persisted Node 的
CredentialRef 被解析、host key 被持久信任、认证连接执行三条固定只读命令并回传 typed result。

GitHub PM issue / Worker issue：PM tracking #38；Function Issue [#995](https://github.com/wcyws/xui/issues/995)；
branch `pm02/c03-f06-test-node-ssh`；PR [#996](https://github.com/wcyws/xui/pull/996)。

明确允许但尚未完成的技术债及退出条件：无。

## 原交付证据

- PR [#996](https://github.com/wcyws/xui/pull/996) 已合并为 `523a30308dbad7cdfa80255b456d35c354f3c1c1`；原修复 commit `9e695ffa71e46388ecd81570e88db76cd427a680` 的实现及验证证据如下。
- 修改路径仅为 `internal/controller/nodes/test_ssh.go`、`internal/controller/nodes/test_ssh_test.go` 与
  `internal/controller/nodes/test_ssh_integration_test.go`。
- Fresh 验证：`gofmt`、`go test -count=1 ./internal/controller/nodes` 与
  `go test -race -count=1 ./internal/controller/nodes` 通过；`git diff --cached --check` 通过。
- 行为证据：固定以 nil stdin 依次执行 `true`、`uname`、`cat /etc/os-release`，首错停止并返回两份原始
  stdout；非空带首尾空白的 opaque nodeID 按原值传递；真实 integration 以 migration 后持久化 Credential/Node，经过 `C03-F06 -> C05-F04 Run ->
  GetConnection -> NodeRepo.Get -> AuthResolver.ResolveAuth -> HostKeyProvider.VerifyHostKey -> Dial`，核对
  host-key 持久化、单次 SSH handshake 与三次 remote exec。
- 错误证据：`SSH_DNS`、`SSH_CONNECT`、`SSH_AUTH`、`SSH_RUN` 分别稳定映射 `dns`、`connect`、`auth`、
  `command` phase 并保留 cause；未知 provider error 原样传播；取消/deadline 可检测并停止后续命令；错误
  文本/context 不包含 credential、secret、配置、stderr 或命令输出。

不在本任务处理：`internal/controller/sshtransport/**`、credential/store provider、Bootstrap、C02-F13 handler、
PM01 agent/systemd、catalog/core/status；C05-F06、C07-F03 或任何其他 Function；retry、keepalive、health、
eviction、coalescing、output limit、fallback。上述为原交付范围；#1817 的 catalog 直接 callee 为 C05-F03/C05-F04；C04-F04/C05-F01 是经过 pool 的间接依赖。

文档整理：本文件保存冻结合同与 Ready 证据；Worker 同步本文件和 PM02 README，删除完全作废内容，不把
普通流水追加进 current。

上下文规则：遵守 `docs/README.md` 唯一启动链；Worker 只以本文件为 Role current，不读取历史。

文档冲突：无；若 current/代码出现会改变关键行为的冲突，立即报 PM02，不自行猜测。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
