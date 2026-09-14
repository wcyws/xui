# N10-F03 — 单运行配置 Snapshot collector

`internal/node/metrics/slot_snapshot.go` 提供 `RunningConfigProvider`、`RunningConfigSnapshotCollector`、`NewRunningConfigSnapshotCollector` 与 `CollectRunningConfigSnapshot() (*stateslots.RunningConfigState, error)`。调用链为 N10-F03 → N07-F01 `RunningConfigService.GetRunningConfig()` → N03-F07 `RunningConfigRepo.Get()`；N10-F06 仍是规划 caller。

collector 直接调用 provider，原样返回 state 指针与 exact error；缺记录为 nil,nil，不 wrap、吞错、fallback、retry 或转换。sourceRevisionId 仅是未核实旧来源，不能推定已运行；requested/running revision、Core metadata 和 runtimeState/status 完整语义见 [PM08 #1182 唯一合同](../../PM08/workers/running-state-1182.md)。

[#1184](https://github.com/wcyws/xui/pull/1184) 已合并为 `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，替换了旧双槽 API/collector。PM08 为该片 integrating owner，PM09 保持永久 ownership；[tracking #805](https://github.com/wcyws/xui/issues/805) 与 [PM09 README](../README.md) 保存当前交接。

## 当前证明与未闭合范围

- 当前 `slot_snapshot_test.go` 包含 exact pointer、error identity，以及真实 `OpenStateDB → MigrateStateDB → RunningConfigRepo.Upsert → RunningConfigService → collector` 的读取一致性证明。
- #1184 的六包验证与真实 migration/reopen/registry 证据保存在上方 PM08 合同；本轮只全文核对 collector、测试及直接 service/repository 源码，未重跑产品测试。
- 本 collector 只读取持久观察，未接生产 Agent、N10-F06/完整 Snapshot、中心 polling/parser 或 Dashboard，也不执行 Apply/运行确认。
- 用户已批准的旧双槽替换不影响其他 state、计数/raw baseline、配置/二进制文件和必要失败恢复；[删除批准原文](../../../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)继续有效。

## 固定交付证据

[#807](https://github.com/wcyws/xui/pull/807)、Function [#806](https://github.com/wcyws/xui/issues/806) 记录原 collector 的交付：实现 `446c24e4fdd82c5744d22c11c1635021d5de73d5`、PM accepted head `b962ed7cf8edaa3c7c903d52e0f59703207be3da`、merge `5f9e20300d78d4a73d59dfdf1dd7f0036776f1e7`。这些固定版本的价值是 public provider 原样透传、真实 state DB/repository/service 消费及独立验收证据；其双槽接口已被 #1184 替换。

原版本通过 `go test ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./migrations/node/core ./migrations/node/slots`、对应包 `go vet`、gofmt、diff-check。PM 在 accepted head 非缓存重跑相关验证并检查允许路径/数据流，无 finding。migration consumer 后续断言修正的独有失败与修复记录见 [#828 证据](n10-f03-v5-consumer-assertion.md)。以上结果只属于固定交付版本。
