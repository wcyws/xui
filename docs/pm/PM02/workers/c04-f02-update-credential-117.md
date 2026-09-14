# C04-F02 UpdateCredential

CredentialUpdatePatch 对 name/type/username/secret 使用可选指针；nil=absent。UpdateCredential 校验 patch、exact context/ID 调用 C01-F58 Get 一次，absent secret 复制原 ciphertext；present 非空 secret 复制后 C04-F06 Encode 一次。合成 entity→C01-F59 Update 一次→MaskCredential 只投影 exact returned entity。

返回 view 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`；当前 MaskCredential 仍只有 `name/type/updated_at`，缺少 `id`，见 [C04-F05](c04-f05-mask-credential-87.md)。下述原更新链验证不代表四字段目标已完成。

失败在 Update 前零写，Update failure zero view；cause 保留，diagnostics 不含 credential material。该 service 不直接调用 SSH pool invalidation；event-source 与 pool 生命周期是独立组合责任。

验证来源：实现 `96a60cd4bb8599d28e4bd55f33c1d6e1949ea1ad`，reviewed head `0dc6760b5c46136cc420435a7351e82cca103e84`。focused `TestCredentialUpdater` 覆盖单/组合 patch、bytes isolation、顺序/context/ID、validation/Get/Encode/Update cause，通过。

交付来源：[PR #118](https://github.com/wcyws/xui/pull/118)。
