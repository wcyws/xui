# C11 Neutral IR基础接口

已交付C11-F01 NormalizeDraft、F02 ResolveReferences、F03 ValidateGraph、F05 ComputeIRFingerprint。PM05自有`NodeDraft`、`GlobalClient`、`Profile`、`NormalizedDraft`、`ResolvedIR`、`NodeIR`是最小中性视图，不是PM17持久化实体或PM10账本。

- NormalizeDraft深拷贝输入，稳定排序、清理UI-only字段、返回确定性warnings；实际默认值以types/normalize实现为准。
- ResolveReferences解析Client与显式Profile引用，opaque Profile payload保持独立副本；空/缺失引用返回 `xray.ir.validation_ref_missing`，Context含object_id/object_type/ref/path。
- ValidateGraph检查ID/tag、悬空依赖、端口冲突、真实环及可达性，返回稳定ValidationReport；P0 inbound仅VLESS/Hysteria2，不生成Xray JSON。
- ComputeIRFingerprint保留json.Number，以去零系数和任意精度十进制指数规范数字，不经过float64、不按巨大指数展开；集合/key/格式顺序无关，真实ID/配置/依赖变化会改变SHA-256，Profile.Name仅展示不入fingerprint。

Traffic Policy只携带独立引用，不保存额度或修改账本。当前OutboundConfig仅有一个DependencyOutboundID建图边。此基础包不包含 typed builders/compiler；它们已有独立实现，见 PM05/PM06 current。C11-F04 已按 [精确合同](C11-F04.md) 在父包构建同次 neutral/typed 薄聚合，保留本 neutral 视图；现有 fingerprint 不覆盖 typed stream、API 或 raw patch，不能冒充完整编译缓存键。

实现路径：`internal/xraymodel/ir`。必要证明包括输入不变、引用错误cause/context、真实环、warnings顺序、9007199254740992与9007199254740993不折叠及等值数字fingerprint一致。PR #30、merge `71f45f8`记录package tests/vet及该时点全仓测试通过。

基础包验证记录对应所列交付版本；C11-F04 的真实调用与 compiler 消费验证见其任务和 PR #1242，未重跑本基础包原测试矩阵。当前分工和产品语义见 [PM README](../README.md)。
