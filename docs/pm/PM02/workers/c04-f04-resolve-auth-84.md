# C04-F04 ResolveAuth

NewAuthResolver(CredentialGetter,SecretCodec) 提供 ResolveAuth(ctx,CredentialRef) (AuthMaterial,error)。顺序 input/dependencies→exact Get→persisted username/kind validation→Decode→material。

CredentialRef.ID 非空且无首尾空白，不 trim；getter/Decode error 原样返回，persisted invalid material 在 Decode 前失败。所有失败 zero material，diagnostic 仅 event/phase/credential_id；成功仅填 Password 或 PrivateKey，fresh decoded bytes 交 caller，resolver 不保存副本。

验证来源：实现 `3feaa9e`，code/test handoff `26076fdcc930942c418d29e4542532725c7f30f5`。外部 public API 测试真实 Open/migrations→Encode/Create→close/reopen→Resolve，证明两种材料、fresh bytes、mutation isolation、ciphertext 和 schema/rows 不变；invalid/getter/codec/cause tests、focused/race/vet/当次全量测试通过。

交付来源：[PR #85](https://github.com/wcyws/xui/pull/85)。
