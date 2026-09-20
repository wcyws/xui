# C10-F06 — 同次配置、引用身份与编译产物

PM17；[Function #1327](https://github.com/wcyws/xui/issues/1327)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)；协调 [#1325](https://github.com/wcyws/xui/issues/1325)。[领域入口](../README.md)，[既有预览合同](c10-f06-compile-preview.md)。

后继状态：C01-F23 typed immutable repository 已沿 [#208/#1329](c01-f23-create-revision.md)接续，消费整个FrozenCompilation；旧#209保全后关闭。C10-F08已由 [#1332](c10-f08-create-revision.md)接续生成ID并调用repository；本文F06合同与验收保持。

## 冻结范围

基线 `398d2c753fa4eb53179b84994dcfb0efdffcad2c`；唯一分支 `codex/pm17-c10-f06-frozen-compilation` → main。仅 C10-F06，不新增 Function ID。精确依据为[已采用 Reviewer 结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)。

沿现有 PreviewService 新增 `CompileFrozen(context.Context,string) (FrozenCompilation,error)`，普通领域值含 `Draft Draft`、`Bindings []clients.NodeClientBinding`、`Clients []clients.GlobalClient`、`Compiled compiler.CompiledNode`。保留同一短事务实际读出的源数据；Clients 可按已有 bindings 顺序提供，实际成员/协议投影沿既有代码。不是永久/深度不可变对象，不建立缓存或第二份可编辑身份真相。

`CompilePreview` 委托同一实现只返回 Compiled，保留签名、现有 error op/code/cause 与 HTTP 输出。现有一次 WithTx 内 Draft GetTx→PM04 ListBindingsByNodeTx→各 Client GetTx 不变；事务成功结束后才 buildInput→BuildNodeIR→CompileNode，各一次。所有读取/事务/投影/构建/编译失败均零完整结果并保留原 cause。纯读，不初始化/保存、不生成 revision ID、不推进 applied；不向 HTTP 暴露完整 Client。

源 Document/Core/target/API/raw patch presence/value、Draft.Version、引用身份与最终 JSON/maps来自这一调用。继续保留 VLESS UUID/HY2 Auth、独立 XrayUserStatIdentity、Enabled/InboundIDs 既有语义及真实 Profile provider 缺口；不重新校验、编译或回读拼接。

下游交接：C01-F23已交付固定整体的typed revision持久化，C10-F08已接续生成revision ID/调用repository；后续 Push 应消费此整体及同次 Validation，不把独立 F05/F06 重读拼起来。F23/F08、策略/Bundle/Apply/applied 均未实现于本片。旧 #208/#209 及 stack不是本任务，不接管/关闭/重建；c002锁、六个 refs/pm17-preserve 与 `/tmp/xui-pm17-f21-preservation` 继续保全。

## 路径与职责

Worker 产品允许：`internal/controller/drafts/preview.go`、按需 `frozen_compilation.go`、对应 `preview_test.go` / `frozen_compilation_test.go`。Worker 文档只允许本文件；不得修改 README、tracking、catalog。不得修改 PM04/compiler/store/migration/app/router/HTTP/Bundle/Traffic/Node。业务只提取/委托，不删除已有业务功能/fallback/兼容流程；不可避免的额外路径先报 PM。

PM 验收时维护 README、本 task、旧 preview task的精确后继链接；单次授权 catalog 仅 C10-F06 新入口/输出/只读边界，以及 C10-F08/C01-F23 固定整体输入和仍未实现边界；IDs/points/ownership/调用边不改。跨 ownership 文档交接由 PM 精确记录在 #1325，不擅修全域。

## Reference 与验证

PM 已实际读取 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145–240,275–368`，临时只读副本 `/tmp/pm17-f06-evidence/reference-xray.go`。采用模板/源与身份分离、按实际入站成员投影的结构；不采用多次 DB 读作原子性证明、display email统计身份、流量过滤副作用、ensure/healing 或兼容桥接。Worker也已自己实读适用部分后择优；不新增 Reference ID。XUI 复用已有 TxRunner/readPreviewSnapshot/buildInput，普通实现细节自主择优。

最小验证复用真实 app migration/SQLite/Draft 与 PM04 repositories。读取事务结束后修改源 Draft 与 Client，证明返回 Draft/Bindings/Clients 与 final JSON/maps仍为原读取；缺 Draft或引用Client、真实编译失败均零整体且无写/保留 cause；事务失败只在必要处用委托 wrapper 注入，注明边界。既有 CompilePreview 测试和 HTTP compile 定向回归保持，测试不改 HTTP 路径。建议 `go test ./internal/controller/drafts ./internal/controller/httpapi/drafts -run 'TestCompileFrozen|TestCompilePreview|TestHandleCompileDraft' -count=1 -v`，gofmt/diff-check；PM 在自己 assigned cwd 对固定 head独立执行。不扩全仓/覆盖率。

## PM 独立验收与生命周期

PM `01a0b8a5-29af-7f60-9f3b-8f8dd7a6dca9`，assigned c4ee，实测 Astra/medium/full/never；唯一正式 Worker `01a0b8a7-4eed-7950-a323-12822d12bdc4`，assigned d4bd，实测 Luna/max/full/never。均为自有 capi HOME/CODEX_HOME、gh wcyws。完整启动合同见冻结commit `290cce9f` 与本Function Issue；不恢复旧Role。

[PM验收](https://github.com/wcyws/xui/pull/1328#issuecomment-5740359557) fixed `0a55e8798918fcd681fcc5bf8b89dd1f0f293799`，Worker final `dbe04bd248cdd70ac01d187ca0b306a5bda0f737`；两者产品树均为 `34050542077524ff71963bf38b287af286fe5058`。PM在自身assigned c4ee以Go1.25.0独立运行上节定向命令，17项顶层测试PASS（Frozen 3、Preview 7、HTTP 7）；gofmt/diff-check通过。日志 `/tmp/pm17-f06-evidence/pm-tests.log`。原Preview事务失败验证使用真实读取后注入rollback sentinel，证明原cause/零产物；不声称新Frozen全部错误分支都已独立运行。

Worker已自然 completed/error=null 后归档，无Active Worker。PM负责唯一PR #1328合并、README/tracking/catalog与分支/干净Worker目录回收；final/merge同产品树及实际回收终态见[tracking最终回执](https://github.com/wcyws/xui/issues/1253)。PM任务由Supervisor归档。

本task与旧preview合同仍被下游消费，不迁移历史；README→本task→Issue/PR保持可达。catalog仅三项授权合同，未改ID/points/ownership/调用边。跨ownership的PM07/06/10与future调用说明仍按[#1325 Reviewer精确列表](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)交对应owner在后继同步，不扩大本片修全域。

Zcode: none（本片是Codex必需provider/事务边界不可投；#287新增Reference ID未触发，#288/#289/#292 UI/export Reserve不相关）。旧stack与c002/锁、六preservation refs、证据包未动。

## Worker current evidence（2026-09-19）

- 实现提交：`0a55e8798918fcd681fcc5bf8b89dd1f0f293799`，唯一分支 `codex/pm17-c10-f06-frozen-compilation`；代码/测试/本 task 文档之外无本片修改。
- `internal/controller/drafts/frozen_compilation.go` 新增 `FrozenCompilation` 与 `PreviewService.CompileFrozen`。它复用既有一次 `WithTx` 的 Draft、bindings、完整 GlobalClient 读取，按 binding 顺序返回 source carrier，并在事务成功后沿既有 Enabled/InboundIDs、VLESS/HY2 与独立 XrayUserStatIdentity 投影，恰好一次 `BuildNodeIR` 与 `CompileNode`；任一读取、投影、构建或编译失败返回零整体并保留 cause。
- `CompilePreview` 仅委托 `CompileFrozen` 取 `Compiled`，保留原签名、HTTP consumer、operation/code/cause；不写 Draft/Client，不创建 revision ID，不推进 applied。HTTP/router、PM04/compiler/store/migration 等路径未修改。
- `frozen_compilation_test.go` 使用真实 app migration/SQLite/Draft/Client/Binding repositories：主成功测试证明单次 committed transaction、提交后源 Draft/Client 改变而返回 Draft/Bindings/Clients、HY2 与 final JSON/maps 仍为旧值，且 Config↔JSON 一致；失败测试证明真实 `raw_patch_invalid` 返回零 carrier、Draft 不变、同连接 SQLite `total_changes()` 不变；缺 Draft 证明 `sql.ErrNoRows` cause、零结果和无初始化写入。既有 preview 测试保持通过。
- Worker 定向验证：`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/drafts -count=1`、`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/httpapi/drafts -run 'TestCompilePreview|TestHandleCompileDraft' -count=1 -v` 均通过；`gofmt` 与 `git diff --check` 通过。PM 已在自身 assigned cwd 对同一 head 独立执行 task 建议定向命令，17 个顶层测试通过。Worker另报告额外执行了一次 `go test ./...` 通过，超出本task明确的最小验证范围；PM已纠正、不复跑，也不据此扩大验收声明。未做覆盖率工程。
- Worker 实读并采用 `/tmp/pm17-f06-evidence/reference-xray.go`（3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，对应 `internal/web/service/xray.go:145–240,275–368`）的源配置/实际成员身份投影分离；未引入其流量过滤副作用、display email 身份、ensure/healing、兼容桥接或多次 DB 读取原子性假设。
- 本片无新增跨 ownership 缺口或未完成债；F23/F08已由独立后继交付，Push/Apply仍未接入；本片实现边界不变。PM独立验收与生命周期见上节，最终合并回执由tracking记录。
