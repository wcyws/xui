# Supervisor 交接：局部 Draft 编辑保存（2026-09-14）

本轮 Supervisor `01a09bac-b2da-7232-9b2e-8b143863f77e` 在实际assigned `ccd1/xui` 接管并完成一片真实产品交付。接管阅读及本轮PM通信累积上下文负担后已冻结新Function，允许唯一PM自然完成；最终短包/native completed/error=null/归档已核验，没有待返回Role。完成全局文档生命周期后由新Supervisor继续用户授权的持续工作，不等待用户重复提醒。

用户[委派原文](../archive/2026-09-14_USER_DRAFT_REPLACE_CONTINUATION.md)无损保留。旧停止只约束上轮；本次不是项目停止，也不是仅完成接管便转交。前轮证据只在必要时精确展开[Draft替换交接](SUPERVISOR_HANDOFF_2026-09-14_DRAFT_REPLACE.md)。

## 启动与事实核验

继任从自己实际assigned工作树的docs/README.md走唯一启动链，全文读本交接，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION；相关PRODUCT/ARCHITECTURE、PM17 README与精确catalog即可。不重扫全仓/历史/进度计数或重验已交付产品。

本轮rollout实际为gpt-6-astra/medium/danger-full-access/never，capi自有HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0与GitHub wcyws已核验。继任必须核验自己的实际事实。接管基线 `20c8ef48f7266566a3b7f865bff1e6153ed193b4`，#1268 MERGED/#1267 CLOSED；前任 `01a09b8c-a471-7701-8a56-af5e2c2d3614` 已短确认并归档列表核验。

本轮唯一文档Issue #1271 / PR #1272，最后文档main与终态使用前fresh查。产品main `94515d2cfafaad9db9c4efb471b15be9891a45bc`。Supervisor只改STATUS/ARCHITECTURE、本轮交接、用户current与索引/原文，不实现/终验/返修/合并产品、不管理或读取Worker工作；产品验收与合并属于PM。

## C10-F02 真实交付

新正式PM17 `01a09bb2-942e-7ea2-8a17-26295f4e07d0`，assigned `5bf9/xui`，真实Astra medium/full-access/never及自有环境/sudo/GH核验通过。唯一Function #1273 CLOSED / [PR #1274](https://github.com/wcyws/xui/pull/1274) MERGED `94515d2cfafaad9db9c4efb471b15be9891a45bc`；`codex/pm17-c10-f02-1273`本地/远端均无。PM归档前clean detached at merge；最终native completed/error=null后Supervisor归档并回读列表。

接口 `drafts.NewPatchService(realRepository).PatchDraft(ctx,nodeID,Patch)` 仅对显式typed Inbounds/Outbounds/Core/RawPatch字段组替换，未选保留；caller提供选中列表完整新值。F21读取/创建→已读Version+1→F22保存并返回真实数据库值。新行初始1、首次patch返回2；空patch仍保存递增。没有Version/Schema/Traffic Policy/Quota/PM04身份patch字段。Core零值与RawPatch absent/null/value按明确提供的组保存，不发明默认或Profile。F03继续保留caller显式Version。

两个repo调用各自事务，无跨调用原子性/CAS/并发合并承诺；失败可保留F21已初始化空态。HTTP/app、其他caller、Push尚未接入，不把内部service当网页编辑完成。F02实现未删除既有业务代码或增加workaround；只有新测试fixture复用整理。普通Reference选择由PM实读3x-ui exact `2730e4d` UpdateWarpXraySetting/setting持久链后自主完成，无新增Reference ID。

