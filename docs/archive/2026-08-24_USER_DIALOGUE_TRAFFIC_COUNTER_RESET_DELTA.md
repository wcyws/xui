# 2026-08-24 Xray 原始流量计数器意外清零裁决

本文件保留 N05-F03 `ComputeDelta` 调查后，用户对 Xray 原始计数器意外清零时累计语义的原始表达。
current 合同以 `docs/core/PRODUCT.md`、`docs/user/USER_REQUIREMENTS.md` 与 PM10 current 为准。

> 按照建议, 如果是因为意外导致流量清零, 则加上之前统计到的流量

执行含义：XUI 已持久化的历史累计流量保持不变；同一 Xray boot 内原始 counter 意外回退时，
`delta=currentRaw`，把清零后已经产生的流量继续加到历史累计值。用户主动重置本周期用量是独立流程，
只清 XUI 的 cycle usage，不删除历史 total，不要求重置 Xray 原始 counter 或 raw baseline。
