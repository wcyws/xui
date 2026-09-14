# Supervisor 手动交接：配置读取 HTTP 与真实装配（2026-09-14）

本任务 `01a09edc-14b6-7fd0-b5b0-2650fad487c4` 按用户要求接替上下文故障前任 `01a09e94-c565-7d73-9579-3846fe7f9e8c`，接续原文档 #1291/#1293 与已派 PM17/PM00；未创建新任务。用户后续要求“完成本轮之后写好交接提示词, 不开新任务, 也不中断本轮”，故仅让当前任务自然完成并提供手动交接，不自动创建继任。[原文](../archive/2026-09-14_USER_SUPERVISOR_CONTEXT_RECOVERY.md)已保全。

## 接管与职责

实际 assigned `/work/xui`、Astra/medium/full-access/never、自有HOME/CODEX_HOME/config/auth ownership、sudo及GitHub已核验。共享checkout停在旧文档阶段，current按同一fresh origin/main读取，未reset/clean/checkout/merge/rebase共享目录。前任systemError核实后已归档；只管理PM和高层交付，不接管Worker，不实施或终验产品。

文档任务沿原 #1291/#1293 延续：目录规则、Supervisor自身文档PR职责、停止作用域、自然完成/排队/异常判断、普通冲突处理与Luna不可用时Terra max授权已明确。原Reviewer的14文件检查与本次追加范围分开记载，见[发现报告](REVIEW_2026-09-14_ROLE_WORDING.md)，并非全仓/全产品文档审查。领域文档来自owning PM17的六文件补丁；PM00负责自身装配合同与API消费状态，Supervisor仅做集成。

## 配置读取 adapter

C02-F17 #1292 CLOSED、[#1294 MERGED](https://github.com/wcyws/xui/pull/1294)，merge `0bf5da92abde01ef9cb5a5a1465e6dd8aae5e685`。产品仅 `internal/controller/httpapi/drafts/get.go`、`get_test.go`。`NewGetHandler(DraftReader)`的GET一次消费 `GetOrCreateDraft`，返回 `DraftView`（draft/node_clients）及现有common envelope/errors；不读body，不另造默认、持久身份或编译/Push行为。

PM17在真实commit `3f220d107a1f5802f92f23fc9111153605645b6f` 补证三项 `TestHandleGetDraft*` 全通过；验收与merge的adapter tree同为 `8b7f97d1a8a894e22153bbab7fc5d51734840aa9`。这是注入依赖测试，不是生产SQLite集成；此前错误的tree/commit与测试范围已在[公开记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)原位修正并回读。PM17 owner文档head `b0587cab9f8479886e27a3c0b9b703e1972bfb2f`经#1293集成，机械纠正EOF空行和误抄SHA。

F01仍允许缺行初始化version1未配置态；已有Draft不改Document/version/时间；F08失败零view/原错误但已完成初始化保留，不承诺跨两读取原子性。绑定/统计身份只读、不含凭据，不写回Document。产品副作用不能笼统写成“GET无副作用”。

## 真实 Controller 装配与生命周期

PM00 #1295 CLOSED、[#1296 MERGED](https://github.com/wcyws/xui/pull/1296) `cf1a399bf9eacb338cd18177cb645247c1a21e05`。同一DB/transactor与真实Draft/Client repositories → NewGetService/NewNodeClientListReader → Services.DraftReader → NewGetHandler → GET /api/v1/nodes/{id}/draft。没有新默认、领域行为或业务删除，GET仍沿F01初始化/错误边界。

