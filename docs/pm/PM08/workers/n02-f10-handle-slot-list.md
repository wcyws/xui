# N02-F10 旧 IPC 验证来源

当前 `runtime.status` 接口及证据见 [单运行状态迁移 #1182](running-state-1182.md)。旧 slot.list/SlotPair wire 已被替代且不保留别名，本页不提供旧命令执行指令。

- Issue #802 / PR #803，merge `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`；实现 `2dffda145ad5541c6d666869ff8048332dffc65e`，最终 reviewed head `449e58211f07686673ac28ecb15c6a8f35df0319`。Issue关闭，任务/工作区/分支已回收。
- 旧实现由领域 handler 解码 CommandRequest、调用 service，公共 CommandRegistry.RegisterCommand/HandleCommand 负责 dispatch、版本与 wire 错误映射；provider domain error 的 code/message/context 保留。真实 registry 验证优于复制 dispatcher 的测试。
- 当时 deployment focused/race、common registry focused、vet、gofmt/diff-check 通过；common 整包仅有 root permission-probe 环境失败。两次文档时态修复不改变产品代码。这不是当前测试结论，完整证据可按上述 commit/PR 追溯。
- #1182 继承公共 registry 边界，替换领域命令与输出；没有据这些测试声称生产 Agent startup composition 已完成。
