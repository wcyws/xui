# N03-F10 — CounterRepo.Get(scope)

`CounterRepo.Get(scope TrafficScope) (TrafficCounter, error)` 从调用方已打开、已迁移的 Node state DB 读取精确 `(scope_type, scope_id)` 行。实现为 `internal/node/state/counters/repository.go`。

参数化 SELECT 返回 `Scope`、lifetime uplink/downlink、`CycleUsage`、`LastRawUplink`、`LastRawDownlink`、`XrayBootID`、`UpdatedAt`。本函数只读，不管理数据库生命周期；[N05-F01](n05-f01-collect-traffic-once.md) 已随 [#1349](https://github.com/wcyws/xui/pull/1349) 交付，从此取得持久 raw/boot baseline。

成功记录 `COUNTER_REPO_GET` debug；missing 返回 domain not-found 并保留 `sql.ErrNoRows`，依赖、读取或时间解析失败保留 cause。写回由 [N03-F12/N05-F04](n03-f12-n05-f04-independent-cycle-delta.md) 完成，现已包含独立 cycle delta 与 raw/boot 原子更新。

## 固定版本证据

[Issue #757](https://github.com/wcyws/xui/issues/757)、[PR #758](https://github.com/wcyws/xui/pull/758)、[tracking #715](https://github.com/wcyws/xui/issues/715)；实现 `850f523bf471029a86802160e6d8fed4ba7d7745`。原 focused package/migration tests、vet、gofmt、diff/path check 通过，证明 exact scope、全部返回字段、not-found identity/cause、重开 DB 后读取。该叶子验证不代表采集调度、额度或全局账本完成。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
