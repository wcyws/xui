# N08-F01 InspectBundle

`InspectBundle(path string) (bundle.Manifest, error)`拒绝空/全空白path，合法path逐字节传入一次os.ReadFile；用public bundle.Bundle JSON decoder解码完整文件，拒绝第二个JSON值，允许尾随空白，返回Manifest()。

诊断为NODE_BUNDLE_INSPECT/deploy.InspectBundle；path/read/decode分别为node.bundle_inspect_path_invalid、node.bundle_inspect_read_failed、node.bundle_inspect_decode_failed。Context仅event/phase/path，cause可追溯。

不解析opaque payload、不做目标校验或任何写入，descriptor遵循Manifest浅拷贝语义。目标语义见N08-F02与当前单配置Bundle合同，不能从旧Slot字段推导新业务。

实现路径 `internal/node/deploy/inspect_bundle.go`；PR #73记录public wire round-trip、path/decode/cause与真实node.id消费边界测试通过。它是检查provider，不是N08-F06 Apply主入口。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
