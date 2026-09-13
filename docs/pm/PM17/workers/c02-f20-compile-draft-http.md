# C02-F20 — HandleCompileDraft HTTP adapter

## 唯一启动链与职责

从create_thread实际assigned cwd的 docs/README.md → docs/user/USER_REQUIREMENTS.md → docs/user/USER_DIALOGUE.md（仅索引）→ docs/archive/README.md（仅索引）→ 本Worker route/task `docs/pm/PM17/workers/c02-f20-compile-draft-http.md`。再读DELIVERY/GITHUB及相关目标代码；不通读其他PM或历史。正式Worker Luna/max，完全访问/never，当前用户自己的HOME/CODEX_HOME/config/auth/token、sudo能力和GH身份，禁止输出密钥；只在assigned树工作，不另建worktree、不操作共享/work/xui或其他Role树。

PM管理唯一分支 `codex/pm17-c02-f20-1282`、Issue #1282、PR；Worker从冻结提交detached实现和提交，不建第二分支/PR、不自行合并。Worker仅允许 `internal/controller/httpapi/drafts/compile.go`、`internal/controller/httpapi/drafts/compile_test.go`、本task。README及精确catalog由PM修改。

Worker阶段性整理本task的current、实现/测试/Reference与交接证据，删除失效状态保留有效合同，不堆顶部；需要领域/全局索引或历史迁移时给PM精确位置，不越权。仅按需展开 c10-f06-compile-preview.md 与 c02-f18-patch-draft-http.md 的接口/Reference；不恢复旧Role或重验已交付整套Core。Worker→PM17→Supervisor为冲突链；普通技术依Reference自主，关键业务/范围/未经授权业务删除上报PM，不直接问用户。不读取管理等待Zcode。

## 冻结合同

PM17 / Function C02-F20 HandleCompileDraft. Tracking #1253.

目标：POST /api/v1/nodes/{id}/draft/compile 一次调用真实 CompilePreview(ctx,nodeID)，返回保存配置的完整编译预览与 Trace。基线 21412d1da82143e688ba96dd670e27da4b2673a4。

输入：路径 id、request context；使用 common.DecodeJSON 到空请求结构，客户端发送 {}；unknown 字段按现有 common 忽略，null 按原生空结构解码接受，空 body/错误类型/尾随值 API_BAD_JSON。无 target/Core/API/patch override。输出：common envelope，data 为 CompileDraftResponse，12个 CompiledNode 字段用 snake_case；json 用 json.RawMessage 传输最终 JSON 对象，config/maps/warnings/validation/trace 保留 provider 值与嵌套类型。错误沿 common 映射，保留返回 cause，不新造公共错误码。

调用：C02-F01→F20→C02-F02/C10-F06/C02-F03；生产 router/app由PM00后继接入。
允许产品仅 internal/controller/httpapi/drafts/compile.go、compile_test.go；文档仅 docs/pm/PM17/README.md、workers/c02-f20-compile-draft-http.md，以及 catalog active_function_ownership.csv、FUNCTION_CONTRACTS.md、active_call_edges.csv、API_COMMANDS.md 中 F20及直接邻居必要字段。Worker仅两产品文件及本task；PM维护README/catalog。

最小验收：真实HTTP→F06→生产migration/SQLite/PM04/BuildNodeIR/CompileNode；JSON可读、Trace与完整产物同源；缺Draft/坏请求/真实编译失败无持久写或建行，保存Version/时间/Document不变，必要context/cause证明。不重复整套Core终验。

范围外：GET/F01、PATCH修改、domain/store/compiler/common/app/router/migration/go.mod、provider合同、Profile造假、保存/版本/applied/Push、旧stack/Role/保全资源。无workaround或授权未完成债。

Reference：已登记3x-ui pin 2730e4d071ae7d05225d44930463fccfa89b630e，controller/xray_setting.go:77-137 的 RawMessage JSON运输、server.go:332 配置读取；采用真实service/JSON输出，拒绝模板healing/default/重启。普通HTTP细节按XUI handler/common冻结。


## 实现交接

接口冻结：`DraftCompiler.CompilePreview(context.Context,string)(compiler.CompiledNode,error)`；`NewCompileHandler(DraftCompiler) *CompileHandler`，实现ServeHTTP和`HandleCompileDraft(w,r) error`。复用已有joinErrors，勿修改handler.go。`CompileDraftResponse`显式12字段，node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace；只将JSON字节转json.RawMessage，其余逐字段原值透传、嵌套命名跟随现有provider类型。common.DecodeJSON空struct请求保证既有F02调用边，不添加自定义校验。null与unknown字段依原生decoder接受但不参与编译输入。成功200；NotFound404、Invalid400、Unavailable503、私有码/未知错误500按common。API_DRAFT_COMPILE仅catalog事件不新增错误码。

测试可借鉴当前preview_test/handler_test真实fixture方式，但只证明本HTTP片：至少一个真实已保存VLESS配置+真实PM04身份/绑定+显式API/target+合法raw patch，验证可读JSON/maps/Trace、同保存值、重开持久不变。必要缺Draft不建行、缺Profile真实错误与坏body不调用、context/nodeID一次调用及cause/writer可观察。不要复制F06全部矩阵或加入生产fake provider。产品不依赖本测试fixture。

Reference只读缓存 `/tmp/xui-pm06-c17-f07/3x-ui`（HEAD已核对2730e4d）；实际阅读上述controller函数与其service GetConfigJson。不得切换修改Reference checkout；也可在assigned ignored reference_projects定向下载exact raw。

## 当前执行与证据

PM `01a09c0d-cdd2-7e22-8af9-275fda494e00` assigned f96d，真实Astra/medium/danger-full-access/never、自有capi环境/sudo uid0/GH wcyws已核验。Worker待创建；基线21412d1。实现/最小验证/自然最终短包待Worker补全，随后PM独立验收并收口。
