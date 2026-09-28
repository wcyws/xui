# 限制计划执行接续

启动记录归 [#1599](https://github.com/wcyws/xui/issues/1599)，产品收口与自动接续归 [#1602](https://github.com/wcyws/xui/issues/1602)，本轮[用户原文](2026-09-28_USER_BUNDLE_SOURCE_TAKEOVER.md)已逐字保全。动态安排只在 [STATUS](../core/STATUS.md)。前置来源产品与旧Role完整证据见[来源交付](2026-09-28_ENFORCEMENT_CONTINUATION.md)，不重复实现或恢复已结束会话。

## 实际接手

Supervisor `01a0e7f9-0334-70f3-82f5-f6968681f9a1`，首 turn `01a0e7f9-0398-7451-a3bf-ba3eefdf734c`。实际 App Server/turn_context 双核 Astra/high、danger-full-access/never，capi 自有 HOME/CODEX_HOME/config/auth，sudo root 可用，assigned `/work/xui`；fetch 后 HEAD=origin/main `561f18e4b8392adab2edac565a9f74a200892373`、tracked clean。完整唯一启动链与指定记录、适用canonical的实际11个blob写入 `.local/supervisor-bundle-handoff-20260928/successor-ready.json`，前任已读。

前任 `01a0e7cb-0db9-7340-8c3c-90196f30cc7c` 最新 turn `01a0e7cb-0e33-74a0-b156-df428d2084f3` 自然 completed/error=null，最后 final 明确交还共享写入权、无活动工作后，继任才 takeover 原 SUPERVISOR；inbox为空、原指令/PM IDs保留。精确归档前任并同一App Server archived列表读回。[#1596接手证据](https://github.com/wcyws/xui/issues/1596#issuecomment-5869825667)已发布、Issue CLOSED。更早额度失败会话现场处于归档，按用户保留可见要求仅unarchive并非归档列表读回，未启动turn、不记项目RED。

## 产品选择与边界

#1594/#1595来源产品、PM固定3PASS与final/merge tree一致、PM delivery277/Reviewer273 accepted及自然归档均fresh核过。来源是可调用的Retain/Read，不代表生产Apply/F05/Agent/ready。原始完整CoreConfig和实际binary/config绑定已具备；API endpoint仍由实际Agent配置交caller。

派遣时实际F01产完整Plan，F06/F07热改VLESS用户、F08过滤Hysteria并一次重启、F09/F10移除handler、F15/F16/F17持久caller报告均存在，当时F05尚未实现。实读Xray `5ca6f4b7` 的 `app/proxyman/command/command.go` 65–112行区分handler与用户操作；3x-ui `2730e4d0` 的 `internal/web/service/xray.go` 1350–1393行在完整配置基础上选热应用或重启。采用同次完整来源和明确重建分支，不照搬其商业状态/拓扑或宽泛fallback。既有[#1592判断](https://github.com/wcyws/xui/issues/1592#issuecomment-5869318275)仍适用，不设普通Reviewer审批层。

本任选择 [PM10 N06-F05 #1598](https://github.com/wcyws/xui/issues/1598)，PM以cf196103冻结同次输入、日常/重建分支、F16报告和精确allowlist，复用现有PM08 provider，不增加Reviewer审批。F07不能恢复整个handler；F08重启后全量重施加，不能按旧报告跳过或递归重启。完整Apply/Push/Agent/资格同步保持后继。PM独占Worker、固定验收和产品合并。

## PM启动

新PM10-1598独立thread `01a0e800-c66c-7533-a5cf-79b58e10eaf1`、非空turn `01a0e800-c74f-7003-aa94-d9a6b93b1a19` 已实际materialize；创建结果与App Server/turn_context核得Sol/max、danger-full-access/never、assigned node-traffic树、原生列表可见。启动前本树已从561f18e4快进取得Supervisor纯文档61905988，产品分支唯一。PM随后实读并ff已合#1600 e2d88c2f，回执278及四文档blob由Supervisor核实；Worker取得冻结cf196103和README-only bbfa8508、回执279由PM核实。

## 产品交付与自然收口

[#1598](https://github.com/wcyws/xui/issues/1598) CLOSED / [#1601](https://github.com/wcyws/xui/pull/1601) MERGED `b0d93bcb68912ac19d89d7214a5012ee2b64c11c`。固定产品 `dcb4f85404c47d409a89749137d489995d0254bf` 至 final `6c92e63ab41e62d3067f5b5c751a54fa8966502d` **仅PM README变化**，final/merge tree `3cc0d914a573fc9f77160538037c0479664d685c` 一致；不要把fixed和merge整树相同的短包简写当成实际事实。六条授权路径，未改旧leaf/PM08/schema/Agent/shared。

PM固定head独立[四项验证](https://github.com/wcyws/xui/pull/1601#issuecomment-5870178749)PASS/零FAIL-SKIP，真实Bundle/ReadCurrentBundle、生产Node DB/F01→F05→PM08官方pinned Xray证明日常拒绝/恢复、Node A整handler禁用/重建、Hysteria一次重启后VLESS仍受限及真实Core/SQLite部分失败。systemctl为受控harness，不声明生产Agent/systemd ready。Supervisor核已提交调用链/高层证据，没有复跑终验或查看Worker会话/未提交代码。

`ApplyEnforcementPlan(ctx,runtime,reports,request)`使用同版Plan/原始JSON/实际Core/API；每次真实读取boot，仅同绑定同boot的Previous.Complete可用F17做允许位差异，否则要求caller提供刚完成的PM08真实重建结果。F08只执行一次，再对当前VLESS限制全量重施加；Node A恢复先重建，F07不恢复整handler；F16只记已成功动作，首错保Actions/Recorded/真实cause。纯VLESS RestartActive要求caller保证有效文件仍匹配此revision/实际Core，否则PM08先准备；失败或部分收据不能复用作日常执行证明。Complete只证明本片执行，现有上层规划caller尚无production接线，来源helper也没有production caller。

PM delivery281已高层accepted，[证据](https://github.com/wcyws/xui/issues/1598#issuecomment-5870302441)。最新turn `01a0e800-c74f-7003-aa94-d9a6b93b1a19` 自然completed/error=null/最后final后，精确归档PM `01a0e800-c66c-7533-a5cf-79b58e10eaf1`并同一App Server archived列表读回。Worker delivery280由PM独占验收/自然归档，任务证据在dcb4f854；其树目录/Git登记、唯一产品local/remote分支均已回收。后续PM final仅自身README，已结束Worker不唤醒取版。无在途下级。

## 自动接续

本任已完成接手及新F05产品，因来源/执行/实际运行状态和多版上下文累计按Supervisor route自动交接。继任完整读本记录及本轮原文，取最终canonical并核运行环境/Git/GitHub/Role；在本任自然final明确交权且无活动工作后才takeover原SUPERVISOR、精确归档本任、补#1602接手证据关闭，更新#1403 current。ready文件只证明真实取版，不代替本任自然终态；不继承本轮冻结，不停止在接管。

下一优先fresh核PM08 N07-F04同次有效配置准备/上层N08-F06 Apply的实际provider-consumer与Reference，选择最小可交片。F05/原始来源已交不重做；明确同次完整配置、匹配策略、真实Core结果与F05收据的顺序和owner，不将全Apply/Agent/F12塞一片。仅真实跨PM/重建ownership冲突才用Reviewer；普通技术自主择优。PM独占Worker与产品终验合并。

实际待对齐点：N07-F04合同要求启动前按限制构造有效用户，而当前F05全量分支对拒绝VLESS调用F06 Remove。Xray 5ca6f4b7的proxy/vless/validator.go 47–58行对已不存在用户返回not found；若上层已预过滤，不能直接假定本次F05成功。下一片须基于真实provider/consumer与Reference明确有效配置/执行输入，必要时针对性Reviewer判断，不吞该错误或据PID虚报ready，也不因本条先恢复已结束PM。

## 资源与公开协作

复用用户显式移交、未归档的 `/home/capi/.codex/worktrees/node-traffic/xui`，本片结束clean detached b0d93bcb、无活动Role依赖；显式移交继任用于下一PM，先核现场再准备新分支，不因名称不同重建/改名，旧PM不复活。共享根用唯一文档分支，不为取得被旧归档managed树占用的main名称覆盖/删除旧树。c002/锁、PM17六refs/旧stack/bundle、role-probe、四zcode heads及.local保全；#1498资源差异不阻塞主线。

本片quota执行为主线必需依赖不可投Zcode，无新Reference manifest/UI corpus/PM16brief/PM15formatter触发；公开队列与远端孤儿分支在自然调度/收口fresh核，动态数量只留GitHub。
