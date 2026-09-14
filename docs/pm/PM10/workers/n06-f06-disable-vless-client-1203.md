# N06-F06 DisableVLESSClient — #1203

[Issue #1203](https://github.com/wcyws/xui/issues/1203) / [PR #1205](https://github.com/wcyws/xui/pull/1205) 已交付，merge `1ef5bdd5ffc758e42f315d06621ee28e121d1b87`；[tracking #715](https://github.com/wcyws/xui/issues/715)。

## 接口与行为

```go
type VLESSClientBinding struct {
    Email string
    InboundTags []string
}
func DisableVLESSClient(ctx context.Context, provider *xray.UserProvider, binding VLESSClientBinding) error
```

调用方给出实际 Core 认证 email、VLESS inbound tags 与显式 loopback endpoint 的 `xray.NewUserProvider(endpoint)`。N06-F06 将 email/tag/context 原样逐项交给 N04-F08 `RemoveVLESSUser`；首错以 `%w` 保留 cause 和失败 tag，停止后续调用，先前成功不回滚。空入站列表报错，无 retry/restart/fallback。nil 只表示给定目标全部移除。

只移除认证用户，不承诺存量连接立即终止；全部用户限制的产品目标未改变。实现不修改 policy/账本/配置/运行状态，不代表资格、完整限制或 Apply 成功。

## 身份与调用边界

PM04 已提供稳定统计身份及 ClientID/InboundIDs binding 视图。PM06 当前 `CompileInbounds(inputs, identities)` 用显式 `XrayUserStatIdentity` 覆盖 Core email，并从同次输出返回 `ClientIdentities`/`InboundBindings`；不再只输出 display `ClientIR.Email`。PM17 持久预览已使用同次冻结资料调用真实 compiler。

编译结果不是“节点已应用”事实；四字段 collection policy 的独立 identity maps 也不是 membership/资格。本叶子仍接收明确真实目标。N06-F05、节点已应用映射消费、资格和 Agent 生产调用尚缺，不能拿当前磁盘配置或中心编译结果伪造运行对应关系。

N06-F06→N04-F08 真实直接边已经交付；PM08 当前任务和 catalog 的消费者说明已同步，不保留重复交接待办。当前 [PM08 provider 证据](../../PM08/workers/n04-f08-remove-vless-user-1199.md) 继续有效。

## 固定版本 Reference 与独立验收

原产品基线 `914a6fd27463deacc187a09e58bda627d10c08c3`、冻结 `333b1d9c`、产品 head `e7c32325d63411751c1458e5673ce85f2dd84d1c`、最终 PR head `37b850f7671c6f31e4cafb5b7fe916ef0eb94941`。三产品路径为 `internal/node/quota/disable_vless_client.go`、`disable_vless_client_test.go`、`disable_vless_client_integration_test.go`；后续 PM commit 仅改文档，合并产品树与验收树一致。

原实际参考官方 Xray `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`app/proxyman/command/command.go:55–100`、`proxy/vless/inbound/inbound.go:244–247`、`proxy/vless/validator.go:34–57`。采用 tag-specific HandlerService、真实 email 查找/删除及错误；不将 CLI 退出成功当作移除证明，不推断已有连接全断。

继承 [PM08 #1200](https://github.com/wcyws/xui/pull/1200) 的认证/wire 证明，[原接收回执](https://github.com/wcyws/xui/issues/715#issuecomment-5651349710)。官方二进制版本 Xray 26.7.28 / 5ca6f4b，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。使用 Go1.27.1，令 XRAY_BINARY 指向该已核验二进制，原独立验收命令为：

```sh
XRAY_BINARY="$XRAY_BINARY" go test ./internal/node/quota -count=1 -timeout=30s -v
```

原五项 PASS：真实临时 Core 的三个 VLESS 入站用户列表前后检查，两个请求入站 target 移除、control 保留、未请求第三入站 target/control 均不变；四项 concrete-provider 测试证明顺序/email、首错的 `errors.Is`/gRPC code 与后续不执行、in-flight cancellation、空目标拒绝。gofmt、diff/path 和 catalog 范围检查通过，调用边/Function 数未变。该测试未做 systemd/生产 Agent 或完整 Apply 验证。

[独立验收记录](https://github.com/wcyws/xui/pull/1205#issuecomment-5651411036)与[最终生命周期](https://github.com/wcyws/xui/issues/715#issuecomment-5651415472)保留原始证据；Worker 已归档，分支/临时工作区已回收，不恢复旧产品任务。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
