# C02-F75 HandleDeleteCredential

bodyless DELETE /api/v1/credentials/{id} 使用 exact r.Context()+PathValue("id")，一次 C04-F03 DeleteCredential，再由 WriteAPIResultContext 序列化 exact DeleteReport。无 decoder/body/query/ID normalize 或 fallback。

service error 包括 CREDENTIAL_IN_USE 原样透传；writer 失败与 primary cause 由 existing joinErrors 保留。dependency diagnostic 使用 API_CREDENTIAL_DELETE / httpapi.credentials.HandleDeleteCredential / phase=dependencies，不访问 SQLite/reference 分类。

验证来源：实现 `cb89c9e94bf5424bf1e45cb05841282e945a6726`，product-equivalent head `b3a59008d6649b7f0fe5e43a0d792d874c3d6a1f`。focused `TestHandleDeleteCredential` 证明不读 body、exact context/path/call、typed report、service identity 和双 cause，通过。

交付来源：[PR #162](https://github.com/wcyws/xui/pull/162)。
