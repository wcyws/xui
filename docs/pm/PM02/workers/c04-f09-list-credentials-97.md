# C04-F09 ListCredentials

CredentialListReader 注入 CredentialLister.List(ctx)，exact context 委托，保持 dependency 顺序，对每行调用既有 MaskCredential；empty success 为 non-nil empty view slice，dependency error 原样返回 nil、无 partial view。

每次分配 fresh slice，不返回/嵌入 SSHCredential；package-local isNilLike 集中拥有 typed-nil 检查。service 无 DB、transaction、codec、write、cache、log 或 lifecycle。

每项 view 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`；当前 MaskCredential 仍只有 `name/type/updated_at`，缺少 `id`，见 [C04-F05](c04-f05-mask-credential-87.md)。下述三字段验证保留为旧实现证据，不代表四字段目标已完成。

验证来源：RED `c411738`、GREEN `2041577`、helper consolidation `b6ee786e5d04996c7549d0bdacbd5b6470debe65`。真实 Create→close/reopen→Repository.List→service→serializer 证明顺序/empty/三字段/isolation/no-write；focused AuthResolver/CredentialReader/CredentialListReader 联合回归与 race、affected vet 通过。replacement Worker 未重跑 PM-wide full/source/catalog，不能把早期全量结果当作该修正后的重跑。

交付来源：[PR #98](https://github.com/wcyws/xui/pull/98)。
