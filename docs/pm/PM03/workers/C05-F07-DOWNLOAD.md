# C05-F07 — Download

## Frozen contract

`ConnectionManager.Download(ctx, nodeID, remotePath, localPath) (TransferResult, error)` uses the authenticated pooled C05-F02 SSH connection and creates one independent SFTP client per call. It opens the exact remote source before creating/truncating the exact caller-owned local destination. Remote-open failure leaves the local destination untouched; copy/cancellation failure preserves the local partial bytes and reports the written byte count. Each call closes only its own SFTP client and remote/local handles; no failure closes the pooled SSH connection.

Download failures use the safe `SSH_DOWNLOAD` family with fixed operation/event, `phase`, `node_id`, and an unescaped preserved cause. Provider errors remain unchanged. The implementation is limited to `internal/controller/sshtransport/download.go` and `internal/controller/sshtransport/download_test.go`; Upload and all other product paths remain unchanged. No retry, mkdir, rename, temp-file, cleanup, fallback, progress, or new configuration is part of this slice.

## Final evidence

- 交付基线：`907a709eb00caef4bd899a88056d2e8841fd2541`，源自 `origin/main@1c95317f36ec7989ffa09a942edea58c61142836`；原分支 `pm03/c05-f07-download`。启动环境按现行 DELIVERY/GITHUB 核验。
- Implementation commit: `34efd2d` (`feat(sshtransport): add pooled SFTP download`), pushed to the original branch for PR #1039.
- Changed product paths: `internal/controller/sshtransport/download.go`, `internal/controller/sshtransport/download_test.go`.
- Fixture/behavior: real SSH/SFTP fixture proves exact destination/content, truncation, distinct negative-control bytes and lengths, one SSH handshake for two downloads, and one SFTP session per call. Remote-open, local-open, copy partial, cancellation partial/cause, remote-close, provider passthrough, path-safety, and pooled-connection reuse are covered. The local-close error path is implemented.
- Verification: `go test -count=1 ./internal/controller/sshtransport` PASS; `go test -count=1 -race -run 'TestConnectionManagerDownload' ./internal/controller/sshtransport` PASS; touched Go `gofmt -l` empty; `git diff --cached --check` PASS; changed paths are within the frozen allowlist.

## Outstanding

No product or contract gap remains. This package has no deterministic local-filesystem close-error fixture, so local-close is verified by the implementation path rather than a standalone injected runtime failure.
