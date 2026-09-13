# C14-F03 ValidateTransport

`ValidateTransport(kind, config)`只校验当前C14-F01 types，返回稳定code/path顺序的ValidationReport；不渲染、不声称完整Xray兼容性。

- kind仅raw/xhttp/ws/grpc/hysteria，须与config.Kind相同且仅有一个匹配settings arm。
- XHTTP mode接受空值、auto、packet-up、stream-up、stream-one。
- Hysteria仅version=2；UDP idle timeout为0或2..600。
- XMUX由C16处理，不在本typed Config范围。

Direct callers为C14-F04..F08，direct callee无。实现路径 `internal/xraymodel/transport/validation.go`。必要证明为全部constructor结果可通过、非法arm/kind与字段边界形成稳定findings。PR #338、merge `f9a5faadc7c6e7af7a82b81236831d7405444a7c`记录focused package tests通过。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
