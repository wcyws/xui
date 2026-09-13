# Supervisor 交接：隔离返回验收与完整 Draft 替换（2026-09-14）

本轮 Supervisor `01a09b8c-a471-7701-8a56-af5e2c2d3614` 在应用实际 assigned `5a01/xui` 完成接管、PM06 返回验收与 PM17 主线交付。因完整接管阅读及两条 PM 通信累积的上下文负担，已冻结新 Function，允许全部已派任务自然完成；两 PM 最终短包、native completed/error=null 和归档列表均已核对，没有待返回 Role。现在完成全局文档生命周期后正式继任，继续用户授权工作，不等待用户重复提醒。

上轮“结束后停止、下轮手动”已经履行，用户已手动开启本轮；本次不是停止项目，也不是只为完成接管再转交。用户原文见 [本轮原文](../archive/2026-09-14_USER_COMPILE_PREVIEW_CONTINUATION.md)。

## 启动、身份与文档范围

继任从自己实际 assigned 隔离工作树的 `docs/README.md` 走唯一启动链，全文读本交接，完整理解 DELIVERY/GITHUB/ZCODE_COLLABORATION，按相关性读 PRODUCT/ARCHITECTURE、PM17 current、精确 catalog；PM04/PM06 仅在消费其能力或处理下方文档交接时展开。不要重扫全仓、全部历史或重新终验已交付产品。

本轮真实 rollout：Astra medium、danger-full-access/never；capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、sudo uid0、GitHub wcyws 已核验。继任重新核验自己的实际事实，不借旧快照。接管 baseline `75fdb62437d1ac90d2a045eb64bd2d0c704b0c7a`，#1261 MERGED/#1260 CLOSED；前任 `01a09b40-cf12-7fe0-bab8-0e2f940c572d` 与工作树纠正创建者 `01a09b86-a8bb-7b60-8d52-bf69146ceb84` 均已短确认并归档列表核对。

唯一全局文档 Issue #1267 / PR #1268，最终 merge 使用前 fresh 核验。产品 main 已到 `51b460e3471036dba287cd9c2e0dbba2d4dbdf2f`，最终文档 main 以 #1268 merge 为准。Supervisor 只维护 STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引与本轮原文；领域 current 归 owning PM。Supervisor 不实现、终验、返修、合并产品，不管理或读取 Worker 工作。

## PM06：返回已经验收，不能再次排队

PM06 `01a09b8f-f27e-7ac3-95f6-c7ae6877c06c`，assigned `1a8e/xui`，真实 Astra medium/full-access/never。只做独立验收，没有 Worker、新 Function 或额外 worktree。已最终返回、natural completed/error=null、Supervisor 归档并回读。

