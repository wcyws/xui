# N04-F03 StopActive

`(*RuntimeStatusProvider).StopActive(ctx) (RuntimeStatus, error)`精确执行 `systemctl stop xray.service`，成功后复用GetRuntimeStatus返回可观察状态；inactive服务遵循systemd成功语义。

stop失败不查询status，返回零值并保留cause与module=xray/function=StopActive/unit=xray.service/phase=stop；status失败保留既有cause/context。唯一副作用是停止服务，不修改DB、运行配置metadata或symlink。

实现路径 `internal/node/xray/stop_active.go`；PR #696、merge `11d1797b4e23245f8ffa812936fd884e30471949`记录fake-runner exact命令、stop→status顺序、失败cause与状态证明通过。上层单配置Apply/额度停用必须消费此真实能力，不能据该leaf声明已接入。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