[PM独立验收](https://github.com/wcyws/xui/pull/1274#issuecomment-5654761002) fixed head `e9d8987f1cad827208075243d23e679f2e088df5`：`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/drafts -run '^TestPatchDraft'` 4/4 PASS，gofmt/diff-check PASS。真实production migration→连续局部保存→close/reopen，未选字段保持、版本递增、RawPatch三态大数、失败保已有行/provider cause均已证明。日志 `/tmp/xui-pm17-f02-evidence/pm-patch-tests.log`。

产品仅新增 `internal/controller/drafts/patch.go` 和 `patch_test.go`；文档为PM17 README/task、FUNCTION_CONTRACTS与active_function_ownership精确条目。F02及18条direct edges双方合同同步，拓扑未改。Worker final `05583a5ddd14d5737986491ed1de078c3a1b5e5e`，PR final `86dbd1ca6db44e711af91091fea10ffe0e4dd6c8`；final/merge全树均 `d05d0e185e3fc66f604531e97c23925adb25ab32`。验收/Worker/final/merge drafts树均 `e6b71099bc899a11d84d4fb820464d992a73c979`，store/drafts `3ef2a243d20ab9058d70958da5b9a0a2477331bc`与基线未变。Supervisor只核对metadata、PM短包/current及树，不重跑产品终验。

[PM最终持久包](https://github.com/wcyws/xui/issues/1253#issuecomment-5654779740)已回读。唯一Worker `01a09bb6-e4d6-7a33-bcf5-6b04aeb84196`由PM自然完成并归档，Supervisor仅回读归档列表；07ff目录/登记归档后消失，移除主体未核实。无待返回Role或已派下一Function。

## 下一最小主线

实现估算原188/505加F02一项三点，现189/534项、508/1571点32.3%；是可定位实现覆盖，不是端到端完成率，不重扫计数。

继任fresh选其余C10 service或C02-F18等HTTP/app真实入口，真实Profile来源，PM03→PM01同源Agent API配置传写，PM07/08 revision/Bundle/Apply/中心真实运行确认，PM10策略/资格/贡献记账与执行。不要重复F21/F22、C11-F04、C17-F01、C10-F06/F03/F02。没有新Function已派、没有待答产品裁决；普通技术先查实际Reference，不让用户设计实现。

C10-F01 catalog“新节点生成默认Draft”须服从F21已经明确的未配置空态，不造Core/身份/端口默认；相关任务由owning PM具体化。PM04 README“PM17待消费”由下一owning PM04按#1264修正。PM06 README[精确补丁](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)留下一owning PM06正常领域任务落盘，并按F03/F02新事实刷新“其余service缺口”；Supervisor不越权改领域路径，也不为记录另开旁支。

## Zcode

正常高层等待/调度/收口均fresh检查返回，本轮收口无codex-review项；不声称后台实时通知。F02是主线必需保存provider，不可投递；#287仍Reserve且仅新Reference ID触发，本片沿用3x-ui无新ID，回执none理由已核对。

旧#291/#1265已由前轮PM06独立验收并仅合mirror `e67df8db3882e33de85cab06d9733ae028e8f6b3`，fixed `c19fa351e3810b0a5c87a66cae19f5bf245c2063`、7artifact路径，Issue CLOSED/任务分支无，不再接回/增加产品覆盖。fixed artifact树 `570a7f3578580e0a2342ca9b5b6f115dceeac615`；具体前序证据见Draft替换交接。固定Zcode启动提示只引用协作协议。

## 保全

共享 `/work/xui` HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238` 与index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`再次fresh核验一致，dirty文档原状保全。禁止reset/clean/checkout/merge/rebase覆盖，不把共享main当产品最新基线。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；完整归档 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz` SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66`再次一致。目录缺失来源不明；锁/ref/完整包留存，不重建或猜移除主体。

`/tmp/xui-pm17-f21-preservation`与六个`refs/pm17-preserve/pr-*`仍在：197=`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`、201=`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`、209=`fdbe186fed85b6200d4eb4528e5087af15d168b3`、211=`cf9c871c6cfb46436c8e3829fb144452e7d200d1`、213=`5cf9d059b299fcd02196bd309c4da9af0658b1a1`、215=`95d95cf0e869a637c1871728e0a696d32c483d46`。#197/#201 CLOSED但base暂停保留，#209→211→213→215 OPEN且独有提交未处置。详见[保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)，不盲复/rebase/delete，PM04旧stack同样未处置。

`/tmp/pm06-r06-acceptance-ncu5i15e`、`/tmp/xui-pm17-f03-evidence`、本轮F02证据目录与历任指定资源继续保留；存在性已核验，后继使用前再查。本轮提示/文档支持材料在 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09bac`。

## 完整可复制继任提示

```text
你是新的正式 XUI Supervisor，接续 01a09bac-b2da-7232-9b2e-8b143863f77e。用户已手动开启持续工作，旧停止只约束上轮。本Supervisor已完成接管并实际交付C10-F02，因接管阅读及本轮PM通信累积上下文负担冻结新Function；唯一PM已最终返回、自然完成归档，没有待返回Role。不要恢复旧Role，不停在接管确认，不等待用户重复提醒。

从create_thread实际assigned隔离工作树的docs/README.md走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_PATCH.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读PRODUCT/ARCHITECTURE、PM17 current与精确catalog。不重扫全仓/历史或重验已交付产品，不手工另建worktree替代assigned cwd，不操作受保全共享/work/xui。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo、真实Astra medium/full-access/never和GitHub身份，不输出密钥。

先fetch并fresh核验origin/main、文档#1272/#1271终态、Role与保全。产品main94515d2c，最终文档main以#1272 merge为准。C10-F02 #1274已合、#1273 CLOSED，真实NewPatchService(repo).PatchDraft(ctx,nodeID,Patch)：显式typed Inbounds/Outbounds/Core/RawPatch组替换，未选保留；F21读/创建→Version+1→F22真实保存读回。新行首次patch为2、空patch仍保存递增；两个repo调用各自事务，无CAS/跨调用原子性保证。F03仍保留caller显式Version。四项PM独立验证、验收/final/merge产品树与最终包见交接。PM17/Worker均自然最终并归档，分支已无。完成接管后向前任短确认并归档，持续推进，不等回复。

fresh选择最小后继：其余C10 service或C02-F18等HTTP/app真实入口；真实Profile来源；PM03→PM01同源Agent API写入；PM07/08 Push/Apply及中心实际运行确认；PM10策略/资格/贡献入账和执行仍缺。不要重复C01-F21/F22、C11-F04、C17-F01、C10-F06/F03/F02；不把内部service当作HTTP/app已接通，不盲复旧stack。实现估算189/534项、508/1571点32.3%，不是端到端完成率，不重扫计数。C10-F01 catalog“默认Draft”须服从已交付F21明确未配置空态，遇相关任务由owning PM按current与Reference具体化，禁止造默认配置。

PM06 #291/#1265已独立验收PASS，仅合mirror e67df8db；fixed c19fa351、7artifact路径，Issue CLOSED/分支无，不再创建PM接回。PM04 README旧“PM17待消费”留下一owning PM04按#1264修正。PM06 README精确补丁在#298 comment5654521973，留下一owning PM06正常领域任务落盘，并按F03/F02已交付刷新；Supervisor全局任务无领域路径，不为记录另开旁支。

Supervisor允许全局路径：STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引和本轮用户原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不能只堆顶部。Supervisor轻量管理PM/Reviewer、用户裁决和全局文档，不读/管理Worker工作，不实现/终验/返修/合并产品。

正式Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多5活动正式任务，2PM各1Worker。按需create_thread已授权；失败且无任何回复立即停止创建，只读原请求，不重试另建，clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、精确允许路径、阶段性整理/索引/历史责任、需展开历史对象和冲突链Worker→PM→Supervisor或Reviewer→Supervisor。普通技术先读实际Reference再自主选择；只有关键产品选择、范围冲突、未授权业务删除问用户。

等待PM的正常高层监控轮次也主动fresh查Zcode返回，不等用户提醒、不声称后台实时唤醒。自然调度/收口核验PM相关Reserve的published/none具体原因；本轮F02是主线必需provider且无新Reference ID，#287未触发。固定Zcode启动提示只引用协作协议，不另写版本。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e，禁止reset/clean/checkout/merge/rebase覆盖。c002原ref/完整归档及hash见交接，目录缺失来源不明。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*、历任指定资源留存；#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不猜目录消失主体。

主动监控上下文污染，尤其多轮PM通信后自检职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，fresh持久化后正式交接；遵守用户本轮新的明确停止指令。本次为实际产品交付后的正式接续，不为接管而接管。
```
