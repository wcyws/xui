# C04-F08 GetCredential

NewCredentialReader(CredentialGetter) 复用既有 getter；GetCredential(ctx,id) 验证必要 context/ID/dependency，将非 nil context（含 canceled/deadline）和 exact ID 原样传给 getter 一次，error identity 原样返回并给 zero view。

成功只调用既有 MaskCredential；zero entity+nil 是合法 zero view。无 entity revalidation、wrap/log、DB/codec/write/cache 或 lifecycle 行为。

返回 view 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`；当前 MaskCredential 仍只有 `name/type/updated_at`，缺少 `id`，见 [C04-F05](c04-f05-mask-credential-87.md)。下述三字段验证保留为旧实现证据，不代表四字段目标已完成。

验证来源：GREEN `d028afa`，accepted head `f43eabaadc6817ca6333f33d857300b0c6e9003f`。真实 Create→close/reopen→Get→CredentialReader→common serializer 证明三字段 view、完整 DB snapshot 不变；closed real repository error identity、exact context、nil/typed-nil 与 zero success tests 通过；focused/race/vet/当次全量测试通过。

交付来源：[PR #90](https://github.com/wcyws/xui/pull/90)。
