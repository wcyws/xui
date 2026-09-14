# N05-F04 — ApplyCounterDelta

## 当前接口

```go
func (s *CounterService) ApplyCounterDelta(scope counters.TrafficScope,
    directionalDelta counters.TrafficDelta, cycleDelta, rawUplink, rawDownlink int64,
    xrayBootID string) (counters.TrafficCounter, error)
```

`internal/node/traffic/counter_service.go` 的 `NewCounterService` 接收具有相同 `AddDelta` 签名的 provider；真实 provider 是 `*counters.CounterRepo`。本服务只原样调用一次 N03-F12，返回 committed counter 或原 error identity/cause，不加 wrapper、日志、retry 或 mode 计算。

完整数据流是未来 N05-F01 给出 scope/directional delta/独立 cycle/raw/boot → N05-F04 → N03-F12 的单条 SQLite UPSERT/RETURNING。raw baseline 与 boot 更新已在真实写链内；N05-F01 尚未实现。当前原子/独立 cycle 证明见 [后续修正](n03-f12-n05-f04-independent-cycle-delta.md)，不能再以旧两参数签名调用或把 raw/boot 排除在写链外。

## 初次 service 交付证据

[Issue #746](https://github.com/wcyws/xui/issues/746) / [PR #747](https://github.com/wcyws/xui/pull/747)，tracking [#715](https://github.com/wcyws/xui/issues/715)。原实现 `b5a958d9`、handoff `233617a4df707c00b67881277678057ed137d96d`；accepted product `8f438e8e30062f6a0c5b44d4c6b8778cf8497bbc`，merge `b647199092504ec06691835f81097ae32960bbdd`。原 Issue/Worker/分支/临时工作区已收口。

`counter_service_test.go` 在真实 SQLite、traffic migration 与 CounterRepo 上验证 exact scope/directional delta、total/cycle 持久化和 committed return；未迁移 DB 的失败保留 DomainError code、operation 和 cause。基线 `01fcaa572f1409dfad88f35a890658d39d99af18` 及该交付的 focused test/vet、gofmt 通过；原全仓运行只复现既有 permission-probe 环境失败。PM fixed-head Standards 为 0 hard / 0 smell，Spec 为 0 findings；三个文档 finding 在原分支修正。

这是初次 service-to-repository 的版本证据；后续 #760/#814 扩充后的完整参数与写回行为以上方当前接口为准。没有本片功能债或临时变通；不能据 service 交付宣称所有采集前提已具备。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
