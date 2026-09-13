# C04-F05 MaskCredential

`MaskCredential(SSHCredential) CredentialView` 逐值投影 Name←Name、Type←Kind、UpdatedAt←UpdatedAt。view 精确只有 JSON name/type/updated_at，不携带 ID、username、secret/ciphertext、created_at，不嵌入 entity。

纯 projection 不 validate/normalize/error/log，不访问 DB/codec 或 mutate secret。

验证来源：RED `f2020f7`、GREEN `227c72e`。外部 caller 将 view 交 common.WriteAPIResult，证明 exact keys/value、timestamp、无禁止字段/值及输入 DeepEqual；focused/race/vet 与当次全量测试通过。

交付来源：[PR #88](https://github.com/wcyws/xui/pull/88)。
