# C05-F06 — Upload over pooled SSH

任务：C05-F06 `Upload(ctx, nodeID, localPath, remotePath)`。

目标：通过 C05-F02 已认证连接池，用 SFTP 把一个本地文件上传到 exact remote path，并返回本次传输的 bytes、duration 和 bytes/second。

输入/输出与调用接口：

- API：`Upload(context.Context, nodeID, localPath, remotePath string) (TransferResult, error)`。
- `TransferResult` 至少包含 `Bytes int64`、`Duration time.Duration`、`BytesPerSecond float64`。
- 每次调用恰好一次 `ConnectionManager.GetConnection(ctx, nodeID)`；不得关闭 pooled SSH connection。
- 每次调用创建并关闭自己的 SFTP client、本地 handle 和远端 handle；上传到 exact remote path。
- 只有完整 copy 且 remote close 成功才成功；失败返回已复制 bytes 的 partial result，并返回保留 cause 的稳定 `SSH_UPLOAD` phase error。
- cancellation 必须停止本次 transfer。

主要代码路径：`internal/controller/sshtransport/upload.go`、`internal/controller/sshtransport/upload_test.go`。

允许修改：

- `internal/controller/sshtransport/upload.go`
- `internal/controller/sshtransport/upload_test.go`；只有 public seam 确有必要时，才可在同目录新增一个最小 external test
- `go.mod`、`go.sum`，仅用于引入 `github.com/pkg/sftp v1.13.11`，不得改变其他依赖
- 本文件

禁止修改：其他代码、consumer、composition、catalog/core/source、migration、其他 PM 文档和 PM03 README。

错误行为：稳定 code/event 为 `SSH_UPLOAD`，错误 context 至少提供 phase 与 node_id，不泄露本地或远端完整路径内容；provider error 原样保持 provider contract，进入本 Function 后的 open/create/copy/close failure 保留底层 cause。

Reference：`github.com/pkg/sftp v1.13.11` 的 public API/实现；只围绕每调用一个 client、`Create`/copy/close 与取消边界查阅，不导入其额外能力。

完成证明：真实 in-process SSH+SFTP happy path、exact bytes/content、provider/cancellation/local-open/remote-create/copy/remote-close failure、partial result、pool 后续仍可用；不得用 mock/no-op 冒充 SFTP。最小 fresh 命令至少包括 `go test -count=1 ./internal/controller/sshtransport`、针对 Upload 的 race 测试、touched Go `gofmt -l`、`git diff --check`，并核对 `go.mod`/`go.sum` 只新增指定依赖所需变化。

Ready 证据（2026-08-31）：RED commit `cc2340bf2852fd03a0eb1d2afc545b652a15e949`；GREEN implementation commit `ad682cdc900536ced176d592a0cbdc054ece4238`；PR #1021。fresh `go test -count=1 ./internal/controller/sshtransport`、`go test -race -run 'TestConnectionManagerUpload' -count=1 ./internal/controller/sshtransport`、touched Go `gofmt -l`、`go mod tidy -diff`、`git diff --check` 均通过。额外 `go test -count=1 ./...` 仅在无关的 root-only `internal/node/ipc/common` permission probe 失败；未修改该路径，不构成 C05-F06 blocker。依赖仅为 pinned `github.com/pkg/sftp v1.13.11` 及其 go module 要求的 `github.com/kr/fs`/MVS 变化；无其他业务依赖或路径变更。剩余 C05-F06 blocker/debt：无。

PM03 fixed-head 验收：在 `1ccbd318e7024c8a89f392772fd181de09dcb50e` 独立核对 frozen contract、allowed paths、真实 SSH/SFTP fixture、partial-result/error/pool 调用链与必要 module graph，并 fresh 复跑 focused package、Upload race、format/tidy/diff checks，结果通过。

修改链路与数据流：persisted Node/Auth/HostKey → C05-F02 pooled authenticated SSH → per-call SFTP client/handles → exact remote file → `TransferResult`。直接下游优先 C07-F03，随后 C19-F02/C21-F06/C27-F04；本轮不实现 consumer。

GitHub：PM tracking #269；Worker Issue #1020；唯一 branch `pm03/c05-f06-upload`；PR target `main`。

Conflict keys：`path:internal/controller/sshtransport`、`shared:go.mod+go.sum`、`api:ConnectionManager/SSHConnection`、`contract:C05-F06/TransferResult`、`provider:C05-F02`。

明确允许但尚未完成的技术债：无。

不在本任务处理：retry/fallback/自动 mkdir/atomic rename/chmod/progress callback/output buffering、C07-F03 与其他 consumer、C05-F07…F10。

文档整理：本文件是本任务 current/证据位置；Ready handoff 前把证据自然收口到本文件，不追加无效流水。完全作废内容删除；没有需要另行归档的历史。

上下文规则：按 [docs/README 唯一启动链](../../../README.md#唯一启动链)读取用户要求和索引，再进入 [PM 路由](../../../routes/PM_INDEX.md)、本任务及直接 provider/consumer；历史按相关性展开。

文档冲突：无；若发现 current/code/Issue 合同冲突，停止受影响实现并向 PM03 精确上报，不自行猜测产品行为。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
