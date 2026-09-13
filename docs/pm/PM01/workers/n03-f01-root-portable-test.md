# N03-F01 只读失败测试修正

`TestOpenStateDB_RejectsMissingReadOnlyDatabaseAndClosesNewDatabase` 用预先不存在的 `file:<path>?mode=ro` SQLite URI 表达真实只读失败，不依赖 root 可绕过的 chmod 0555，也不按 UID skip。

断言 nil DB、`node.db_open_failed`、op `core.OpenStateDB`、phase=connect、exact URI path、底层 cause，以及既有 Linux /proc/self/fd 无遗留句柄证明。negative proof 临时改 expected phase 后测试失败，恢复后通过，证明 helper 比较 event/phase/path 值。

验证来源：修正 `cc5ed9ef29ea752362e770e936e96ac995d28ed7`，evidence `61297e1bbdf3df9c7bcfb5c62616b1274f8e50d0`。root focused ×100 与普通 Linux 用户同一 binary case 通过，race/package/vet/当次全量测试通过。仅改测试，没有改变生产行为或增加 Function。

交付来源：[PR #62](https://github.com/wcyws/xui/pull/62)。
