# C01-F03 — BackupControllerDB(dest)

任务：为打开中的 WAL-mode Controller SQLite 数据库生成一致性快照。

- 目标与 Function：C01-F03，2 points；provider PM00，consumer C27-F01。
- 输入/输出：`context.Context`、caller-owned `*sql.DB`、目标文件路径；返回
  `BackupInfo{Path string}`。`Path` 是 C27-F01 将 SQLite 文件打包为 Artifact 唯一必需的技术元数据。
- 调用链：规划 caller 为 backup HTTP/task actor → C27-F01 → C01-F03；C01-F03 无 direct callee。
- 最小语义：源库保持打开且可继续使用；目标已存在时失败并保持原样；本次调用创建目标后若备份失败，
  删除该 partial artifact 并保留主错误 cause；成功后才记录 `DB_BACKUP_DONE`。
- 不在任务内：C27-F01、Restore、HTTP、Task/artifact、schema/migration、fallback、retry、额外抽象。
- 错误：invalid/existing destination 不破坏源库；错误必须可通过 `errors.Is`/`errors.As` 追溯底层 cause。
- 核心证据：真实 WAL-mode Controller DB + current migrations；源库不关闭时写入代表性 committed row 后调用
  public backup；重开目标验证 `schema_migrations` 与业务行一致；源库备份后的写入不进入快照；negative control
  必须证明 raw DB 文件复制会遗漏 WAL-only committed row；invalid/existing destination 保持源库可用且 existing
  destination 内容不变。
- 验证：`go test -count=1 ./internal/controller/store/core ./internal/controller/app`、gofmt、
  `git diff --check`、strict allowlist。
- GitHub：PM tracking #17；Issue #1041；PR [#1042](https://github.com/wcyws/xui/pull/1042)。
## Worker fixed-head 证据

- 实现固定提交：`82941b68db0601b52ec72d25dd508aacc167b9ee`；branch：`pm00/c01-f03-backup-controller-db`；merge-base：`4eab7aae56899719646d7eec7e0b4cc6e084cefb`。
- 修改路径严格为 `internal/controller/store/core/backup.go` 与 `internal/controller/store/core/backup_test.go`；使用 SQLite Online Backup API，目标以 `O_EXCL` 占位，失败清理 partial artifact，保留底层 cause，成功后记录 `DB_BACKUP_DONE`。
- focused evidence：真实 WAL-mode source、当前 credentials/nodes/clients migrations、WAL-only committed client row、raw DB-file copy negative control、source 写入隔离、schema/business row 重开校验、invalid/existing destination 不破坏 source 且 existing 内容不变、closed-source partial cleanup。
- 验证：`go test -count=1 ./internal/controller/store/core ./internal/controller/app` PASS；gofmt clean；`git diff --check` clean；allowlist 仅上述两条代码路径。
- 已推送至唯一 PR `#1042`；无未完成技术债、无 current/consumer/代码合同漂移。
