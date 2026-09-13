# C04-F03 DeleteCredential

合法 context/ID 经现有 service validation 后，对 CredentialRepo.Delete(ctx,id) 调用一次；成功返回 DeleteReport{ID:id}。仅 repository CodeConflict 映射为 CREDENTIAL_IN_USE，并将 repository error 作为直接 wrapped cause；其他 repository error 保持 identity。

service 不分类 SQLite driver、不 COUNT/reference precheck、不调整 schema；真实 FK 分类来源见 [C01-F61 修正](c01-f61-fk-conflict-145.md)。

验证来源：实现 `a4b46cd0920d8442d665b9b080e898ce0fa3b706`。focused `TestCredentialDeleter` 包含 exact context/ID/call count、conflict/cause、passthrough/invalid/dependency，以及真实 OpenControllerDB→migrations→Repository.Delete→service 的 success/FK-conflict 链，结果通过。

交付来源：[PR #156](https://github.com/wcyws/xui/pull/156)。
