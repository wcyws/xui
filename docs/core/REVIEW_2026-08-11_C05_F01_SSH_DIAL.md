# C05-F01 SSH Dial transport contract review

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

- Reviewer Session: `019ff045-aae7-7182-9004-0736a642c18e`
- GitHub: [Issue #181](https://github.com/wcyws/xui/issues/181)
- Baseline: `main == origin/main == 1586796cd3728c2f5b1da2afbb0c590a2fec029c`
- Function: PM03 `C05-F01 Dial(ctx, endpoint, auth)`

## 检查范围

- C05-F01 的 endpoint/auth 输入、transport dependency、连接 ownership、host-key、取消/超时、认证构造、错误阶段和最小测试；
- 直接相邻的 C05-F02/C05-F04 只用于确认边界，不在本切片实现；
- 已合入的 PM02 `AuthMaterial`/`ResolveAuth`、Node endpoint fields、active ownership/call edges 和 `go.mod`。

未读取 Reference repository。仅针对 Go SSH library 行为核对了官方
[`golang.org/x/crypto/ssh`](https://pkg.go.dev/golang.org/x/crypto/ssh) 文档与
`v0.53.0`（upstream commit `45460e079737ecb64f30d79d3d6fc2914494fa66`）的
`go.mod`、`ssh/client.go`、`ssh/client_auth.go`、`ssh/keys.go`：
`ClientConfig.Timeout` 和 `ssh.Dial` 只约束 TCP 建连；`NewClientConn` 要求非 nil
host-key callback，完成认证 handshake，并在失败时关闭传入的 `net.Conn`；
`ParsePrivateKey` 返回 signer，encrypted key 在当前无 passphrase contract 下失败。

## 结论

C05-F01 已具备最小真实实现条件。唯一下一切片是一个 PM03 Worker，仅实现
`internal/controller/sshtransport` 下的 Dial primitive、focused tests，并把
`golang.org/x/crypto/ssh v0.53.0` 加为 direct dependency。该版本支持当前 Go
1.25，且与仓库既有 `golang.org/x/sys v0.46.0` 对齐；不需要为本切片升级
`x/sys` 或引入第二个 SSH/SFTP library。

本切片不是 Node→Credential→SSH 产品闭环。C05-F02 仍需把 Node endpoint、
CredentialRef、ResolveAuth 与连接池接起来；C05-F04、Run/SFTP/bootstrap 均保持
未实现。

## 冻结 Go seam

允许 PM 在同包内按清晰性拆文件，但 public contract 保持以下形状：

```go
type Endpoint struct {
    Host           string
    Port           int
    ConnectTimeout time.Duration
}

type HostKeyVerifier func(
    hostPort string,
    remote net.Addr,
    algorithm string,
    marshaledKey []byte,
) error

type Dialer struct {
    // unexported verifier and test-only replaceable network dial seam
}

func NewDialer(verify HostKeyVerifier) *Dialer

func (d *Dialer) Dial(
    ctx context.Context,
    endpoint Endpoint,
    auth credentials.AuthMaterial,
) (*SSHConnection, error)

type SSHConnection struct {
    // unexported *ssh.Client and close state
}

func (c *SSHConnection) Close() error
```

- `Endpoint` 只含本次使用的 exact host、port 和 connect timeout；不携带 Node
  ID、CredentialRef、repository、pool、keepalive 或 command state。
- `Host` 必须 non-empty、非全空白且无首尾空白；`Port` 为 1..65535；
  `ConnectTimeout` 必须大于零。用 `net.JoinHostPort` 形成唯一地址，不能自行
  拼接或改写 host，因此 hostname、IPv4、IPv6 都保持 exact 输入。
- `AuthMaterial.Username` 同样 exact 使用且必须 non-empty、无首尾空白；
  `Password` 与 `PrivateKey` 必须恰好一个 non-empty。Dial 不 ResolveAuth、
  不读 CredentialRef/DB、不 trim 输入，也不保留或记录认证材料。
- password 使用 `ssh.Password(string(auth.Password))`；private key 只用
  `ssh.ParsePrivateKey(auth.PrivateKey)` + `ssh.PublicKeys(signer)`。不支持本合同
  无法表达的 encrypted-key passphrase、agent、keyboard-interactive、certificate
  discovery 或多认证 fallback。
- `HostKeyVerifier` 是 mandatory dependency。transport 把 SSH callback 收到的
  host:port、remote address、algorithm 和 `key.Marshal()` 交给它；nil/typed-nil
  verifier 在任何网络调用前失败。不得在 production 使用
  `ssh.InsecureIgnoreHostKey`、静默接受、自动 TOFU、写 known_hosts 或发明 Node
  host-key persistence。真正的 trust-source/persistence 仍是 C05-F02 之前需由
  后续产品合同解决的 integration blocker。
- `golang.org/x/crypto/ssh` 类型不越过 `internal/controller/sshtransport` public
  seam。PM02 继续只拥有 `AuthMaterial`，不 import SSH library 或构造 signer。

## 建连、取消和 ownership

1. 先验证 input/dependencies并构造唯一 auth method；private-key parse failure 不
   打开网络。
2. 使用 `net.Dialer{Timeout: endpoint.ConnectTimeout}.DialContext(ctx, "tcp",
   address)` 完成 DNS/TCP。不得使用无 context 的 `ssh.Dial`。
3. TCP 成功后用 `ssh.NewClientConn(raw, address, config)` handshake，再立即用
   `ssh.NewClient` 构造 client。handshake 期间监听 `ctx.Done()` 并关闭 raw conn；
   成功 transfer 前必须停止并确认 watcher 已退出，再复查 `ctx.Err()`，避免
   “返回成功后 watcher 关闭新 connection”的 race。若取消/截止触发，以
   `ctx.Err()` 作为可 `errors.Is` 的 cause，而不是只暴露关闭 socket 的文本。
4. raw connection 在 Dial 成功前归 Dialer 所有；任何 TCP 后失败都必须关闭。
   `NewClientConn` 当前也会在 handshake failure 关闭 raw conn，但 XUI contract
   不把 cleanup ownership 依赖成库的隐含副作用。
5. 成功后 ownership 恰好一次转给 `SSHConnection`，再由直接 caller 持有或明确
   转交未来 C05-F02 pool。`Close` 必须 nil-safe、并发安全、幂等，底层 client
   至多关闭一次并稳定返回首次 close result；连接不设 finalizer或全局 registry。

`ConnectTimeout` 只约束 DNS/TCP 建连；caller context/deadline 约束整个 Dial，
包括 handshake。不得把 `ClientConfig.Timeout` 误报为 handshake timeout，也不在
本切片增加第二个 handshake timeout/retry policy。

## Keepalive 裁决

C05-F01 **不启动 keepalive goroutine**。原始 planning 的“建立连接并启动
keepalive”在当前最小边界中收敛为“返回可由 owner 管理的 authenticated
connection”：interval、failure threshold、reconnect、pool eviction 与 goroutine
lifecycle 都属于未来 C05-F02 connection ownership。现在启动 keepalive 会让一次
Dial 偷带长期 pool policy并制造无法正确停止的后台状态。

若未来 C05-F02 证明需要 keepalive，它只能由 pool ownership 启停，并在
connection Close/evict 时终止；不回写 C05-F01、不新增第二个 Dial loop。

## Stable errors

operation 固定为 `sshtransport.Dial`。input/dependency error 使用既有
`invalid`/`unavailable` code，context `phase=input|dependencies`，且网络零调用。
运行期使用原始合同的三个 stable code（同时作为 phase 值）：

| Code / phase | 精确范围 |
|---|---|
| `SSH_DNS` | `DialContext` 返回可 `errors.As` 为 `*net.DNSError` 的 resolver failure，且 caller context 尚未取消/截止 |
| `SSH_CONNECT` | 其余 DNS/TCP connect failure、connect timeout，或该阶段的 caller cancellation/deadline |
| `SSH_AUTH` | auth method/signer construction、host-key rejection、SSH negotiation/handshake/authentication failure，或该阶段的 caller cancellation/deadline |

每个 staged error 使用 `errors.DomainError`，保留原始 cause；context 只带
`event=SSH_DIAL`、上述 `phase`、safe `host` 和 decimal `port`。caller cancel/deadline
必须让 `errors.Is(err, context.Canceled|DeadlineExceeded)` 成立。不得按 error text
细分 authentication、host-key、protocol 或 cipher failure，也不得把 username、
password、private key、signer、server key bytes或完整 AuthMaterial 放入 error/log。
DialContext 返回后先检查 `ctx.Err()`，再检查 `*net.DNSError`，从而让取消/截止的
classification 不依赖 resolver/platform 的包装细节。

## Focused deterministic proof

PM 自行选择最简 test layout，但必须证明：

1. 一个 package-external caller test 以 in-process TCP SSH server 分别走通 password
   和 unencrypted private-key auth，验证 exact host/port/username、mandatory fixed
   host-key verification、返回 connection 可用且 caller Close；不访问真实主机。
2. table-driven unit proof 覆盖 invalid endpoint、exclusive auth、nil verifier、
   malformed/encrypted private key，并证明它们网络零调用且不泄漏材料。
3. injected network failures稳定分类 `*net.DNSError`→`SSH_DNS`、refused/timeout→
   `SSH_CONNECT`；local stalled handshake 的 context cancel/deadline及时返回
   `SSH_AUTH`、保留 context cause并关闭 raw conn。
4. host-key reject和server auth reject均为 `SSH_AUTH`并保留原 cause；失败不返回
   connection。成功 transfer后 Close 并发/重复调用时底层 close至多一次且返回
   稳定结果。

只运行 `internal/controller/sshtransport` focused test、必要的 package-external
caller test、`gofmt -l` 和 `git diff --check`。不要求真实 host、全仓测试、race/coverage/
security matrix、Run/SFTP/pool/bootstrap integration或无关 package验证。

## Adopted / rejected

Adopted:

- official `golang.org/x/crypto/ssh v0.53.0` as the sole SSH transport library;
- `net.Dialer.DialContext` + `ssh.NewClientConn` + `ssh.NewClient` for context-aware
  ownership and handshake;
- mandatory injected host-key verification without leaking SSH-library types;
- PM03-only signer construction and caller-owned, idempotently closeable connection.

Rejected:

- `ssh.Dial`, because its timeout covers TCP only and it cannot cancel handshake from
  the supplied context;
- `ssh.InsecureIgnoreHostKey`, implicit TOFU, known_hosts writes or invented Node schema;
- keepalive/retry/reconnect/pool policy in C05-F01;
- encrypted-key passphrase, agent, keyboard-interactive, auth fallback, SFTP/Run/bootstrap;
- `v0.54.0` for this slice because it forces an unrelated `x/sys` v0.47.0 uplift while
  v0.53.0 already supplies the required API on Go 1.25 and matches current v0.46.0.

## Catalog / blocker / next step

Function ownership, points and call edges do not change, so catalogs, source planning,
counts and hashes remain untouched. C05-F01 itself has no product/ownership blocker under
this contract. The only next action is: Supervisor creates one PM03 Session; PM03 creates
one C05-F01 Worker on one implementation branch/PR.

C05-F02 remains blocked on the production Node endpoint/CredentialRef/host-key trust source
and pool policy. C05-F04 remains blocked on C05-F02. Neither blocker may be hidden with a
map, fake/no-op provider, insecure host-key default or code added to this first slice.
