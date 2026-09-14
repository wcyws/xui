# C02-F71 HandleListCredentials

NewListHandler 注入窄 CredentialListReader.ListCredentials(ctx)，每次请求 exact r.Context 调用一次，不读 body/path/query。成功通过 WriteAPIResultContext 输出 CredentialView；[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为每项 `id/name/type/updated_at`，nil success list 在 transport 边界变为 JSON []。

service failure 按既有 mapping 写 envelope 并保留原 cause，writer+primary errors.Join 可观察；dependency failure 为 UNAVAILABLE。handler 不持有 repository/DB/secret 或注册 route。当前实际只序列化三字段 `name/type/updated_at`，缺少 `id`；根因与投影边界见 [C04-F05](c04-f05-mask-credential-87.md)，本轮不改产品。

验证来源：实现 `bb848edc5998af542707cdee24583ebda5e1cd88`，accepted head `0f3f9e0536df38eb85fdd9575d7cc024d3562b68`。focused `TestHandle(Get|List)Credential` 证明 exact context/one call、[]、mapping、joined cause、旧三字段与只读 replay，结果通过；不证明含 `id` 的目标已完成。

交付来源：[PR #102](https://github.com/wcyws/xui/pull/102)。
