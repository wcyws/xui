# C28-F01/C02-F58 Dashboard summary接口

`GET /api/v1/dashboard/summary`使用既有common envelope。provider为 `SummaryReader.GetDashboardSummary(context.Context) (Summary,error)`，handler为NewSummaryHandler/HandleDashboardSummary。

成功HTTP200只含state=ready|not_ready、generated_at、source.kind=persisted_node_snapshots、source.observed_at；时间为Go time.Time对应RFC3339/RFC3339Nano，observed_at取aggregate最老可信观察时间。至少一个真实offline节点使可信aggregate为not_ready，不虚构node counts。

reader缺失/失败或provenance不可信返回domain CodeUnavailable→HTTP503/UNAVAILABLE；service与writer cause按既有handler方式保留。ready/not_ready不得映射成fake空成功。

实现路径 `internal/controller/dashboard`、`internal/controller/httpapi/dashboard`；PR #626提供reader seam与handler，PM00 PR #628注册route，PM16 PR #630接入REST，后续真实command已交付。真实provider/read model仍须实现；不能复用旧“endpoint未注册”作为blocker。

必要证明：exact DTO/envelope/context、nil/typed-nil及provider error的503/cause；不凭reader seam宣称统计主链。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
