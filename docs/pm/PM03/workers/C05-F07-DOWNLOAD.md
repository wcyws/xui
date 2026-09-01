# C05-F07 — Download

任务：`C05-F07 Download(ctx, nodeID, remotePath, localPath)`

目标：通过 `ConnectionManager` 已认证的 C05-F02 pooled SSH connection，为每次调用创建独立 SFTP client，
把 exact remote source 下载到 exact caller-owned local destination，并复用现有 `TransferResult` 返回 bytes、
duration 与 bytes/second。

输入/输出与调用接口：

- `func (m *ConnectionManager) Download(ctx context.Context, nodeID, remotePath, localPath string) (TransferResult, error)`；
- direct provider：C05-F02 `GetConnection`；direct consumer：PM14 C27-F03；
- root chain：`C05-F02 → C05-F07 → C27-F03 → C26-F02 → C26-F01 → C02-F54`。

冻结文件与生命周期：先成功打开 remote source，再 create/truncate exact local destination。remote-open 失败不得
创建或截断 local path；copy/cancel 失败保留 exact local partial bytes，并在 `TransferResult.Bytes` 返回已写入数。
每次调用只关闭自己创建的 SFTP client 与 remote/local handles，任何失败都不得关闭 pooled SSH connection。

稳定错误：新增安全的 `SSH_DOWNLOAD` family，包含固定 operation/event、`phase`、`node_id` 并保留 cause；
provider error 原样返回。至少覆盖 remote open、local create/open、copy、local close、cancellation；不得回显路径。

允许修改的产品路径：

- `internal/controller/sshtransport/download.go`
- `internal/controller/sshtransport/download_test.go`

允许修改的文档路径：本文件。PM03 README、tracking、Issue/PR lifecycle 只由 PM 修改。

禁止修改：其余所有路径，尤其 `upload.go`、manager/run/bootstrap/httpapi、PM14、`docs/core`、`docs/catalog`、
`go.mod`、`go.sum`。不得移动或复制 shared `TransferResult`。

实现边界：最小对称 SFTP download；不发明 retry、mkdir、atomic rename、temp file、失败清理、fallback、
progress callback、额外抽象或配置。不要修改 Upload。

完成证据：

- 复用现有真实 SFTP fixture，证明 exact bytes/exact path；以不同内容和长度做 negative control；
- 两次 Download 只发生一次 SSH handshake，并各自创建 SFTP session；
- remote/local/copy/cancel（以及可稳定触发的 local-close）返回 `SSH_DOWNLOAD` phase/cause，partial bytes 与
  local partial file 一致，随后同 pool 仍可下载；
- `go test -count=1 ./internal/controller/sshtransport`；聚焦 Download race test；touched Go `gofmt -l` 为空；
  `git diff --check`；相对 frozen base 的 changed-path allowlist。

GitHub：PM tracking #269；Worker Issue #1038；唯一 branch `pm03/c05-f07-download`；PR target `main`。

文档整理：本文件只保留冻结合同、最终实现证据与遗留项；完全无用内容删除，不复制公共协议。

上下文与启动：你是 PM03 唯一正式 Worker，只读本任务文件和必要代码，不读取或管理 Zcode。启动后先向 PM
返回 fresh task/session ID、`gpt-5.6-luna/max`、Linux user/uid、HOME、CODEX_HOME、filesystem/approval、
cwd/worktree、branch、exact baseline、clean status 与 GitHub active account；任何一项不符即停止，不改文件。
只在分配的独立 Worker worktree 工作，不进入、修改或清理任何其他 Role worktree。

文档冲突：catalog 仍保留已被 PRODUCT 否定的 C07-F03 Upload consumer；本任务不改 catalog，也不影响
C05-F07 合同。发现其他关键合同冲突立即停止并报 PM，不自行猜测。

明确允许但尚未完成的技术债及退出条件：无。

