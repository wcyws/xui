# C02-F20 — HandleCompileDraft HTTP adapter

PM17；[Function #1282](https://github.com/wcyws/xui/issues/1282)；[已合并 PR #1284](https://github.com/wcyws/xui/pull/1284)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)。本文保留接口与验证证据，当前领域入口见 [README](../README.md)。

## 冻结合同

PM17 / Function C02-F20 HandleCompileDraft. Tracking #1253.

目标：POST /api/v1/nodes/{id}/draft/compile 一次调用真实 CompilePreview(ctx,nodeID)，返回保存配置的完整编译预览与 Trace。基线 21412d1da82143e688ba96dd670e27da4b2673a4。

输入：路径 id、request context；使用 common.DecodeJSON 到空请求结构，客户端发送 {}；unknown 字段按现有 common 忽略，null 按原生空结构解码接受，空 body/错误类型/尾随值 API_BAD_JSON。无 target/Core/API/patch override。输出：common envelope，data 为 CompileDraftResponse，12个 CompiledNode 字段用 snake_case；json 用 json.RawMessage 传输最终 JSON 对象，config/maps/warnings/validation/trace 保留 provider 值与嵌套类型。错误沿 common 映射，保留返回 cause，不新造公共错误码。

调用：C02-F01→F20→C02-F02/C10-F06/C02-F03；生产 router/app已由PM00 #1286接入。
实现位于 internal/controller/httpapi/drafts/compile.go、compile_test.go。

最小验收：真实HTTP→F06→生产migration/SQLite/PM04/BuildNodeIR/CompileNode；JSON可读、Trace与完整产物同源；缺Draft/坏请求/真实编译失败无持久写或建行，保存Version/时间/Document不变，必要context/cause证明。不重复整套Core终验。

范围外：GET/F01、PATCH修改、domain/store/compiler/common/app/router/migration/go.mod、provider合同、Profile造假、保存/版本/applied/Push、旧stack/Role/保全资源。无workaround或授权未完成债。

Reference：3x-ui 实读证据 commit 2730e4d071ae7d05225d44930463fccfa89b630e（未改变 manifest pin），controller/xray_setting.go:77-137 的 RawMessage JSON运输、server.go:332 配置读取；采用真实service/JSON输出，拒绝模板healing/default/重启。普通HTTP细节按XUI handler/common冻结。

## 实现交接

接口冻结：`DraftCompiler.CompilePreview(context.Context,string)(compiler.CompiledNode,error)`；`NewCompileHandler(DraftCompiler) *CompileHandler`，实现ServeHTTP和`HandleCompileDraft(w,r) error`。复用已有joinErrors。`CompileDraftResponse`显式12字段，node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace；只将JSON字节转json.RawMessage，其余逐字段原值透传、嵌套命名跟随现有provider类型。common.DecodeJSON空struct请求保证既有F02调用边，不添加自定义校验。null与unknown字段依原生decoder接受但不参与编译输入。成功200；NotFound404、Invalid400、Unavailable503、私有码/未知错误500按common。API_DRAFT_COMPILE仅catalog事件不新增错误码。

测试可借鉴当前preview_test/handler_test真实fixture方式，但只证明本HTTP片：至少一个真实已保存VLESS配置+真实PM04身份/绑定+显式API/target+合法raw patch，验证可读JSON/maps/Trace、同保存值、重开持久不变。必要缺Draft不建行、缺Profile真实错误与坏body不调用、context/nodeID一次调用及cause/writer可观察。不要复制F06全部矩阵或加入生产fake provider。产品不依赖本测试fixture。

Reference 实读缓存 `/tmp/xui-pm06-c17-f07/3x-ui`（证据 commit 2730e4d）；读取上述 controller 函数与其 service GetConfigJson。

## 实现与验证证据

已在 detached Worker commit（父提交 `2611b78c`；final `2d4053b502c2b5829d4ff52ba2673a4b4a9875c2`）完成，仅修改本 task、
`internal/controller/httpapi/drafts/compile.go` 和
`compile_test.go`。HTTP adapter 使用冻结 `DraftCompiler.CompilePreview(ctx,nodeID)`，DecodeJSON
空 DTO、一次 F06、common envelope/错误映射和现有 `joinErrors`，返回完整 12 字段；JSON 为
`json.RawMessage`，其他 provider 类型逐字段透传。

Reference 已实读固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的
`internal/web/controller/xray_setting.go:77-137`、`internal/web/controller/server.go:332-338`
及 `internal/web/service/server.go:1463-1478`：采用 RawMessage/真实 JSON 输出，不引入 healing、默认值或重启。
未展开非必要历史 task。

原 Worker 的运行环境补充：当时 PATH 无 Go，安装了 `/usr/local/go` 1.25，未修改 go.mod；PM 独立验收沿用自身工具链。

验证：`gofmt`、`git diff --check`，以及
`PATH=/usr/local/go/bin:$PATH go test -count=1 ./internal/controller/httpapi/drafts ./internal/controller/drafts`
均通过。真实 HTTP 测试覆盖 migration/SQLite、PM04 client/binding、PreviewService/F06、BuildNodeIR/
CompileNode、config/json 等价、最终 Trace 指针、坏请求/失败/缺 Profile/缺 Draft 无写，以及重开
数据库保存不变；未重跑 Core 整套终验。Worker已自然native completed/error=null并由PM归档，无Active Worker。

PM在assigned f96d对fixed `5a0dcb23bf1885ebb86830d44b64fe749cefd8a4`独立运行7项TestHandleCompileDraft*、gofmt/diff-check PASS；[持久验收](https://github.com/wcyws/xui/pull/1284#issuecomment-5655362586)。Worker final与验收adapter tree均为 `2c42acb624d4570a015ded961e2a38cd1bcf0233`；只追加task文档，产品未变，不重复Core终验。PR最终合并与Issue/branch/worktree收口见[tracking #1253](https://github.com/wcyws/xui/issues/1253)。PM00 #1286已完成生产接线；不保存/改版本/applied/Push。

PM阶段性索引整理：README已索引本task并保留F06/F18等有效能力证据；精确catalog只F20与直接邻居，四条existing edges不变；Supervisor另授权F18 API_COMMANDS状态句改为#1280已消费。全局STATUS/archive归Supervisor。
