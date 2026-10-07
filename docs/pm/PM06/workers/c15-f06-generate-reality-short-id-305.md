# C15-F06 GenerateRealityShortID

`GenerateRealityShortID() (string, error)`直接使用crypto/rand.Reader，精确读取8字节并返回16字符lowercase hex；失败返回空串与原cause，不重试、不返回固定或部分值。

provider仅保留package-private reader seam供deterministic测试，无日志、持久化、缓存或shared error code。实现路径 `internal/xraymodel/security/reality_short_id.go`。

现已由 [#1896](reality-shortid-form.md#pm-独立验收与交付)附属bodyless POST与既有REALITY表单消费：生成一个值只追加服务端ShortIDs编辑，原Submit/Save/同库重开/Compile承担local、持久与编译。provider本身未改；新HTTP/生产consumer证明取该task，原算法交付证明按下方版本复用。

Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go`确认8-byte槽位与hex上限。PR #306、merge `cd4c3b4fa1cb30adb719c31890c5d3f0f897d88d`记录format/decode、preserved cause与production reader smoke通过，不做概率/唯一性循环。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
