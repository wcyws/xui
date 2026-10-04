# C14-F03 ValidateTransport

`ValidateTransport(kind, config)`只校验当前C14-F01 types，返回稳定code/path顺序的ValidationReport；不渲染、不声称完整Xray兼容性。

- kind仅raw/xhttp/ws/grpc/hysteria，须与config.Kind相同且仅有一个匹配settings arm。
- XHTTP mode接受空值、auto、packet-up、stream-up、stream-one。
- Hysteria保version=2与UDP idle timeout为0或2..600；新增typed masquerade的type/default/file/proxy/string基本输入检查，准确presence/field/Code/Path与分支适用范围见 [#1865完整合同](hysteria-inbound-masquerade.md#最小验证与-side-边界)。不探测URL/目标文件、不修正或删除原值；renderer才核inbound/outbound side。
- XMUX由C16处理，不在本typed Config范围。

Direct callers为C14-F04..F08，direct callee无。实现路径 `internal/xraymodel/transport/validation.go`。必要证明为全部constructor结果可通过、非法arm/kind与字段边界形成稳定findings。PR #338、merge `f9a5faadc7c6e7af7a82b81236831d7405444a7c`记录focused package tests通过。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