独立fixed `9d7f56c05ada9504f1fb2b77d00f8825a53a5b88` 的19项focused app/router测试PASS，覆盖真实migration/SQLite/绑定视图/已有完整Draft不变/错误初始化保留与重开。关键存在性在任何测试GetOrCreate调用前用只读SQL证明。验收/Worker-final/PR-final/merge的app树 `b4f71628901cb5a649d5e4055fd05cbe304dfb2e`、httpapi树 `8e5d36642b10ec858bd2be72c73c09a1d799dcd7`一致；PR-final `e0ad2901` 与merge全树 `d4099bec702ab5c41e51df37d90c24196221344d`一致。[验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091)与[最终包](https://github.com/wcyws/xui/issues/17#issuecomment-5660775887)已回读，Supervisor只核对证据/实际接线，未重跑产品测试。

PM00及PM17产品任务均最终返回，Worker由所属PM自然归档。PM00确认分支回收、assigned b78e clean detached后自然completed/error=null，Supervisor已归档。PM17文档补丁纳入#1293后由其回收docs分支并最终归档；本次文档merge SHA及最终Role/分支状态以[#1291最终收口回执](https://github.com/wcyws/xui/issues/1291)为准，继任必须fresh核对，不把旧PM恢复为下一任务。

本轮Zcode `none(composition禁投；F17是装配必需provider；沿用3x-ui2730e4d，无新增Reference ID触发#287)`已按公开协议及实际修改核验。公开codex-review/zcode-ready查询为空；#291/#1265前轮已收口，不再接回。没有创建任何新Role或Zcode任务，不宣称后台实时唤醒。

## 剩余能力与下一任边界

已交付的持久Draft读写、F01/F02/F03/F06、PATCH/F18与compile/F20及其真实装配不重做。当前GET装配收口后，下一任按fresh依赖选择其余编辑/校验/差异入口或真实Profile、同源Agent API写入、Push/Apply/中心确认、PM10资格与贡献账本；不能从旧stack恢复任务。此次没有选择或启动下一Function。

工程实现估算193/534项、520/1571点（33.1%），只按F17已登记3点增量，装配为已有能力补强不重复计数；不是端到端完成率，不重扫计数。HTTP接通不等于UI完整、真实systemd节点部署或配额执行闭环。

PM04旧“PM17待消费”由下一owning PM04按#1264修正；PM06后继文档边界按[既有owner回执](https://github.com/wcyws/xui/issues/298#issuecomment-5654521973)，不为这两项单开旁支。

## 保全与恢复

共享 `/work/xui` HEAD `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，原index SHA256 `8c6c628edb422e7def8afdbeef0d627773da75e03ae03cd5a33a27bd2804dd5e`，dirty文档继续保全。最新main通过fetch读取，不通过覆盖共享checkout更新。自身文档使用独立临时index构造提交，没有替代worktree。

c002原ref `codex/supervisor-raw-patch-handoff-1229`=`9dbd7b90b31ac4406ea44be030233511b4fd7ce5`，worktree保全锁继续存在，完整tar继续保留。`/tmp/xui-pm17-f21-preservation`与六个 `refs/pm17-preserve/pr-*`继续保留；#197/#201关闭但base保全，#209→211→213→215不擅自恢复、rebase或删除。精确历史hash与完整tar路径见[前轮读取服务交接](SUPERVISOR_HANDOFF_2026-09-14_DRAFT_READ.md#zcode与保全)，实际存在性由使用者再次核对。

本次提交材料位于 `/home/capi/.codex/task-artifacts/xui-supervisor-01a09edc`，前任材料 `xui-supervisor-01a09e94`仍保全。用户未要求新长期记忆，本轮未写记忆文件。

## 完整可复制提示词

```text
你是新的正式 XUI Supervisor，接替 01a09edc-14b6-7fd0-b5b0-2650fad487c4。前任按用户要求完成本轮、未新开任务或中断已派任务，现在由用户手动交接。先熟读相关文档并fresh接管，不重复已交付工作；前轮停止仅约束前轮，新的执行范围以本轮用户要求为准。

从实际分配cwd的docs/README.md严格走唯一启动链，全文读取docs/core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_GET.md（含本提示）、DELIVERY/GITHUB/ZCODE_COLLABORATION、USER_REQUIREMENTS、SUPERVISOR_REMINDER、STATUS；按相关性读PRODUCT/ARCHITECTURE及所需PM current。共享/work/xui是保全的旧checkout，先fetch，再从同一fresh origin/main读current，不覆盖本地文件。Supervisor不必另建隔离worktree，不得用前任路径要求用户换目录。核验实际Astra medium/full-access/never、当前用户自有环境/认证、sudo和GH，不输出密钥。

先核对原文档#1291/#1293最终回执和合并SHA、正式Role、Issue/PR与保全资源。产品#1294 MERGED 0bf5da92、#1292 CLOSED；真实GET装配#1296 MERGED cf1a399bf9eacb338cd18177cb645247c1a21e05、#1295 CLOSED。PM17/PM00最终包及归档/分支结果见本轮交接和#1291最终回执，不恢复旧PM/Worker。确认接管后归档前任，本任务不可因仅接管而再次自动交接。

已交付GET /api/v1/nodes/{id}/draft：同一已迁移DB/transactor与真实Draft/Client repositories→NewGetService/NewNodeClientListReader→Services.DraftReader→NewGetHandler。无body，返回DraftView（draft/node_clients）common envelope。缺Draft初始化version1未配置空态；已有Document/version/时间不变；F08失败返回原错误并保留已完成初始化，无跨读取原子性，不能写成GET无副作用。PM17三项注入依赖测试只证明adapter；PM00 fixed 9d7f56c0的19项真实app/router测试证明SQLite/绑定/重开与错误边界，验收树和merge一致；详见交接，不重验已交付产品。

既有F21/F22、C11-F04、C17-F01、C10-F01/F02/F03/F06、C02-F17/F18/F20与GET/PATCH/compile真实装配不重复。仍缺其他编辑/校验/差异入口与UI、真实Profile、PM03→PM01同源Agent API写入、PM07/08 Push/Apply/中心实际确认、PM10资格和贡献账本等；按fresh catalog/代码/依赖选择，不从旧stack恢复。工程估算193/534项、520/1571点33.1%，非端到端完成率，不重扫计数。PM04/PM06后继文档责任见交接，不为其单开旁支。

Supervisor仅管用户裁决、全局文档、Reviewer/PM和高层生命周期；自身文档可按GITHUB提交/合并，产品实现/终验/返修/合并与Worker生命周期归PM，不越级。当前职责歧义修订已在#1293，报告列明实际阅读范围。普通技术先读Reference再自主选择，只有关键产品行为、范围冲突或未授权业务删除问用户。文档直接修正失效内容，同轮保全用户原文及索引，不能只堆追加。

模型：Supervisor/Reviewer/PM Astra medium；Worker Luna max，不可用时用户已授权Terra max，由PM处理原任务，不重复创建。最多5个正式活动任务、最多2PM各1Worker，未最终返回仍占原槽；idle/notLoaded/timeout不能单独证明失败，核对latest turn与最终包。按需新建已有授权，但新建失败无任何回复立即停止创建，仅只读核验原请求。新提示须写唯一启动链、Role/ownership/允许路径、阶段文档责任与冲突上报链。

Zcode只按协议在自然调度/等待/收口fresh核对公开返回及PM短回执；本轮none因composition禁投、F17为必需provider且无新Reference ID触发#287。#291/#1265已收口不重接，不制造任务、不声称后台唤醒。

保全共享HEAD 06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238、index及dirty文档、c002原ref/完整tar/保全锁、/tmp/xui-pm17-f21-preservation及refs/pm17-preserve/pr-*，精确hash/path见交接。禁止reset/clean/checkout/merge/rebase覆盖共享成果，不删除旧stack；#197/#201关闭但base保全，#209→211→213→215不盲复或删。文档提交可用独立临时index，不另建替代worktree。接替材料在/home/capi/.codex/task-artifacts/xui-supervisor-01a09edc。

主动监控上下文与多轮PM通信后的职责漂移；污染开始影响理解时冻结新Function，让已派PM自然完成并等全部最终短包，再持久化交接。不因普通收口或进度报告自行停止，不以阶段消息代替最终返回。遵守用户本任务最新停止/继续要求。
```
