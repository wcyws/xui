# 第二轮跨域文档复核

本批为 [Reviewer #1307](https://github.com/wcyws/xui/issues/1307)，父任务 [#1303](https://github.com/wcyws/xui/issues/1303)。首批阅读与代码核对基线 `4fe503f2d6766d3b5bb7c873f14911e813565163`；恢复后已集成 `1a6d65f4bae24dbeab70a0439a551a084396d1c7`，核对两基线间 `internal/`、`cmd/`、`migrations/` 无差异，以下源码证据继续适用。本报告记录本批实际范围、修订及交给 owning PM 的具体问题，不代表全部文档或产品验收。

## 实际阅读范围

| 范围 | 本批实际读取 |
|---|---|
| 启动与职责 | 全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive/README 索引、routes/REVIEWER、DELIVERY、GITHUB、ZCODE_COLLABORATION、REVIEW_PROGRESS。历史索引目标未默认展开。 |
| PM README | 全文16份、基线2321行：PM00/01/02/03/04/06/07/08/09/10/11/12/13/14/15/16。PM05/17 README 未全文读取，其领域修订已随 main 集成；恢复后全文重读 PM01 最新 README，保留 #1312 已合并内容。 |
| Task | 全文5份：PM00 `c00-f03-nodes-composition-140.md`、`C01-F29.md`；PM01 `n00-f03-xray-service-1188.md`；PM07 `bundle-single-config-1171.md`；PM09 `dashboard-summary-read-contract-625.md`。恢复后全文重读 PM01 已修订的同一份 N00-F03 task。其他 task 未全文读取，包括 PM04/06 的前轮报告所称范围；不承接为本批全文证据。 |
| Catalog | README 全文；FUNCTION_CONTRACTS 与 active CSV 定向读取 C01-F10/F29、C02-F02/F17/F18/F20/F56/F58、C06-F03/F04、C10-F02/F06、C28-F01、N00-F03/N04-F02及对应 caller/callee。API_COMMANDS 只读相关 GET/PATCH/compile 路由及冻结段；reference_manifest 仅检索定位，没有全文审查。 |
| 代码全文 | `internal/controller/tasks/{run,get}.go`、`internal/contracts/task/task.go`、`internal/controller/httpapi/tasks/handler.go`、`internal/controller/httpapi/dashboard/handler.go`、`internal/controller/dashboard/persisted_summary_reader.go`、`internal/controller/store/nodes/list.go`、`internal/controller/app/migrations.go`、`internal/node/xray/start_configured_core.go`、`migrations/node/slots/migrations.go`、`internal/controller/httpapi/drafts/{handler,compile}.go`、`internal/controller/drafts/patch.go`。 |
| 代码局部 | `app/controller.go`构造/Services注入段、`httpapi/router.go`注册段、`cmd/xpanel-controller/main.go`45–95、`drafts/preview.go`1–175。Task update_status、Xray runtime binder 等只作符号/调用定位；测试只定位既有证据，本批未运行产品测试。 |

GitHub fresh 核对了 #140 关闭，以及 #1172/#1184/#1190/#1194/#1280/#1286 的合并 metadata；这些事实仅佐证已读源码，不替代内容审核。未对其他领域全部 Issue/PR、Role 或旧远端任务目录进行全文审核。

## 已修订

1. PM01/02/03/04/06/07/09/10/11/12/14/15/16 共13份 README 的通用 Reference 规则统一链接 [用户要求](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)，要求先实际读适用源码/模板/调用流程，再结合 XUI 择优并记录来源。Supervisor 追加授权 PM13 同一段，删除其默认免读外部源码的豁免。领域参考表、有效规划与合同不变；PM05 同类模板由其自身文档 PR 处理，本批未代改。
2. C02-F56 Task GET 和 C02-F58 Dashboard GET 实际没有 DecodeJSON；删除两条错误 C02-F02 边，并同步 callee 反向 caller、CSV 与完整合同。C02-F58 不读取 range，修正其 Input。API_COMMANDS 的这两条 GET 路由正确，无需改动。
3. C28-F01 的真实 PersistedSummaryReader 先调 NodeRepo.List，再逐节点 GetLatest。补 `C28-F01 → C01-F10`，同步 NodeRepo.List 反向 caller；保留已有 Snapshot 读取边，不把 read model 可用误报为 polling 已完成。
4. C06-F03 实际返回持久 Task，terminal 是 `success`；只由 Task HTTP adapter 映射成 `succeeded`。同步 CSV/完整合同的 Output 与 Result，保留中断任务不得自动重放的有效要求。没有删除 SetPhase、其他 caller 或未实现的有效规划。
5. PM17 提供线索后，本批实际核对 C02-F18/C10-F02 的 PATCH 装配，以及 C02-F20/C10-F06 的预览装配，删除四处“router/app 留后继”的失效说明，同步 CSV `state_contract` 或 `debug_event` 对应字段。#1280 merge `0ff2f4c7`、#1286 merge `0f51283f`；API_COMMANDS 已正确。保存不等于 Push/Apply；其他 caller、Push/Revision/Agent writer 的后继边界保留。

Catalog 共修改10个 Function 行的相关字段，删除2条假边、增加1条真实依赖。Function 数量、点数、ownership、有效规划边均未因“未实现”而删除。

## 交给 owning PM 的已确认问题

以下位置基于上述阅读基线，不是另一套派遣指令；由 Supervisor 协调 owner 在各自文档任务修正，使用前核对当前行号和是否已被并行清理。

| Owner | 精确位置 | 证据与所需修订 |
|---|---|---|
| PM09 | `workers/dashboard-summary-read-contract-625.md:9`、`README.md:151` | 仍称真实 provider/read model 须实现及 offline 是未来输入。真实 PersistedSummaryReader 已处理 offline，`cmd/xpanel-controller/main.go:65`构造 Node/Snapshot repositories 并注入。区分已存在的 read model/HTTP 与尚未闭合的 polling，删除假缺口。 |

原 PM01 N00-F03 消费说明问题已由 [#1312](https://github.com/wcyws/xui/pull/1312) 修正：恢复后逐字核对 README 与 task，均已说明 #1190 及真实 binder/start/进程核对。该项不再列为剩余问题；本 PR 相对最新 main 仅改变 PM01 通用 Reference 一行。PM00 两项已由 [#1314](https://github.com/wcyws/xui/pull/1314) 修正，PM07 后续依赖与旧 Slot 说明也已整理；恢复时实际核对对应任务正文与 PM07 README 相关段，见[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)。

PM09 的 provider/read-model 与 polling 混写问题仍待 owner 处理；续批已全文读该目录 README 和6份任务，并对照实际 command、reader 与 startup，精确定位见[续批报告](REVIEW_2026-09-14_ROUND2_BATCH2.md)。

PM01/03 README 的 Agent config writer/Core/API 同源传递缺口本批只读文字，未完整核对 writer/provider，不判定已解决。PM08/10 README 中的旧 Session 流水已定位，但本批未展开其全部 task 或 Role lifecycle，不用一个时刻的活动状态推定完成或失败。其他领域 task 与未展开源码仍为后续按相关性复核范围。PM01 新增 agent.health 目标差距说明已保留；本批未重验该运行行为，未改动 catalog/API 产品目标。

## 验证与索引交接

本批只验证文档。恢复后自查通过：19个允许文件；14份 README 各仅 Reference 段一行有差异；10个 Function 的指定字段与完整合同对应一致；相关 caller/callee 与 edge 正反向一致；只删除2条假边、增加1条真实边，其余调用边内容不变；534个 Function 的数量、点数、ownership及其余字段不变。253个本地链接/锚点检查通过，`git diff --check` 通过。相对最新 main 未修改业务代码。有效规划、领域 Reference 表、用户原文和保全资源保持。没有运行产品测试、宣称端到端验收或制造 Zcode 投递。

[REVIEW_PROGRESS](REVIEW_PROGRESS.md)登记本批实际范围。全局 `docs/archive/README.md`“本轮有效审查与修订记录”由 Supervisor 增加本报告入口，不由 Reviewer 越权修改。最终 PR、分支和任务收口回执见 #1307。
