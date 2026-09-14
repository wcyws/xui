# C02-F72 HandleCreateCredential

NewCreateHandler 注入 CredentialCreator。CreateCredentialRequest 仅 name/type/username/secret；common.DecodeJSON 后把 secret string 最薄转换为 []byte，将 exact context 和 CreateCredentialInput 传给 C04-F01 一次。

成功只消费 CredentialView，交 common.WriteAPIResultContext 写 envelope；[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`。当前实际仍是 `CredentialView{Name,Type,UpdatedAt}`，缺少 `id`，见 [C04-F05 实现差距](c04-f05-mask-credential-87.md)。decode/service 与 writer cause 沿 joinErrors 保留；不接收 SSHCredential，不重复 MaskCredential 或 persistence projection。

验证来源：实现 `296aec360b407ef783f081724486ee5c4bd64981`，accepted head `0263aeb05f8e3dc5dd33df4e5502f733850f5e62`。focused `TestHandleCreateCredential` 证明两种 secret、exact DTO/context/调用次数、bad JSON 零调用、三字段 view 与 joined writer/service cause，通过。

交付来源：[PR #110](https://github.com/wcyws/xui/pull/110)。
