# C02-F18 — HandlePatchDraft HTTP adapter

[Function #1277](https://github.com/wcyws/xui/issues/1277) / [tracking #1253](https://github.com/wcyws/xui/issues/1253)。唯一branch `codex/pm17-c02-f18-1277`，PM建立唯一PR；Worker在实际assigned树detached提交，不创建分支/PR、不push。

## Worker route/current

唯一启动链：assigned cwd的docs/README.md → docs/user/USER_REQUIREMENTS.md → docs/user/USER_DIALOGUE.md索引 → docs/archive/README.md索引 → 本task（Worker route/current）；再读PM17 README、完整DELIVERY/GITHUB、PRODUCT中心保存/身份边界及F18直接合同与代码。核验真实Session Luna/max/danger-full-access/never和当前用户自己的HOME/CODEX_HOME/config/auth ownership、sudo/GH，绝不输出密钥。先回报启动短包，PM核验后开始实现。

仅实际assigned树工作，不手工另建替代树、不操作共享/work/xui或其他Role树。Worker允许产品仅internal/controller/httpapi/drafts/**、文档仅本task；PM整理README/catalog。不得修改domain/store/common/router/app/其他领域或go.mod/migrations，不删除业务代码。普通技术先实读Reference再自主择优；关键业务选择、路径冲突、未授权业务删除沿Worker→PM17→Supervisor。

每阶段及收口直接整理本task current/实现/验证，保留有效合同和证据，不只追加顶部；超权限的领域/全局索引与历史迁移给PM精确位置。接口证据见 [C10-F02](c10-f02-patch-draft.md) 与 [PM独立验收](https://github.com/wcyws/xui/pull/1274#issuecomment-5654761002)，不恢复旧Role。#1253 comment5653647172只在触及旧stack时精确读；共享/work/xui、c002 ref/归档、/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*全部保全。Worker不读取、管理或等待Zcode。

## 冻结实现合同

冻结接口：`httpdrafts.NewPatchHandler(DraftPatcher) *Handler`，`DraftPatcher.PatchDraft(context.Context,string,drafts.Patch)(drafts.Draft,error)`，`HandlePatchDraft(http.ResponseWriter,*http.Request) error`，并提供 `ServeHTTP`。`r.PathValue("id")` 与原 context 直传 F02 一次。

JSON body 为对象，字段 `inbounds`、`outbounds`、`core`、`raw_patch` 可选，沿用现有 typed Document 字段结构。未提供保留；列表完整替换、`[]` 清空；Core `{}` 保存明确未配置态；`raw_patch` 是 `{ "present": bool, "value": JSON }` carrier，内部 absent/null/value 与大数文本保留。顶层 null、四组显式 null、类型错误/空 body/尾随值由公共 DecodeJSON 返回 API_BAD_JSON。未知字段按现有 JSON adapter 惯例忽略，不映射到 domain Patch；不接受 Version/schema/Traffic Policy/Quota/身份修改语义。`{}` 是合法空 patch，仍保存并递增。正常响应 common Result envelope 的 data 为原持久 Draft（node_id/draft_version/document/created_at/updated_at），request_id 贯通；F02错误使用现有domain映射，handler返回保留provider与writer cause。API_DRAFT_PATCH为事件标识，不新增公共错误code。

链路 C02-F01（后继装配）→F18→C02-F02/C10-F02/C02-F03，拓扑不变。F02负责F21读/创建→Version+1→F22保存；新行首次patch=2，无CAS/跨调用事务保证，失败可保留F21初始化空行。F03 caller Version合同不变。

## 允许路径与最小验证

Worker只新增或修改 `internal/controller/httpapi/drafts/**` 和本task。参考现有nodes.HandleUpdateNode的context/path/common Result与cause传播，但不搬入无需求reflect/nil防御框架，不做额外验证机制。

最小证据：真实Controller migration + repository + F02 + handler，通过本地ServeMux发HTTP JSON并核验实际数据库保存、未选字段保持、列表清空、RawPatch三态与大数、版本递增/空patch；错误输入不改原行，必要provider/write cause。PM独立fixed-head验收，随后原PR合并与生命周期收口。产品不宣称Controller路由上线或Push/apply完成。

命令：`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`，gofmt、git diff --check；不全仓测试、不重验旧Function。可参考drafts/replace_test.go真实DB fixture形状，但不修改旧测试。

## Reference实读与采用

Reference实读 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` controller/xray_setting.go:142-164与service/xray_setting.go:136-223、setting.go:347-390；采用HTTP→service持久化与错误传播，不采用form编码/模板healing/自动重启/默认值。JSON字段与presence沿XUI nodes handler/common和现有typed Document。源码缓存 `/tmp/xui-pm17-f18-evidence/reference/xray_setting.go`（controller）、`/tmp/xui-pm17-f03-evidence/reference/xray_setting.go`（service）、`/tmp/xui-pm17-f21-preservation/reference/3x-ui/internal/web/service/setting.go`。Worker必须实际复读相关函数。无新Reference ID或pin变更。

## 已实施实现与验证（2026-09-14）

Worker在 assigned `/home/capi/.codex/worktrees/9f87/xui` 的 detached 冻结提交
`f0239f537432e8ab37fb901f5b9bbe7804bb021b` 上实施；当前用户 `capi` 的
`HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、`config.toml/auth.json` ownership、
`sudo -n id -u=0` 和 GitHub 身份 `wcyws` 已核验。未创建分支/工作树/PR，未 push，未操作共享
`/work/xui`、其他 Role 树或保全资源。PM 已 fresh 核验 Worker 使用 Luna/max、
danger-full-access/never 与 assigned cwd。

产品仅新增 `internal/controller/httpapi/drafts/handler.go` 与 `handler_test.go`。handler 提供
`NewPatchHandler`、`ServeHTTP`、`HandlePatchDraft`，复用公共 `DecodeJSON` 与
`WriteAPIResultContext`，将 `r.PathValue("id")`、原 request context 和四组 presence-aware
typed DTO 传给 C10-F02 一次；成功返回真实完整 Draft，provider/writer cause 保留。
`PatchDraftRequest` 拒绝顶层/四组显式 null，允许 `{}`，忽略未知字段；raw carrier 使用
`json.RawMessage` 保留 absent/null/value 与大数文本。没有修改 domain/store/common/router/app、
其他领域、go.mod 或 migrations，也没有删除业务代码或增加 workaround。

focused 验证已通过：
`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`。
真实测试经本地 `http.ServeMux` → handler → C10-F02 → Controller migration/repository，证明
首次 patch=2、未选组保持、列表 `[]` 清空、Core `{}` 未配置、RawPatch absent/null/大数、空 patch
递增、错误输入不写原行、完整 response envelope 及 provider/writer cause。`gofmt` 与 `git diff --check`
均通过。

## PM独立验收与交付

Worker final `8034866fc1ce6591ec494aeb1196564b55559769`；PM在自身assigned c15a/xui集成并验收fixed `da9aded44d86689342ee68ad94065bbf993011b8`，两者adapter产品树均 `bb69302f64c074e02ea19bcc0a78a18da3ffe898`。PM全文核对实现、最小测试、字段转换/调用/数据流，并fresh执行focused命令5/5 PASS，gofmt/diff-check PASS；[独立验收](https://github.com/wcyws/xui/pull/1278#issuecomment-5654986123)，日志 `/tmp/xui-pm17-f18-evidence/pm-tests.log`。

实际证据：首次HTTP四组配置保存version2；`{"outbounds":[]}`保存3并完整保持inbounds/Core/raw；Core空对象保存4；RawPatch present/null保存5、absent保存6；空对象保存7；`{"core":null}`返回400且数据库仍为7，重开读回同一Document/Version。大数原文本、原context/path、完整Draft envelope和provider/writer cause均由最小测试证明。

PM要求去重复RawPatch carrier并完整比较未选inbounds已落实；本PR新写无需求传输防御经复核简化，无既有业务代码删除、无业务合同变化。未修改domain/store/common/router/app/go.mod/migrations。F18及4个直接caller/callee精确合同与API说明已同步，拓扑不变。

Worker自然native completed/error=null，归档前9f87 clean detached at final，已由PM归档。唯一PR #1278合并与#1277、branch/worktree终态由PM在[tracking #1253](https://github.com/wcyws/xui/issues/1253)同轮收口；PM README提供PM00后继接线，不宣称全局router/app已装配、Push或apply已完成。无workaround或授权未完成债。本次无新Reference ID；相关Reserve #287未触发，F18是主线必需provider，Zcode none。
