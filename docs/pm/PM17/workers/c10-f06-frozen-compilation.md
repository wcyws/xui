# C10-F06 — 同次配置、引用身份与编译产物

PM17；[Function #1327](https://github.com/wcyws/xui/issues/1327)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)；协调 [#1325](https://github.com/wcyws/xui/issues/1325)。[领域入口](../README.md)，[既有预览合同](c10-f06-compile-preview.md)。

## 冻结范围

基线 `398d2c753fa4eb53179b84994dcfb0efdffcad2c`；唯一分支 `codex/pm17-c10-f06-frozen-compilation` → main。仅 C10-F06，不新增 Function ID。精确依据为[已采用 Reviewer 结论](https://github.com/wcyws/xui/issues/1325#issuecomment-5740303066)。

沿现有 PreviewService 新增 `CompileFrozen(context.Context,string) (FrozenCompilation,error)`，普通领域值含 `Draft Draft`、`Bindings []clients.NodeClientBinding`、`Clients []clients.GlobalClient`、`Compiled compiler.CompiledNode`。保留同一短事务实际读出的源数据；Clients 可按已有 bindings 顺序提供，实际成员/协议投影沿既有代码。不是永久/深度不可变对象，不建立缓存或第二份可编辑身份真相。

`CompilePreview` 委托同一实现只返回 Compiled，保留签名、现有 error op/code/cause 与 HTTP 输出。现有一次 WithTx 内 Draft GetTx→PM04 ListBindingsByNodeTx→各 Client GetTx 不变；事务成功结束后才 buildInput→BuildNodeIR→CompileNode，各一次。所有读取/事务/投影/构建/编译失败均零完整结果并保留原 cause。纯读，不初始化/保存、不生成 revision ID、不推进 applied；不向 HTTP 暴露完整 Client。

源 Document/Core/target/API/raw patch presence/value、Draft.Version、引用身份与最终 JSON/maps来自这一调用。继续保留 VLESS UUID/HY2 Auth、独立 XrayUserStatIdentity、Enabled/InboundIDs 既有语义及真实 Profile provider 缺口；不重新校验、编译或回读拼接。

后继仅交接：C01-F23 将落盘已固定整体的 typed revision，再由 C10-F08 生成 revision ID/调用 repository；后续 Push 应消费此整体及同次 Validation，不把独立 F05/F06 重读拼起来。F23/F08、策略/Bundle/Apply/applied 均未实现于本片。旧 #208/#209 及 stack不是本任务，不接管/关闭/重建；c002锁、六个 refs/pm17-preserve 与 `/tmp/xui-pm17-f21-preservation` 继续保全。

## 路径与职责

Worker 产品允许：`internal/controller/drafts/preview.go`、按需 `frozen_compilation.go`、对应 `preview_test.go` / `frozen_compilation_test.go`。Worker 文档只允许本文件；不得修改 README、tracking、catalog。不得修改 PM04/compiler/store/migration/app/router/HTTP/Bundle/Traffic/Node。业务只提取/委托，不删除已有业务功能/fallback/兼容流程；不可避免的额外路径先报 PM。

PM 验收时维护 README、本 task、旧 preview task的精确后继链接；单次授权 catalog 仅 C10-F06 新入口/输出/只读边界，以及 C10-F08/C01-F23 固定整体输入和仍未实现边界；IDs/points/ownership/调用边不改。跨 ownership 文档交接由 PM 精确记录在 #1325，不擅修全域。

## Reference 与验证

PM 已实际读取 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145–240,275–368`，临时只读副本 `/tmp/pm17-f06-evidence/reference-xray.go`。采用模板/源与身份分离、按实际入站成员投影的结构；不采用多次 DB 读作原子性证明、display email统计身份、流量过滤副作用、ensure/healing 或兼容桥接。Worker 必须自己实读适用部分再择优，不只引用旧结论；不新增 Reference ID。XUI 复用已有 TxRunner/readPreviewSnapshot/buildInput，普通实现细节自主择优。

最小验证复用真实 app migration/SQLite/Draft 与 PM04 repositories。读取事务结束后修改源 Draft 与 Client，证明返回 Draft/Bindings/Clients 与 final JSON/maps仍为原读取；缺 Draft或引用Client、真实编译失败均零整体且无写/保留 cause；事务失败只在必要处用委托 wrapper 注入，注明边界。既有 CompilePreview 测试和 HTTP compile 定向回归保持，测试不改 HTTP 路径。建议 `go test ./internal/controller/drafts ./internal/controller/httpapi/drafts -run 'TestCompileFrozen|TestCompilePreview|TestHandleCompileDraft' -count=1 -v`，gofmt/diff-check；PM 在自己 assigned cwd 对固定 head独立执行。不扩全仓/覆盖率。

## Role 启动、文档与交接

唯一启动链：实际 assigned cwd 的 docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE索引 → archive索引 → 本 Worker task，再读 DELIVERY/GITHUB 与相关代码。当前任务从实际分配 cwd工作；核验自己的 Linux用户/HOME/CODEX_HOME、GitHub认证、模型/effort、完全访问/never、HEAD/branch和本Issue/PR。不借用他人HOME、不另建替代worktree。Worker默认Luna/max，不可用由PM在同一任务切Terra/max并记录原因。

Worker阶段性整理本task的current、接口和真实验证证据；不堆旧状态。旧preview task仍被消费，不搬历史；本片无需扩大历史，只展开本task点名的旧preview合同、Reviewer精确结论和F21保全节（必要时）。新发现过时或跨ownership文档，列精确位置/原因/影响报PM，由PM整理索引或交owner；冲突链 Worker→PM→Supervisor，普通技术先Reference后择优，不自行决定业务。Worker不读/管/等Zcode，不专门找活。无 workaround 或允许未完成债。

PM `01a0b8a5-29af-7f60-9f3b-8f8dd7a6dca9`（host `remote-ssh-codex-managed:capi`），自有capi环境、Astra/medium/full/never，assigned c4ee。Worker完成后提交/推送本唯一分支，返回 exact head/产品路径/命令/结果/cause与只读证据，自然结束等待PM管理归档；不自行合并或接下一Function。

## Worker current evidence（2026-09-19）

- 实现提交：`0a55e8798918fcd681fcc5bf8b89dd1f0f293799`，唯一分支 `codex/pm17-c10-f06-frozen-compilation`；代码/测试/本 task 文档之外无本片修改。
- `internal/controller/drafts/frozen_compilation.go` 新增 `FrozenCompilation` 与 `PreviewService.CompileFrozen`。它复用既有一次 `WithTx` 的 Draft、bindings、完整 GlobalClient 读取，按 binding 顺序返回 source carrier，并在事务成功后沿既有 Enabled/InboundIDs、VLESS/HY2 与独立 XrayUserStatIdentity 投影，恰好一次 `BuildNodeIR` 与 `CompileNode`；任一读取、投影、构建或编译失败返回零整体并保留 cause。
- `CompilePreview` 仅委托 `CompileFrozen` 取 `Compiled`，保留原签名、HTTP consumer、operation/code/cause；不写 Draft/Client，不创建 revision ID，不推进 applied。HTTP/router、PM04/compiler/store/migration 等路径未修改。
- `frozen_compilation_test.go` 使用真实 app migration/SQLite/Draft/Client/Binding repositories：主成功测试证明单次 committed transaction、提交后源 Draft/Client 改变而返回 Draft/Bindings/Clients、HY2 与 final JSON/maps 仍为旧值，且 Config↔JSON 一致；失败测试证明真实 `raw_patch_invalid` 返回零 carrier、Draft 不变、同连接 SQLite `total_changes()` 不变；缺 Draft 证明 `sql.ErrNoRows` cause、零结果和无初始化写入。既有 preview 测试保持通过。
- Worker 定向验证：`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/drafts -count=1`、`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/httpapi/drafts -run 'TestCompilePreview|TestHandleCompileDraft' -count=1 -v` 均通过；`gofmt` 与 `git diff --check` 通过。PM 已在自身 assigned cwd 对同一 head 独立执行 task 建议定向命令，17 个顶层测试通过；未做全仓/覆盖率工程。
- Worker 实读并采用 `/tmp/pm17-f06-evidence/reference-xray.go`（3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，对应 `internal/web/service/xray.go:145–240,275–368`）的源配置/实际成员身份投影分离；未引入其流量过滤副作用、display email 身份、ensure/healing、兼容桥接或多次 DB 读取原子性假设。
- 本片无新增跨 ownership 缺口或未完成债；F23→F08、revision/Push/Apply 仍为后继，不在本片实现。待 PM 继续完成唯一 PR #1328 的验收、合并与生命周期收口。
