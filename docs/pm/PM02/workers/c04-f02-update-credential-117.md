# C04-F02 UpdateCredential

CredentialUpdatePatch 对 name/type/username/secret 使用可选指针；nil=absent。UpdateCredential 校验 patch、exact context/ID 调用 C01-F58 Get 一次，absent secret 复制原 ciphertext；present 非空 secret 复制后 C04-F06 Encode 一次。合成 entity→C01-F59 Update 一次→MaskCredential 只投影 exact returned entity。

返回 view 的[现行 API 合同](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`；当前生产 MaskCredential 已统一四字段，不回传 username、secret、ciphertext 或 created_at。下述原更新链验证保留其当时范围，四字段生产投影证据见 [Node onboarding](node-onboarding.md)。

失败在 Update 前零写，Update failure zero view；cause 保留，diagnostics 不含 credential material。该 service 不直接依赖 SSH transport，旧独立构造方式保持。按 [#2003完整合同](credential-invalidation.md#唯一结果与行为合同)，实际type/username变化或显式非空secret成功保存后，PM02窄来源在返回view前以原context一次NodeRepo.List(NodeFilter{})，只选CredentialID精确等于已保存ID；C00-F08将该来源绑定到原shared CloseConnection，逐Node继续并聚合真实close cause。name-only/相同type和username/Get-Encode-Update失败不通知；已提交list/close失败保成功view并记安全warning，不回滚或自动重试。解除后的新更新不查旧映射/调用旧pool；host trust和独立业务状态保持。该链的实际实现、输入/oracle及PM独立新认证证明只取2003，原118证明不覆盖失效接线。

验证来源：实现 `96a60cd4bb8599d28e4bd55f33c1d6e1949ea1ad`，reviewed head `0dc6760b5c46136cc420435a7351e82cca103e84`。focused `TestCredentialUpdater` 覆盖单/组合 patch、bytes isolation、顺序/context/ID、validation/Get/Encode/Update cause，通过。

交付来源：[PR #118](https://github.com/wcyws/xui/pull/118)。
