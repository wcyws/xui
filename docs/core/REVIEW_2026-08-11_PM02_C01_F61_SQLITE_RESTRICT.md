# PM02 C01-F61 real SQLite `RESTRICT` classifier review (2026-08-11)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：clean `origin/main@5f3554ab4c6193e3ec7a30ab6820f34b66b31697`、production `OpenControllerDB` / `RunControllerMigrations`、credentials/nodes 2001/2002 migrations、既有 `CredentialRepo.Delete` 与 focused tests、modernc.org/sqlite v1.54.0 `Error` API及其生成的 SQLite constants/source、issue [#145](https://github.com/wcyws/xui/issues/145) / tracking [#38](https://github.com/wcyws/xui/issues/38)。未读取 Worker diff、测试输出或提交。
- 结论：issue #145 冻结的 extended code `787` 不符合当前真实主链。immediate `ON DELETE RESTRICT` 被 SQLite 编译成内部 trigger，其 `RAISE(ABORT, 'FOREIGN KEY constraint failed')` 经 modernc v1.54.0 返回 `*sqlite.Error`、`Code()==1811`、message `constraint failed: FOREIGN KEY constraint failed (1811)`。
- PM/Wave 建议：本合同合入后，Supervisor自行裁决PM lifecycle，PM自行裁决Worker lifecycle；恢复后的C01-F61链只修正classifier与focused Delete evidence，不启动C04-F03或下一Function。
- 接口或路径决定：repository 将且仅将符合下述 exact predicate 的 delete cause 映射为 generic `CodeConflict`；C04-F03 后续再把该稳定 repository code 映射为 `CREDENTIAL_IN_USE`。
- Reference 动作：未使用外部 Reference。pinned module cache内的 modernc public API、generated SQLite constants/source和 live production behavior已足以裁决。
- 真实阻塞：本 Reviewer 文档合入前，Worker仍受错误 `787` 合同阻塞；C04-F03继续 blocked。
- 下一步：Supervisor fixed-head检查并合并sole Reviewer PR [#151](https://github.com/wcyws/xui/pull/151)；Reviewer只报告terminal Session证据，不代替Supervisor恢复PM或代替PM恢复Worker。

## Root cause and constants

modernc v1.54.0 的 public `*sqlite.Error.Code()` 返回 SQLite result code。其 pinned generated constants为：

- `SQLITE_CONSTRAINT = 19`（base constraint code）；
- `SQLITE_CONSTRAINT_FOREIGNKEY = 787`（`19 | 3<<8`）；
- `SQLITE_CONSTRAINT_TRIGGER = 1811`（`19 | 7<<8`）。

`787`描述普通 foreign-key constraint result，但不是当前 `RESTRICT` action 的实际返回路径。pinned SQLite source在 `_fkActionTrigger` 中为 `OE_Restrict`构造内部 trigger和 `RAISE(ABORT, 'FOREIGN KEY constraint failed')`；因此本链由 trigger raise返回 `1811`，虽 message仍说明 FOREIGN KEY。仅检查 base code `19`会吞并所有 constraint；仅检查 `1811`会吞并其他 trigger abort；仅检查 message会放弃driver type/code边界。

## Frozen repository classifier

在 existing single `DELETE` 返回错误后，C01-F61只在以下条件全部满足时分类为 repository `derrors.CodeConflict`：

1. `errors.As(cause, *modernc.org/sqlite.Error)` 成功；
2. `sqliteError.Code() == SQLITE_CONSTRAINT_TRIGGER`，即 pinned value `1811`；
3. `sqliteError.Error() == "constraint failed: FOREIGN KEY constraint failed (1811)"`。

该 `CodeConflict` 的 operation/event/phase沿用现有 Delete diagnostics，phase保持 `delete`，并必须wrap原始cause，使caller仍可 `errors.As`得到同一 `*sqlite.Error`与1811。不得把所有1811、所有base-19 constraint、所有含`constraint`/`FOREIGN KEY`文本的错误或787单独映射为in-use；不得为未出现在pinned production链的未来driver/schema变体添加OR fallback。

其余合同不变：

- valid input恰好一次 `TxRunner.WithTx`、一个transaction、一条parameterized `DELETE`；
- FK conflict由既有TxRunner rollback，credential与referencing node均保留；
- `RowsAffected()==0`仍为`CodeNotFound`并保留`sql.ErrNoRows`；
- begin/delete/rows-affected/commit其他cause不误分类，继续使用既有repository failure与cause chain；
- DB由caller拥有，repository不open/migrate/close；不做standalone `COUNT`、reference prelookup或fake lookup；
- C04-F03仍只在后续把repository `CodeConflict`映射为`CREDENTIAL_IN_USE`。

## Fresh minimal reproduction

Reviewer在clean worktree创建并删除throwaway Go command；command只调用existing production composition，未修改产品代码：

```text
go run ./.reviewer-repro
```

关键结果：

```text
migration_applied=2 current_version=2002 foreign_keys=1
fk_table=ssh_credentials from=credential_id to=id on_update=RESTRICT on_delete=RESTRICT
restrict_domain_code=credentials.repo_delete_failed phase=delete tx_calls=1
sqlite_as=true sqlite_type=*sqlite.Error sqlite_code=1811
sqlite_message="constraint failed: FOREIGN KEY constraint failed (1811)"
restrict_preserved_credentials=1 nodes=1 caller_db_usable=true
missing_domain_code=not_found phase=delete tx_calls=1 is_sql_no_rows=true
missing_rows=0 caller_db_usable=true
```

复现同时证明：当前main尚未分类，driver cause已穿过DomainError保留；真实RESTRICT失败回滚且caller DB继续可用；missing语义没有合同冲突。throwaway source与临时SQLite目录均已清理，worktree恢复clean。

## Explicit exclusions

本Reviewer不改产品代码、tests、schema、migrations、go.mod/go.sum、catalog/source或其他PM文档；不读取/提交/测试/覆盖Worker dirty实现；不创建或联系Worker；不实现C04-F03/C02-F75，不merge、不启动下一Function，不运行broad gates。

## Ready handoff

- Reviewer issue：[#150](https://github.com/wcyws/xui/issues/150)。
- Sole Ready PR：[#151](https://github.com/wcyws/xui/pull/151)，branch `codex/reviewer-c01-f61-sqlite-restrict-contract`。
- Session Ready evidence：Reviewer intake时PM02/Worker均显示active；terminal recheck两者均显示idle，按项目规则不计Active。该状态只交由Supervisor处理PM lifecycle、PM处理Worker lifecycle。
- Reviewer在terminal exact head完成diff/path/remote/PR一致性核验后退出；不自行merge。
