# C02-F71 HandleListCredentials

NewListHandler 注入窄 CredentialListReader.ListCredentials(ctx)，每次请求 exact r.Context 调用一次，不读 body/path/query。成功通过 WriteAPIResultContext 输出现有 CredentialView；nil success list 在 transport 边界变为 JSON []。

service failure 按既有 mapping 写 envelope 并保留原 cause，writer+primary errors.Join 可观察；dependency failure 为 UNAVAILABLE。只输出 name/type/updated_at，不持有 repository/DB/secret 或注册 route。

验证来源：实现 `bb848edc5998af542707cdee24583ebda5e1cd88`，accepted head `0f3f9e0536df38eb85fdd9575d7cc024d3562b68`。focused `TestHandle(Get|List)Credential` 证明 exact context/one call、[]、mapping、joined cause、无额外字段与只读 replay，结果通过。

交付来源：[PR #102](https://github.com/wcyws/xui/pull/102)。
