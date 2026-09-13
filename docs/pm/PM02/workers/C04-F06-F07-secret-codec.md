# C04-F06/F07 SecretCodec

`NewSecretCodec(key []byte) result.Result[SecretCodec]` 接受精确 32 字节 key；Encode/Decode 均返回 result.Result[[]byte]。AES-256-GCM 每次 Encode 使用新随机 nonce；stored 格式为一个 version byte、nonce、authenticated ciphertext/tag。空 Encode/Decode 输入失败。

wrong key、截断、unsupported version 和篡改输入使用同一稳定 decode domain error，不带 plaintext/ciphertext/key。Encode 不改输入，Decode 返回独立 plaintext bytes。CredentialRef{ID} 是 opaque 引用；AuthMaterial{Username,Password,PrivateKey} 只存在内存，由 ResolveAuth 填充一种 secret，SSH consumer 不直接读 ciphertext。

验证来源：public-seam RED/GREEN、round-trip、随机性、wrong-key/tamper/empty/invalid-key 和 remediation tests；补测 rand.Reader failure 以 t.Cleanup 恢复，Decode 两方向 storage independence 通过。此次生产 codec 未因补测而改变；gofmt、credential vet/tests 和当次全量测试通过。

交付来源：[PR #40](https://github.com/wcyws/xui/pull/40)。
