# N02-F06 RecoverCommandPanic

`common.RecoverCommandPanic` 包装现有 command.Handler。正常 response bytes/error identity 原样透传；panic 只恢复一次，返回 nil response 与结构化 `node.ipc_command_panic`、event `COMMAND_PANIC`、op `ipc.RecoverCommandPanic`。

当前 goroutine stack 仅记录为 debug diagnostic，不进入 stable error；panic value 与 opaque payload 不进入 error 或日志。该 leaf 无状态变更，dispatch 组合见 [N02-F03](n02-f03-handle-command.md)。

验证来源：实现 `5b2a97b83345016e0f44044bb044d06978971dbd`。测试证明成功/error passthrough、panic identity、nil response、stack 可用和无 payload/panic 泄露；focused、race、vet 和 PM 当次全量测试通过。

交付来源：[PR #670](https://github.com/wcyws/xui/pull/670)。
