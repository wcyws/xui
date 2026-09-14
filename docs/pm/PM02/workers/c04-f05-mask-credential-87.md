# C04-F05 MaskCredential

`MaskCredential(SSHCredential) CredentialView` 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)是 JSON `id/name/type/updated_at`：ID←ID、Name←Name、Type←Kind、UpdatedAt←UpdatedAt；不携带 username、secret/ciphertext、created_at，不嵌入 entity。

实现差距：`internal/controller/credentials/view.go` 的类型与投影目前只有 `name/type/updated_at`，缺少 `id`；四字段目标尚未实现，本轮只修文档。

纯 projection 不 validate/normalize/error/log，不访问 DB/codec 或 mutate secret。

验证来源：RED `f2020f7`、GREEN `227c72e`。外部 caller 将 view 交 common.WriteAPIResult，证明当时三字段的 exact keys/value、timestamp、无秘密及输入 DeepEqual；focused/race/vet 与当次全量测试通过。旧验证排除了 ID，只证明旧三字段实现，不能作为现行四字段目标的完成证据。

交付来源：[PR #88](https://github.com/wcyws/xui/pull/88)。
