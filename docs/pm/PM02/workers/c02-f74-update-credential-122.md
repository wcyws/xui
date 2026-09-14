# C02-F74 HandleUpdateCredential

Update DTO 用 name/type/username/secret 可选指针；ID 仅 PathValue("id")，exact context，经 DecodeJSON 一次，逐字段转为 CredentialUpdatePatch，再调用 service 一次。present non-null secret 分配 fresh []byte，omitted/null 均 nil，unknown keys 沿 common decoder 语义。

成功和 typed errors 通过 WriteAPIResultContext；view 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`，当前实际仍为 `name/type/updated_at`，缺少 `id`，见 [C04-F05 实现差距](c04-f05-mask-credential-87.md)。decode/dependency failure 停止 business call。writer 成功时原 primary cause 返回，双失败 errors.Join；local dependency context 使用 API_CREDENTIAL_UPDATE / httpapi.credentials.HandleUpdateCredential。

验证来源：实现 `01f1eb6`，accepted product-equivalent head `532749e9e532053f9e97f32feabd4ff469ffd1a4`。focused `TestHandleUpdateCredential` 证明 patch/path/context、null/omitted/present bytes、三字段 envelope、short-circuit 和 joined causes，通过。

交付来源：[PR #123](https://github.com/wcyws/xui/pull/123)。
