# N05-F02 ParseXrayStatName

解析 `user>>><id>>>traffic>>><uplink|downlink>`、inbound同形、outbound同形为scope/direction/id与recognized bool。固定prefix/suffix保留id内部>>>；未知/畸形/非traffic/空id记录debug后返回未识别，无error或状态修改。

Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，app/dispatcher/default.go、app/proxyman/inbound/always.go、app/proxyman/outbound/handler.go。只采用名称规则，不扩展采集/reset。

实现路径 `internal/node/traffic/stat_name.go`；PR #717、merge `32231e1b4690da3c9ec67814e84cfb8e49f1c7d1`记录scope/direction/id分隔符与畸形输入focused tests通过。它不区分Relay业务身份或执行全局B记账，该映射由PM10当前合同处理。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
