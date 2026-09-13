# C05-F01 SSH Dial

接口：`NewDialer`/`Dialer.Dial(ctx, endpoint, auth)` 返回 caller-owned `*SSHConnection`；使用 `Endpoint`、明确注入的 `HostKeyVerifier` 和 PM02 `AuthMaterial`。

数据流：精确host/port、username与互斥认证材料 → password/private-key认证构造 → `net.Dialer.DialContext` → context受控SSH handshake → `ssh.NewClient` → caller-owned连接。Close并发安全且幂等。

错误使用 `SSH_DNS`、`SSH_CONNECT`、`SSH_AUTH`，保留cause；diagnostics仅包含phase、host、port等定位信息，不包含username、password、private key或完整AuthMaterial。host-key 信任按 PRODUCT 现行规则执行。

实现路径：`internal/controller/sshtransport/dial.go`；直接依赖`golang.org/x/crypto/ssh`。不含pool、keepalive、Run、SFTP或Bootstrap。

必要证明：in-process SSH server证明精确endpoint、password/private-key认证、host-key拒绝、握手取消、cause与重复/并发Close。交付PR #185，merge `b07575281965d76ee546663eb0b81b2e710101c4`记录focused package test通过。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
