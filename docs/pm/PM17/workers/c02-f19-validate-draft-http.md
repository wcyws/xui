# C02-F19 — Validate saved Draft over HTTP

## 任务与恢复

Function [#1321](https://github.com/wcyws/xui/issues/1321)，PM [tracking #1253](https://github.com/wcyws/xui/issues/1253)，协调 [#1317](https://github.com/wcyws/xui/issues/1317)。唯一实现分支 `codex/pm17-c02-f19-validate-draft-http`，基线 `81230521df6494158ead3a6be52693fd24c32ba6`。PM `01a0b538-7bf0-7af2-9882-06445c9c5fb8`，Astra/medium、完全访问/never，自有 capi 环境，assigned 2916。唯一 Worker `01a0b53a-fa25-7890-b89f-9d5f9530be5d`，实际 Luna/max、完全访问/never、自有 capi 环境，assigned af0c，已实现并返回最终包；生命周期终态见 tracking。

启动按 [docs/README](../../../README.md) 唯一链：USER_REQUIREMENTS → USER_DIALOGUE 索引 → archive 索引 → 本 Worker route/current；读取 DELIVERY/GITHUB 的相关职责；目标代码/Issue/分支 fresh 核对。无需要展开的历史原文，F05 task 与相邻 F20 task 仅按需读取接口/验证证据。旧文档专项已结束，最新授权 #1317/#1318。

## 冻结最小合同

新增 `DraftValidator` 接口 `ValidateDraft(context.Context,string) (ir.ValidationReport,error)`、`NewValidateHandler(DraftValidator)`，`HandleValidateDraft(w,r) error` 与 `ServeHTTP`。caller 构造 F05 服务与路由，handler 不装配依赖。

`POST /api/v1/nodes/{id}/draft/validate`；body `{}` 用 common.DecodeJSON 空 struct，null/unknown 字段按既有 decoder 接受但没有 override 语义，空body/错误类型/尾随值400 API_BAD_JSON，不调用provider。原 request context/path id 单次交 F05。

- `err == nil`：200 common success envelope，data 原样 `ir.ValidationReport`（valid/findings，所有 warning 与 object/path 保留）。
- `err != nil` 且 `len(report.Findings)>0`：真实 F05 的配置校验报告，仍为200/common success data，`valid:false` 和首个 finding；直接方法返回原 provider error，writer失败时与其 join。`ok`表示已取得校验报告，配置是否通过只看 `data.valid`；不宣称配置通过或编译/Push成功。
- `err != nil` 且无 finding：运行失败，现有 common error envelope/status；provider cause 不丢，不合成 report。缺Draft404，不创建。未知/私有码按common500，invalid400/unavailable503等按既有映射。

公共 Result 失败丢 value，response 的 error mapper不接受details注入，因此使用已有报告data最小表达；不改公共envelope、不新造产品字段，不把运行失败变成功。API_DRAFT_VALIDATE仅事件标识，不新增错误码。服务配置失败首个finding，不承诺全部聚合。

## 允许路径、文档与边界

Worker仅 `internal/controller/httpapi/drafts/validate.go`、`validate_test.go` 和本文件。PM维护 `docs/pm/PM17/README.md`；Supervisor已指定 PM 唯一集成 catalog FUNCTION_CONTRACTS/active_function_ownership 的F19行及 API_COMMANDS 本endpoint说明。Worker不改catalog/README。调用边不变，数量/points/ownership不变。

禁止domain drafts、store/migration、PM04/05/06、common/result、router/app；不编译、不保存/初始化、不推进applied、不Push，无额外抽象/兜底/状态源。业务删除须报PM沿Supervisor取得用户确认。旧c002、六preservation refs、旧stack完全保留。

Worker负责在本task保留真实接口、Reference、修改链路、最小验证、commit/PR/状态，整理失效文字；跨ownership current/历史/索引缺口提交PM，不自行修改。冲突按 Worker→PM→Supervisor；普通技术先读Reference自主择优，关键业务/范围冲突携精确证据上报。Worker不读取、管理或等待Zcode。

PM integration addendum: Supervisor additionally authorizes PM to update, within
the same product PR, `FUNCTION_CONTRACTS` C10-F05 State/side effect and the
active CSV F05 `state_contract`. The PM may mark C02-F19 as consumed by the HTTP
handler; production router/app integration is now supplied by PM00 #1323; C19-F01
remains a successor. Other fields, calls, and ownership stay unchanged. The
Worker does not edit the catalog.

## Reference 与最小证明

实读 3x-ui pin `2730e4d071ae7d05225d44930463fccfa89b630e`，缓存 `/tmp/xui-pm06-c17-f07/3x-ui`：`internal/web/controller/xray_setting.go:479-490` geodataValidate、`internal/web/controller/util.go:120-180` 的 jsonMsg/jsonObj/jsonMsgObj，以及 getXraySetting。采用校验结果作为数据、薄 service 调用；按 XUI common 区分运行错误，拒绝参考所有错误均 200、原 error 文本回显、healing/default/保存或重启。无需新 Reference ID。

实现最小真实 HTTP→F05→生产 migration/SQLite/Draft/PM04→BuildNodeIR 验证：成功warning、配置失败 finding/object/path、缺Draft零插入、运行故障不成功、成功/失败 Draft 不变并 reopen，成功身份不变并 reopen；注入测试只补原context/path/一次调用和provider+writer cause。沿现有 compile_test.go 可复用真实fixture，不修改其文件。PM在自己assigned目录对固定head独立运行本范围必要测试并review。禁止用注入测试冒充真实持久链、无关全仓测试/覆盖率工程。无允许未完成债或workaround。

## Worker 实现与验证记录

- 新增 `DraftValidator`、`NewValidateHandler`、`HandleValidateDraft` 和 `ServeHTTP`，仅解码空 request struct；成功直接返回 F05 原 `ValidationReport`。F05 带 findings 的配置失败写 200 success data 并由直接方法保留原 error；零 report 运行失败沿 common error envelope，所有 writer/provider cause 通过既有 `joinErrors` 保留。
- 产品代码仅为 `internal/controller/httpapi/drafts/validate.go`；测试仅为本文件允许的 `internal/controller/httpapi/drafts/validate_test.go`。未改 common/result、domain/store/migration、router/app 或其他 PM 文件。
- `gofmt`、`git diff --check` 与 `PATH=/usr/local/go/bin:$PATH go test ./internal/controller/httpapi/drafts -run 'TestHandleValidateDraft' -count=1 -v` 已通过。注入测试证明原 context/path 单次调用、body contract、两种 report/error 分支及 writer cause；真实 HTTP 测试复用 `seedCompileFixture`，覆盖成功 warning 的真实 PM04/Draft/BuildNodeIR 链、配置失败 finding/object/path、缺 Draft 404 零插入和 closed-DB 运行故障 500 无 data。
- 成功 warning 路径核对 Draft 的 version/time/document、PM04 client identity，并在 reopen 后再次核对均不变。配置失败路径核对 Draft 不变并 reopen；本项不把失败路径声明为已验证身份不变。
- 产品实现固定 head 为 `108af825`；唯一产品 PR [#1322](https://github.com/wcyws/xui/pull/1322)（`PM17/C02-F19 Validate saved Draft over HTTP`）已创建，`Closes #1321`、关联 PM tracking `#1253`。后续本分支仅追加本 task 文档交付记录，产品代码固定 head 不变。

## PM 独立验收与下游交接

PM assigned 2916 固定产品 `108af825ee9931b2e62fdb5ecf942e735bf220d1`，独立运行 `PATH=/usr/local/go/bin:$PATH go test ./internal/controller/httpapi/drafts -run 'TestHandleValidateDraft' -count=1 -v`，10 项顶层测试 PASS；日志 `/tmp/pm17-f19-acceptance.log`。[PR 验收](https://github.com/wcyws/xui/pull/1322#issuecomment-5732751041)。gofmt/diff-check 通过。预审补充闭库及两分支 writer cause 后，在上述固定 head 一次终验，无后续产品修改。

三个真实 HTTP server 场景消费生产 migration/SQLite/Draft/PM04→F05→BuildNodeIR；闭库场景使用真实 request/recorder 与 F05，500 且无 data，并保留数据库实际 BeginTx cause。注入测试仅补 context/path/一次调用/body/错误传播。成功 Draft/身份 reopen 不变；配置失败 Draft reopen 不变。未将注入测试或局部 handler 测试称为生产 router/app 装配。

Worker final `f6be0157fa20c66cc301d8433e564762917692ca` 只增 task 文档，验收和 final 的 adapter 树同为 `7edc1169466bf22273d3b2f81f60560e123f9fa6`。PM 后续仅集成 README/task 与授权 catalog：F19 的输入/输出/状态/错误/验证、API 本 endpoint wire，以及 F05 两处 consumer 状态。534 IDs/points/ownership/calls/调用边不变；表与 CSV 对应字段一致，相关本地链接通过。

PM00 [#1323](https://github.com/wcyws/xui/issues/1323) 已在 BuildController 复用同一 caller-owned DB/transactor 与 Draft/Client repositories 构造 F05 ValidationService，注入 Services.DraftValidator，由 BuildRouter 将 `httpdrafts.NewValidateHandler` 注册到本 POST。body `{}`；data.valid/findings 是报告；运行故障 common error。装配验收与实际 merge 证据见 [PM00 task](../../PM00/workers/draft-validate-composition.md) 及 [tracking #17](https://github.com/wcyws/xui/issues/17)。无编译/保存/初始化/applied/Push。

唯一 Issue #1321、PR #1322；实际合并 SHA、产品树比较、Worker 归档、分支/worktree 清理以 tracking #1253 最终回执为准。PM 工作区 2916 本轮没有缺失/恢复或新增锁，由 Supervisor 管理其生命周期。c002、六 preservation refs、旧 stack 未改。Zcode: none（#287 需要新增 Reference ID，本片复用既有证据；#288/#289/#292 UI/export Reserve 不相关）。
