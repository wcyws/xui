# N03-F12 / N05-F04 — 原子 raw/boot 写回证据

当前 N05-F04 与 N03-F12 使用同一完整参数序列：`scope, directionalDelta, cycleDelta, rawUplink, rawDownlink, xrayBootID`。service 原样单次转发，repository 同一 SQLite UPSERT 累加 directional lifetime totals 和独立 cycle usage，替换 raw/boot，返回 committed `TrafficCounter`。完整当前合同见 [独立 cycle 修正](n03-f12-n05-f04-independent-cycle-delta.md)。

raw/boot 写回已实现，不再是 N05-F01 的缺失 provider。N05-F01 采集编排、实际已应用身份映射与资格/Agent 消费仍未闭合；已有 policy 存取和身份/编译输出见 [PM10 README](../README.md)。

## 固定版本证据

[Issue #759](https://github.com/wcyws/xui/issues/759) / [PR #760](https://github.com/wcyws/xui/pull/760)，tracking [#715](https://github.com/wcyws/xui/issues/715)；实现 `7b471acec525f868b16f74d6509ee2f0761f2636`。本次交付在 repo/service seam 增加 raw uplink/downlink 与 boot ID；独立 cycle 参数的后续交付为 #814。

原路径为 `internal/node/state/counters/**`、`internal/node/traffic/counter_service.go` 及其测试，未增加 schema/migration。SQLite/service focused tests 证明 exact scope、insert/update 累计与 raw/boot 同次提交、returned equals persisted、repository failure identity/cause 经 N05-F04 不丢失；focused state/traffic tests、vet、gofmt、diff/path check 通过。没有 wrapper、retry、fallback 或新增业务状态。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
