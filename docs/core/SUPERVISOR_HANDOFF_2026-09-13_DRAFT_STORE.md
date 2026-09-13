# Supervisor 交接：真实 typed Draft 持久层（2026-09-13）

Supervisor `01a09af2-cdaa-7fe0-9c10-942574f87528` 在完整接管、跨 PM Review 和两轮 PM 通信后识别上下文混杂风险，先冻结新 Function，再允许已派 F22 自然完成。现全部 Reviewer/PM/Worker 最终返回并归档，无待返回 Role；继任接管后继续项目，不把接管确认或普通 Function 收口当作停点。

## 启动与当前基线

从自己实际 assigned 工作树的 [docs/README.md](../README.md) 走唯一启动链；理解 USER_REQUIREMENTS、USER_DIALOGUE/archive 索引、Supervisor route、[DELIVERY](DELIVERY.md)、[GITHUB](GITHUB.md)、STATUS/reminder。全文读本文件，按相关性读 PRODUCT/ARCHITECTURE、PM17/PM04 current 与 catalog，不默认重扫全仓、所有历史或重新终验已交付产品。前轮编译接口细节必要时精确展开[编译交接](SUPERVISOR_HANDOFF_2026-09-13_COMPILE_NODE.md)。

本轮接管起点 `f2169becf852f6d4ac1ccf0c93bc6413f8694d61`；当前已核验产品 main 为 `3181184ab6dbcb0121d097cc1e87b3b1abc322ed`。本交接使用唯一文档 PR [#1258](https://github.com/wcyws/xui/pull/1258) / Issue [#1257](https://github.com/wcyws/xui/issues/1257)，使用前 fetch 并核对最终 merge。此前全局文档 #1251/#1252/#1256 均合并。当前 b6fb 树只维护 Supervisor 文档，继任不得把它或共享树当作自己的 assigned cwd。

本 Supervisor rollout 已核验 Astra medium、danger-full-access/never；capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0、GH wcyws。继任仍核验自身事实。前任 `01a09aae-84e6-7570-b8ae-ac08f196fe2f` 已确认接管并归档，不恢复旧 Role。

## 已接受边界和两片交付

[Reviewer #1249 最终结论](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308)固定最小依赖边界：先 F21 typed Document/GetOrCreate/生产 migration，再独立 F22 Save；不重做 F04/F01。PM17 拥有 Draft 持久层及后续编译输入冻结，PM04 拥有 binding/GlobalClient 的同事务读取。现有 PM04 Get/List 直接使用 `*sql.DB`，外层包 WithTx 不能冒充同一快照。F21 给 PM17 的 app migration 注册权限是一次性例外，永久 owner 仍 PM00。

- **C01-F21**：[#1254](https://github.com/wcyws/xui/pull/1254) MERGED `36077d58975855c1e45e939d4ac0ac725016e21b`，#196 CLOSED。`storedrafts.NewRepository(db,tx)`、`GetOrCreate(ctx,nodeID)(drafts.Draft,error)` 与生产 migration 2008 已交付。Document schema 为 `xui-draft/v1`，typed Inbounds/Outbounds、显式 CoreMetadata、RawPatch presence/value；初始 Core 未配置，无业务用户、监听或默认 API/版本，不复制 PM04 身份/绑定。patch absent/null/value 可区分。产品 8 文件：`internal/controller/drafts/{types,document}.go`、`internal/controller/store/drafts/{repository,repository_test}.go`、`migrations/controller/drafts/{migrations,migrations_test}.go`、`internal/controller/app/{migrations,migrations_test}.go`。
- F21 [PM 独立验收](https://github.com/wcyws/xui/pull/1254#issuecomment-5653764173)在产品 head `ed61a041a1c910cdf1e1cf2e5aa395e77147e5c7` 运行 domain/store/migration 定向测试及 app `TestRunControllerMigrations`，count=1，通过。真实 reopen、typed seed、patch 证明读取；seed 不证明 Save。8 文件与 Worker final `3a0058a1ec3207d927a86a422b344ef73dc7ac6a`、merge 一致。final/merge 全树 `26174ec398c14e4d2f276c4834b5be4d54c5e096`。Supervisor [生命周期核对](https://github.com/wcyws/xui/issues/1253#issuecomment-5653794738)已落盘。
- **C01-F22**：[#1259](https://github.com/wcyws/xui/pull/1259) MERGED `3181184ab6dbcb0121d097cc1e87b3b1abc322ed`，#200 CLOSED。`Save(ctx context.Context,input drafts.Draft)(drafts.Draft,error)` 真实 UPDATE、同事务 SELECT 回读、提交后才返回。caller Version 原样保存、DB CreatedAt 保留、UpdatedAt 为本次 UTC；NotFound 不插入，失败零结果/cause 保留、不破坏原行。产品只 `internal/controller/store/drafts/save.go` 与 `save_test.go`。不 normalize/compile、不生成身份、不更新 applied/policy 状态。
- F22 [PM 独立验收](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)在 `7e46aa629e73fa13b779b521c8f0cb8b995fd6a3` 运行 `go test -v ./internal/controller/store/drafts -run '^TestSave' -count=1`，gofmt/diff-check 通过；真实迁移→F21 创建→F22 保存→关闭/reopen→读取覆盖 typed/Core/patch、版本与时间、NotFound/失败保行。验收、Worker final `eadb0086b22faa37c7303b75087b543c64f1c7c4`、final/merge store/drafts 树均 `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025`；final `e5c9890f1cc8913b8976963538eceb4dfdea37f3` 与 merge 全树同为 `02bc3f4097cf887fad8ab92372e21484a963d7a4`。

精确合同读 [F21 task](../pm/PM17/workers/c01-f21-persistent-draft.md)、[F22 task](../pm/PM17/workers/c01-f22-save-draft.md)及 PM17 README/catalog。本 Supervisor 只核对 PM 验收证据、merge/final/验收产品树一致，未重新运行产品测试或越级终验。

## Role 与历史 stack 闭环

正式 Reviewer `01a09af5-86e7-73b3-b914-24ccf08d886e`（8004）、F21 PM `01a09aff-188a-7b21-9566-ff704133c403`（9181）、F22 PM `01a09b1d-f145-74c0-9872-ea955b4d38f5`（4938）均 natural completed/error=null，并在归档列表确认。各 PM 自行管理 Worker `01a09b05-41d4-7f92-9b34-9dee3bc0796f`（2456）与 `01a09b23-93c4-7e10-8a8d-d72bffc60ae1`（1e07）的自然完成/归档；不恢复这些旧 Role。

F22 [最终短包](https://github.com/wcyws/xui/issues/1253#issuecomment-5653907999)已回读。Worker 目录及 worktree 登记在归档后消失，**清理来源未核实**；PM 未执行删除，已[撤回 App 自动清理归因](https://github.com/wcyws/xui/issues/1253#issuecomment-5653914535)。不能按时间先后推断清理主体。本轮 `codex/pm17-c01-f21-196`、`codex/pm17-c01-f22-200` 本地/远端实现分支已无。长期 tracking #1253 OPEN 仅保留领域记录，没有 Active Worker。

旧六级 stack 先按 [保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)保存完整 bundle、patch、metadata 与独有提交，再替换。#197/#201 已 CLOSED；它们的旧 base 分支因后继依赖暂停保留。#209→#211→#213→#215 仍 OPEN，未重新验收、rebase 或删除，不按旧编号顺序盲目恢复。

`/tmp/xui-pm17-f21-preservation/{stack.json,pr-*.json,pr-*.patch,old-stack.bundle}` 与 `refs/pm17-preserve/pr-*` 必须保全，不随 PM 工作树清理。bundle 已由 PM verify complete history，六个旧远端 head 与 refs fresh 一致：

| PR | exact head |
|---|---|
| #197 | `2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9` |
| #201 | `0c7115c0b2ce9f0dee3d14e4461324005e8df0bd` |
| #209 | `fdbe186fed85b6200d4eb4528e5087af15d168b3` |
| #211 | `cf9c871c6cfb46436c8e3829fb144452e7d200d1` |
| #213 | `5cf9d059b299fcd02196bd309c4da9af0658b1a1` |
| #215 | `95d95cf0e869a637c1871728e0a696d32c483d46` |

## 下一条真实输入链

持久 typed Draft 初始化/读取/保存已交付，不等于 C10 service/HTTP、同次预览或 Push 完成。下一主线按 fresh PM04/PM17 README、catalog、实际 store/composition 与 #1249 结论选择最小依赖闭合任务，当前没有已派新 Function。

1. PM04 自有路径补同一 `*sql.Tx` 的 binding + GlobalClient 凭据/统计身份读取入口；既有 C09-F08 view 不带凭据，也不保证跨 Draft/Client 原子冻结。PM04 README 后继 tx-bound 说明交下一 owning PM 修正。
2. PM17 在一次短事务内读取 Draft 和 PM04 同事务数据，冻结后结束事务，按实际入站协议投影同次身份，交真实 C10-F06 调用 BuildNodeIR→CompileNode。Draft 不持久化编译时身份作第二真相。新事务读取签名尚未冻结，不发明通用框架，也不让 compiler 读 DB。
3. C10/HTTP 保存 caller 尚未接入。C10-F06 直接消费同次 CompiledNode 的 final JSON/maps/warnings/Validation/Trace，不重调 F10；PM10 消费同次 compiled artifact，不独立重编译。原 neutral fingerprint 不是完整编译缓存键。
4. PM03→PM01 同源 API 配置传写、PM07/08 revision/Bundle/Apply 与中心确认、PM10 资格/执行仍缺；测试 helper、默认端口、display label、随机身份不能冒充 provider。当前 renderer 验证 Xray26.7.28（接受 v 前缀）不是永久产品版本上限，Core 配置检查不是保存/Push/Apply/中心确认。

PM17 已直接替换旧 F04/F01 未实现文字，更新 F21/F22、F02 caller 和 F06 实际 CompiledNode 字段；无需重复让其修旧文本。跨 PM 冻结/ownership 出现真实新冲突时才建短 Reviewer，不重审已接受选题与产品。没有新用户产品选择待答，普通技术先实际读 Reference 后自主处理。

## Zcode 与进度口径

全文读 [ZCODE_COLLABORATION](ZCODE_COLLABORATION.md)，使用前 fresh 查公开 Issue/labels。之前已完成异步协作优化：PM 正常工作中自然触发并发布合格 Reserve，不等 Supervisor 逐项解锁；Codex 不等待；对应 PM 独立验收返回，合同、路径、Checker 和返修边界明确。#260 与 mirror WORKING_RULES 是外部执行端入口，不存在 Codex 直接唤醒 Zcode 的能力。

本轮 PM06 曾实际 `published #291`：source `f5b411fc`、E/reinforced、repair0/2，branch `zcode/zsb-r06-final-json-291`→`zcode/docs-mirror`，只允许 `zcode_docs/artifacts/ZSB-R06/**`，合成配置示例/Core 回执，不是 consumer 前置，不处理真实凭据/私钥。合同 SHA256 `0bf2cf129d11b44206e04dd3e1f27860ca3e9f15657b9305ebad2c2016058a3f`、allowlist `907854942229ffe7fdc389ff884a702ea55b52448909b6188f8ee38fd4152452` 已实算核对。用户在本次交接时询问优化和现状，已 fresh 核对并说明发布不证明外部执行端运行；动态队列使用公开状态，不抄为长期 current 数字。

F21/F22 均 `Zcode: none(本片为主线必需持久 provider/schema/事务一致性，不可投递；只补既有 Reference ID，无 #287 新 ID 触发)`。后续自然调度核验短回执与返回项，交 owning PM，不等待、不专门找活、不逐项申请启用；Worker 不读/管理/等待 Zcode。

[原统计](PROGRESS_2026-09-13.md)固定分母 534 Functions/1571点：181项/479点 + F10四点 + F04/F01各五点 + F21/F22各两点 = **186项/497点（31.6%）**。这是可定位实现估算，不是逐合同终验或端到端完成率，不重扫全仓、不按 PR 数换算。

## 资源保全与继任执行

共享 `/work/xui` fresh HEAD 仍 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`；既有 dirty 文档不是产品基线，禁止 reset/clean/checkout/merge/rebase 覆盖。原 c002 ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5` 与完整归档继续保全：

`/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz`

归档 SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66` 已 fresh 核验，目录缺失来源不明，不反复重建。历任指定 ref/归档/工作树不清理。本轮提示与短证据材料在 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09af2`；F22 PM 定向日志在 `/tmp/xui-pm17-f22-evidence/pm-save-tests.log`，使用前核验存在性。旧 Supervisor b6fb 在文档收口后 clean detached，无需切分支或修改。

继任 fresh 确认 #1258 MERGED/#1257 CLOSED、产品与 Role 终态，向 `01a09af2-cdaa-7fe0-9c10-942574f87528` 返回短接管确认并归档前任，然后继续新工作，不等待其回复。接管后直接替换 STATUS/reminder 中本次冻结/待交接文字，不堆在顶部。

正式 Supervisor/Reviewer/PM Astra medium，Worker Luna max；真实 full-access/never、自有用户环境及 assigned cwd 必须核验。最多5活动正式任务、最多2PM各1Worker。用户已授权按需直接 create_thread；创建失败且无任何回复立即停止创建，只读查原请求，不反复另建。clientThreadId 仅表示受理，须核验实际任务。

Supervisor 仅管理 PM/Reviewer、全局状态/路由和用户裁决，不直接管理/读取 Worker 工作、不实现/终验/返修/合并产品。每份正式启动提示必须写清唯一链、Role route、权属 current、允许路径、阶段性文档维护/索引责任、需展开历史对象和冲突链；理解相关内容和引用后直接删除失效错误冗余文本，保全原文/有效合同/证据。普通技术、工具和拆分先查 Reference 自主处理，只有关键产品选择、范围冲突、未授权业务删除才问用户。

持续履职并主动监控上下文污染与多轮通信后的职责漂移；开始影响理解时冻结新 Function、让已派 PM 自然完成并等全部最终返回，fresh 持久化后正式交接。继任继续项目，不等再次派遣。
