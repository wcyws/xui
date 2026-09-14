# C04-F01 CreateCredential

CreateCredentialInput 仅 Name/Type/Username/Secret。合法路径依次一次 ID generation→SecretCodec.Encode→Repository.Create→MaskCredential；[现行 API 目标](../../../catalog/API_COMMANDS.md#http)返回 `id/name/type/updated_at`，ID 取自已持久化 entity，不返回 username、secret/ciphertext 或额外 timestamps。

当前 MaskCredential 仍只投影 `name/type/updated_at`，缺少 `id`，见 [C04-F05](c04-f05-mask-credential-87.md)。下述固定版本验证证明原创建链与三字段投影，不能证明四字段目标已完成。

invalid input/dependency 在 durable work 前停止，失败 zero view 并保留 cause，不增加 collision retry。

验证来源：实现 `fa8625ea0d6cbe20a9afefc9c6914e6594f016d1`，accepted head `6e52b2bc1fe676dcf7aa970545c03c33f5b28632`。focused `TestCredentialCreator`、gofmt/diff/path checks 通过。

交付来源：[PR #107](https://github.com/wcyws/xui/pull/107)。
