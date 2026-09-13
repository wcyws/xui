# C04-F01 CreateCredential

CreateCredentialInput 仅 Name/Type/Username/Secret。合法路径依次一次 ID generation→SecretCodec.Encode→Repository.Create→MaskCredential，只返回现有 CredentialView，不返回 persistence identity、username、secret/ciphertext 或额外 timestamps。

invalid input/dependency 在 durable work 前停止，失败 zero view 并保留 cause，不增加 collision retry。

验证来源：实现 `fa8625ea0d6cbe20a9afefc9c6914e6594f016d1`，accepted head `6e52b2bc1fe676dcf7aa970545c03c33f5b28632`。focused `TestCredentialCreator`、gofmt/diff/path checks 通过。

交付来源：[PR #107](https://github.com/wcyws/xui/pull/107)。