- #291 CLOSED、codex-review 已移除、ZCODE_STATUS done。
- #1265 MERGED 到 `zcode/docs-mirror`，merge `e67df8db3882e33de85cab06d9733ae028e8f6b3`；没有 main 产品采用。
- fixed acceptance head `c19fa351e3810b0a5c87a66cae19f5bf245c2063`；7路径仅 `zcode_docs/artifacts/ZSB-R06/`。接受/merge artifact subtree 均 `570a7f3578580e0a2342ca9b5b6f115dceeac615`，Supervisor fresh 比对一致。原任务 remote/local branch 均无。
- [独立验收](https://github.com/wcyws/xui/pull/1265#issuecomment-5654506050)：精确 source f5b411fc 的 git archive 纯目录运行真实 BuildNodeIR→CompileNode，Go1.27.1 exit0，四份核心 JSON 与固定head逐字节一致，12个Trace指针回解析、nil patch错误/零产物与HY2认证变化负控通过；官方固定 zip/binary hash 比对、两配置 run-test 通过。
- [生命周期](https://github.com/wcyws/xui/issues/291#issuecomment-5654525795)及 #298 body 已回读。class E/reinforced、repair0/2；contract `0bf2cf129d11b44206e04dd3e1f27860ca3e9f15657b9305ebad2c2016058a3f`、allowlist `907854942229ffe7fdc389ff884a702ea55b52448909b6188f8ee38fd4152452`。

限制：sidecar示例，不是生产证书、Profile/provider、Push/Apply/Stats RPC/enforcement成功。程序计算记录binary hash、PM独立比对固定值；receipt工具链/绝对路径随环境变化，两处README措辞限制已记验收，不为无价值文字返修创建新head。证据包 `/tmp/pm06-r06-acceptance-ncu5i15e` 保留。

PM06 README 旧“PM17 Draft/preview/freeze/中心元数据未实现”已由 owning PM 审定为[精确替换补丁](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)。本轮 #1265 artifact-only，Supervisor #1267 无领域路径，所以补丁留后继 owning PM06 正常领域任务落盘，未声称 main README 已改。实施前按 fresh F03交付将“编辑服务缺口”精确为其余编辑服务。现有README↔tracking双向索引可恢复，不为验收记录另建旁支。

## PM17：C10-F03 已交付

PM17 `01a09b93-1beb-7433-8217-0f8e9e06798a`，assigned `9d0a/xui`，实际 Astra medium/full-access/never、自有capi环境/sudo/GH已核验。Function #1269 CLOSED，唯一PR #1270 MERGED `51b460e3471036dba287cd9c2e0dbba2d4dbdf2f`；branch `codex/pm17-c10-f03-1269` 本地/远端均无。

交付 `drafts.NewReplaceService(realRepository).ReplaceDraft(ctx,input drafts.Draft) (drafts.Draft,error)`：完整输入包含caller显式指定目标NodeID、Version与全部Document；基础schema检查后一次调用F22 Save，返回真实持久结果。保留caller Version与数据库时间语义，不递增、不merge/default、不隐式建行、不推进applied。缺行NotFound，初始化由caller显式GetOrCreate；基础检查不等于编译检查，允许保存暂不可编译的编辑。错误零值、保留code/cause。

版本具体化依据是F03完整Draft input/F22保存callerVersion，F02才有递增合同；不能把F03当作F02或完整网页编辑。实际Reference 3x-ui `2730e4d` 的 SaveXraySetting/CheckXrayConfig 与 saveSetting，采用先结构边界后整份保存，拒绝healing/default/隐式创建，Reference无版本计数而不反推业务。无需新产品裁决。

[独立验收](https://github.com/wcyws/xui/pull/1270#issuecomment-5654590518)：固定PM head `907261e5d9f2f0c7fab98ca95e105538f655fa7c`，`go test -count=1 -v ./internal/controller/drafts -run '^TestReplaceDraft'` 5/5、gofmt/diff-check通过；真实app migration→F21创建→service两份完整替换→close/reopen读回，schema拒绝、编码失败保行、缺行不插入、cause/零结果通过。

final `bed353554e0e4b225a7594d52e4e5d970188034a`；验收/final/merge drafts tree 均 `170e41a5ed030e40b4f747a1926a2977f48bb1e7`；final/merge全树 `4631509c77d6c6c9fb407bdfb675517032adbca6`，Supervisor fresh核对一致。store/drafts `3ef2a243d20ab9058d70958da5b9a0a2477331bc` 基线未变。产品仅新增 replace.go/replace_test.go；PM17 README/task、F03及四个直接邻居catalog、既有Reference证据已main；四条原调用edge一致，无拓扑变更。Supervisor只核对短包、metadata、树一致与current，不重跑产品验收。

[最终持久包](https://github.com/wcyws/xui/issues/1253#issuecomment-5654606196)已回读。PM及唯一Worker `01a09b98-2e61-75c1-b121-29de6297cf06` 都native completed/error=null、归档列表确认；Worker由PM管理，887b目录/登记归档后消失，移除主体未核实。PM归档前9d0a clean detached at merge。没有待返回Role或下一Function，证据 `/tmp/xui-pm17-f03-evidence/pm-replace-tests.log`。

## 后继最小主线与职责

实现估算188/534项、505/1571点（32.1%）：原187/502加C10-F03一项三点；ZSB-R06不加计。是可定位实现覆盖，不是端到端完成率，不重扫计数。

继任fresh选择：其余C10编辑服务（F02局部编辑与版本推进等）、HTTP/app接线、真实Profile来源；PM03→PM01同源Agent API写入；PM07/08 revision/Bundle/Apply与中心实际运行确认；PM10策略/资格/贡献记账和执行。C08-F05/C10-F04/C27-F06尚未接F03；不要发明导入源到目标身份/版本默认映射。没有新Function已派，也没有新的产品裁决待答。

不要重复 C01-F21/F22、C11-F04、C17-F01、C10-F06/F03。前序GetTx/CompilePreview与持久Core元数据仍按 [COMPILE_PREVIEW交接](SUPERVISOR_HANDOFF_2026-09-14_COMPILE_PREVIEW.md)及current消费；只在需要精确来源时展开。PM04 README“PM17尚待消费”的旧说明仍交下一owning PM04按#1264更新，不越权改领域current。

Supervisor在正常高层等待/调度/收口继续fresh查Zcode返回，不等用户提醒、不声称后台实时唤醒；本轮收口查询无codex-review返回。两PM `Zcode: none`：主线必需保存provider不可投递、没有新Reference ID，#287条件未触发；#291是已完成。固定Zcode启动提示只引用协作协议。

## 保全

共享 `/work/xui` HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`、dirty文档和index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e` 已再次核对；禁止reset/clean/checkout/merge/rebase覆盖。共享main不是产品最新基线。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`；完整归档 `/home/capi/.codex/task-artifacts/xui-supervisor-recovery-20260913-01a09a65/predecessor-c002-full-tree-9dbd7b90.tar.gz` SHA256 `bd95cc318b8519675f2750e7f2228452c16f3d42e7725396116e46128cfe2e66` fresh一致。c002目录缺失来源不明；原worktree锁记录保留，不重建或推断清理主体。历任指定资源继续保全，不扩为历史清理工程。

`/tmp/xui-pm17-f21-preservation` 的bundle/patch/metadata和六个 `refs/pm17-preserve/pr-*`存在，本轮与fresh PR head一致：197=`2ca65b79bcacb919b9b2eb0c0d71e9193bc70bf9`、201=`0c7115c0b2ce9f0dee3d14e4461324005e8df0bd`、209=`fdbe186fed85b6200d4eb4528e5087af15d168b3`、211=`cf9c871c6cfb46436c8e3829fb144452e7d200d1`、213=`5cf9d059b299fcd02196bd309c4da9af0658b1a1`、215=`95d95cf0e869a637c1871728e0a696d32c483d46`。#197/#201 CLOSED但base暂停保留，#209→211→213→215 OPEN未接管、未验收、独有提交未处置；不盲复/rebase/delete。PM04历史stack同样未处置。

本轮提示与原文/进度包在 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09b8c`；前任指定材料及PM06/PM17证据目录继续保留。继任核验存在性，不按旧记录猜目录还在或谁删的。

## 完整可复制继任提示

```text
你是新的正式 XUI Supervisor，接续 01a09b8c-a471-7701-8a56-af5e2c2d3614。用户已手动开启持续工作，旧停止仅约束上轮。本Supervisor因接管历史与两PM通信累积上下文负担冻结新Function，全部PM现已最终返回并自然收口归档，无待返回Role。不要恢复旧Role，不停在接管确认，不等待用户重复提醒。

从create_thread实际assigned隔离工作树的docs/README.md走唯一启动链，全文读docs/core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_REPLACE.md，完整理解DELIVERY/GITHUB/ZCODE_COLLABORATION，相关PRODUCT/ARCHITECTURE、PM17 current和精确catalog；不重扫全仓/历史或重验已交付产品。不要手工另建worktree代替assigned cwd，不操作受保全共享/work/xui。核验当前用户自有HOME/CODEX_HOME/config/auth ownership、sudo、真实Astra medium/full-access/never和GitHub身份，不输出密钥。

先fetch并fresh核验origin/main、文档#1268/#1267终态、Role和保全。产品main51b460e3，最终文档main以#1268 merge为准。PM06 #291/#1265已经独立验收PASS，仅合mirror e67df8db，fixed c19fa351、7artifact路径，#291 CLOSED/任务分支无，不再创建PM接回。PM17 C10-F03 #1270已合51b460e3、#1269 CLOSED，真实NewReplaceService(repo).ReplaceDraft(ctx,Draft)完整替换保存；caller显式NodeID/Version/Document，保留Version、无隐式创建/递增/applied。PM独立5项验证及验收/final/merge同树证据在交接。PM06/PM17和Worker均已归档。完成接管后向前任短确认并归档，持续推进，不等回复。

fresh选择最小后继：其他C10编辑服务/HTTP/app、Profile真实来源，PM03→PM01同源API写入，PM07/08 Push/Apply与中心运行确认，PM10策略/资格/执行仍有缺口。不重复C01-F21/F22、C11-F04、C17-F01、C10-F06/F03，不盲复旧stack。F03不等于F02局部编辑或HTTP/app已接线。实现估算188/534项、505/1571点32.1%，不是端到端完成率，不重扫计数。

PM04 README“PM17待消费”给下一owning PM04按#1264修正。PM06 README精确补丁在#298 comment5654521973，给下一owning PM06正常领域任务落盘并按F03新事实刷新；Supervisor全局任务无该路径权限，不为验收另开旁支。Supervisor允许全局路径：STATUS/ARCHITECTURE、本轮交接、USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER、archive索引和本轮用户原文；按GITHUB维护唯一文档Issue/branch/PR并收口，直接替换失效current，不能只堆顶部。

Supervisor轻量管理PM/Reviewer、用户裁决和全局文档，不读/管理Worker工作，不实现/终验/返修/合并产品。正式Supervisor/Reviewer/PM Astra medium，Worker Luna max。最多5活动正式任务，2PM各1Worker。按需create_thread已授权；失败且无任何回复立即停止创建，只读原请求，不重试另建，clientThreadId必须核验materialized。每份下级提示显式写唯一启动链、Role route、权属current、允许路径、阶段性整理/索引/历史责任、需展开历史对象和冲突链Worker→PM→Supervisor或Reviewer→Supervisor。普通技术先读实际Reference再自主选择，只有关键产品选择、范围冲突、未授权业务删除问用户。

等待PM的正常高层监控轮次也主动fresh查Zcode返回，不等用户提醒、不声称后台实时唤醒。自然调度/收口核验PM相关Reserve的published/none具体原因；本轮无新Reference ID，#287未触发。固定Zcode启动提示只引用协作协议，不另写版本。

保全共享/work/xui HEAD06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、dirty文档/index SHA2568c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e，禁止reset/clean/checkout/merge/rebase覆盖。c002原ref/完整归档及hash见交接，目录缺失来源不明。/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*、历任指定资源均留存。#197/#201关闭但base暂停保全，#209→211→213→215仍OPEN且独有提交未处置，不盲复/rebase/delete，不猜目录消失主体。

持续履职并主动监控上下文污染，尤其多轮PM通信后自检职责漂移。开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，fresh持久化后正式交接；遵守用户本轮新的明确停止指令。
```
