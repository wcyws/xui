# 完整限制执行与恢复依赖接续

本记录的依赖判断归 [#1592](https://github.com/wcyws/xui/issues/1592)，来源交付及自动接续归 [#1596](https://github.com/wcyws/xui/issues/1596)，动态任务只在 [STATUS](../core/STATUS.md)。本轮延续用户接手额度中断后持续推进的要求，[用户原文](2026-09-28_CREDIT_LIMIT_TAKEOVER.md#用户原文)和[前任完整交付](2026-09-28_NODE_TRAFFIC_HANDOFF.md)保持；没有新的停止或手动交接要求。

## 实际接管

继任 `01a0e7cb-0db9-7340-8c3c-90196f30cc7c`，首 turn `01a0e7cb-0e33-74a0-b156-df428d2084f3`。App Server 与自身 turn_context 核得 Astra/high、danger-full-access/never，capi 自有 HOME/CODEX_HOME/config/auth，assigned `/work/xui`；fetch 后 HEAD=origin/main=`185fe4be84640841eddae3fd0adb5ecd9e44da5a`，tracked clean。已实际读唯一启动链、两份指定交接记录与适用 canonical，逐文件 blob 写入 `.local/supervisor-takeover-20260928/successor-ready.json`。

创建者 `01a0e7af-778c-7182-a94e-80402c874d09` 最新 turn `01a0e7af-d399-7b61-89cf-4472e1c06f2f` 自然 completed/error=null，最后 final 明确交还共享写入权后，继任才 takeover 原 SUPERVISOR。inbox 无待处理项，原指令和下级 IDs 保留；精确 thread/archive 成功，同一 App Server archived 列表读回。[接手与归档证据](https://github.com/wcyws/xui/issues/1590#issuecomment-5869115444)已发布，#1590 CLOSED。更早402失败Supervisor继续可见。

F09/F10、PM自然最终包及归档均已核；没有恢复已完成任务。F10固定真实Core证据及完成界限沿前任记录，不由Supervisor重跑终验。PM10一行纠正已等值集成进185fe4be。

## 依赖核对范围

F05的完整执行/恢复尚未实现。实际F09/F10经PM08移除handler；F07只给已有入站添加用户，不能直接恢复被移除的入站。F08从caller同次完整配置过滤Hysteria允许用户，N04-F09替换唯一有效文件并重启，不能由此推定后续完整认证来源已具备。Xray `5ca6f4b7` 的 `app/proxyman/command/command.go` 明确区分 AddInbound、RemoveInbound和AlterInbound；现有XUI leaf不等同于完整恢复编排。

[Reviewer判断](https://github.com/wcyws/xui/issues/1592#issuecomment-5869318275)已返回：现有PM08受控重建可以恢复被移除handler，无需先加AddInbound provider；缺口是离线/Agent重开后同一已应用版本的原始完整JSON来源。选择 [PM08 N08-F06 #1594](https://github.com/wcyws/xui/issues/1594) 必要子片，复用收到的同一Bundle，配对真实RunningConfigState，提供原始CoreConfig与实际Core绑定；不改变有效配置或推进ready，不复制wire/DB真相。具体API和文件生命周期由PM按Reference冻结，完整Apply/F05调用仍后继。

Reviewer `01a0e7d3-7281-7911-b255-1c628c5eeeff` 实际Sol/max/完全访问never、只读shared cwd，取得 `7fd78725` 及两份blob。delivery273已accepted，最新turn `01a0e7d3-735c-7e82-985e-43a84043947c` 自然completed/error=null/最后final，精确归档并列表读回。实际Reference为Xray `5ca6f4b7` 的handler/用户边界、3x-ui `2730e4d0` 的完整配置重建和1Panel `e7ef3574` 的文件恢复不等于进程结果；采用/排除与精确源码均见永久判断。Supervisor只验收这份跨域判断，未做产品终验。F05不得递归反调自身重启；Core重建后全部当前限制成功才ready。完整Apply/Agent/资格同步保持后继，不能用mock/noop或空provider冒充链路。

## 原始来源交付与最终边界

[PM08 #1594](https://github.com/wcyws/xui/issues/1594) CLOSED / [PR #1595](https://github.com/wcyws/xui/pull/1595) MERGED `4a073815e5fffe20ff09319da308defcbd94e93f`。固定产品 `75063544de46c39c7f37aff8f6116a9c1eb2785b` 至 final `9848dfc85e29e903a95a0e582e35056f70a9192f` 仅README/task变化；final/merge整树 `5aafe3b8ca2635de54dfb5edb69ef2db82eeb11a` 一致，五条授权路径。PM固定产品独立[三项真实定向验证](https://github.com/wcyws/xui/pull/1595#issuecomment-5869643530)PASS、零FAIL/SKIP，gofmt/diff clean。

`RetainAppliedBundle(receivedPath,stateDBPath,observed,actualCore)` 原wire保留收到的同版v2 Bundle；`ReadCurrentBundle(stateDBPath,running,actualCore)` 每次经生产RunningConfigRepo.Get，以原样RunningRevisionID选择 `state_db_path + ".bundles"` 下revision十六进制命名的原始文件，返回CurrentBundleConfig及实际binary/config绑定。真实BuildMatchedPolicyBundle→Inspect/Extract→Node SQLite/running/policy→F08/N04-F09固定官方Xray过滤有效文件后，重开仍取原auth/email/level。源错版、缺失、损坏不给可用成功，无fallback。持久位置沿既有state_db_path，不另造配置项、schema、资格缓存或第二运行配置真相。

生产未接入完整Apply/F05/Agent：测试里的applied是caller观察fixture，来源读取不主动确认当前Core、不推进ready或写有效文件/策略/计数。源保留helper尚无production caller；上层首次应用仍需用本次收到Bundle，真实运行与限制成功后保留同版源并记录，日后按当前running revision重读。API endpoint由F05 caller从实际Agent配置另取。被移除handler须受控重建；重建后全部当前限制成功才ready，不以持久报告相同跳过，不递归重启。

PM `01a0e7e2-b998-72d1-aed6-4ec9797aa571` 实际Sol/max/完全访问never，从 `bb442ea5` 启动，冻结 `2ea1b53e`，README-only `9409aeb0` 由PM核Worker实际取得。PM独占Worker delivery275验收、final docs `9848dfc8` 的fetch/read/ff回执276与blob核验、两个自然completed/error=null turn、精确归档及干净树回收。PM delivery277已由Supervisor高层accepted；最新turn `01a0e7e2-ba67-7543-a8ef-ada7c6f6e520` 自然completed/error=null/最后final，精确归档并列表读回。唯一产品local/remote branch已删除；无在途PM/Reviewer/Worker。领域#41 body及#715/#1403真实接口已交接，catalog[逐字段建议](https://github.com/wcyws/xui/issues/1594#issuecomment-5869666097)由Supervisor本次集成，未唤醒已结束Role取版。

## 下一任接续

本任 `01a0e7cb-0db9-7340-8c3c-90196f30cc7c` 已完成一个新产品前置，因跨轮/跨域上下文累计按Supervisor route自动交接，不以接管或普通等待作停点。继任先读实际 `/work/xui/docs/README.md` 唯一链及本记录、live #1596/#1403，核实际配置/Git/GitHub/Role；本任自然final明确交权且无活动工作后，才takeover原SUPERVISOR并精确归档本任。继任启动前的ready文件是实际取版证据，不代替本任自然终态。

下一步fresh从PM10 F05完整计划执行及其恢复真实依赖选择最小片；已交原始来源不得重复实现，不能因为原始源/叶子已可调用而忽略生产caller、当前Core配对及重建顺序。按PRODUCT单配置/两层限制及ARCHITECTURE领域边界、Reference先核真实provider-consumer；只有仍存在跨PM/Core恢复归属问题才再用针对性Reviewer，不设普通PR审批层。不要同时补全部Apply/Agent/资格同步。用户持续推进授权不因本轮交接冻结失效。

## 资源与公开协作

共享根继续使用唯一文档分支；本地main仍被旧归档managed树登记占用，不覆盖/删除旧树。`/home/capi/.codex/worktrees/node-traffic/xui`产品收口后已核clean detached于4a073815、无活动Role，是前任显式移交的未归档活动树，供下一PM准备新任务分支。#1498旧归档资源差异独立保留，全部STATUS保全资源保持。

本片为quota enforcement主线依赖，不可投Zcode；没有新Reference manifest/UI corpus/PM16资产brief/PM15formatter触发。公开队列/远端分支每次自然调度fresh核对，动态证据留#1592，不写成永久规则。
