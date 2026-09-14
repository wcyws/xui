# N02-F01 ListenUnixSocket：最终接受边界

输入是 caller 已解析的 exact 非空 filesystem Unix socket pathname；默认值来源为 `/run/xui/agent.sock`，函数不 default、trim、clean 或创建 parent，lockPath 精确为 path+".lock"。

真实 parent 必须由 effective Agent UID 拥有且 group/other 不可写；lock entry 使用 O_NOFOLLOW、0600 regular file，并核对 fd/path identity。non-blocking flock 覆盖 inspect/probe/stale cleanup/bind/listener/Close 全生命周期；竞争立即失败，正常 lock path 不 unlink/rename。

只在持锁、socket identity 稳定且 bounded probe 明确 ECONNREFUSED 时清理 stale socket。最终方案采用 exact-path direct bind、立即 identity capture 和后续 identity gates；绑定不使用 temp-bind+renameat2、自连接验证、/proc 或 retained-dirfd 框架；清理已有 owned entry 时仍使用同目录临时路径与 RENAME_NOREPLACE，移动后复核 identity，失败尝试恢复原路径。

Close 并发安全、幂等，只执行一次并复用 terminal result；顺序为 listening close→稳定 identity 的 owned cleanup→unlock→lock close。失败继续释放资源，replacement 保留，多 cause 通过 error chain 保留。诊断 code `node.ipc_listen_failed`、event `NODE_IPC_LISTEN`、op `ipc.ListenUnixSocket`，context 包含 phase/path/lock_path，底层 causes 可由 errors.Is/As 观察。

最终风险边界来源：`99da61aa5faca60186cf4d807fb35431ffec5e4f`，独立容器部署中恶意微秒级 bind→首次 Lstat 精准替换不作为产品 blocker。PR merge `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`；2026-08-18 focused listener tests、race、format/diff/path checks 通过。测试覆盖跨进程竞争/进程死亡释放、active/stale/socket replacement、关闭顺序及 joined causes。

交付来源：[PR #610](https://github.com/wcyws/xui/pull/610)。
