# N02-F02 RegisterCommand

`command.Handler` 是 `func(context.Context, []byte) ([]byte, error)`。`common.NewCommandRegistry()` 创建显式 process-local registry，RegisterCommand 按 exact name 注册，LookupCommand 返回可调用 handler；重复注册保留第一次 handler 并返回 `node.ipc_command_already_registered`、event `NODE_IPC_COMMAND_REGISTER` 和 name context。

注册只改变进程内 registry，不定义 wire/schema/version；与 [N02-F03 dispatch](n02-f03-handle-command.md) 分工独立。

验证来源：实现 `e1a65bc39acec71e22cdec921faa4f132fa8dafb`，accepted head `081856efbb5a0a6899a7729f3456b78aa516d94f`。导出 API 测试证明首次注册、lookup/invoke、重复失败及原 handler 不变；focused、race、vet 和当次全量测试通过。

交付来源：[PR #663](https://github.com/wcyws/xui/pull/663)。
