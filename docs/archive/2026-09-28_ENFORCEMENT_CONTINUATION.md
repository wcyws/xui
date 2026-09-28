# 完整限制执行与恢复依赖接续

本记录归 [#1592](https://github.com/wcyws/xui/issues/1592)，动态任务只在 [STATUS](../core/STATUS.md)。本轮延续用户接手额度中断后持续推进的要求，[用户原文](2026-09-28_CREDIT_LIMIT_TAKEOVER.md#用户原文)和[前任完整交付](2026-09-28_NODE_TRAFFIC_HANDOFF.md)保持；没有新的停止或手动交接要求。

## 实际接管

继任 `01a0e7cb-0db9-7340-8c3c-90196f30cc7c`，首 turn `01a0e7cb-0e33-74a0-b156-df428d2084f3`。App Server 与自身 turn_context 核得 Astra/high、danger-full-access/never，capi 自有 HOME/CODEX_HOME/config/auth，assigned `/work/xui`；fetch 后 HEAD=origin/main=`185fe4be84640841eddae3fd0adb5ecd9e44da5a`，tracked clean。已实际读唯一启动链、两份指定交接记录与适用 canonical，逐文件 blob 写入 `.local/supervisor-takeover-20260928/successor-ready.json`。

创建者 `01a0e7af-778c-7182-a94e-80402c874d09` 最新 turn `01a0e7af-d399-7b61-89cf-4472e1c06f2f` 自然 completed/error=null，最后 final 明确交还共享写入权后，继任才 takeover 原 SUPERVISOR。inbox 无待处理项，原指令和下级 IDs 保留；精确 thread/archive 成功，同一 App Server archived 列表读回。[接手与归档证据](https://github.com/wcyws/xui/issues/1590#issuecomment-5869115444)已发布，#1590 CLOSED。更早402失败Supervisor继续可见。

F09/F10、PM自然最终包及归档均已核；没有恢复已完成任务。F10固定真实Core证据及完成界限沿前任记录，不由Supervisor重跑终验。PM10一行纠正已等值集成进185fe4be。

## 依赖核对范围

F05的完整执行/恢复尚未实现。实际F09/F10经PM08移除handler；F07只给已有入站添加用户，不能直接恢复被移除的入站。F08从caller同次完整配置过滤Hysteria允许用户，N04-F09替换唯一有效文件并重启，不能由此推定后续完整认证来源已具备。Xray `5ca6f4b7` 的 `app/proxyman/command/command.go` 明确区分 AddInbound、RemoveInbound和AlterInbound；现有XUI leaf不等同于完整恢复编排。

[Reviewer判断](https://github.com/wcyws/xui/issues/1592#issuecomment-5869318275)已返回：现有PM08受控重建可以恢复被移除handler，无需先加AddInbound provider；缺口是离线/Agent重开后同一已应用版本的原始完整JSON来源。选择 [PM08 N08-F06 #1594](https://github.com/wcyws/xui/issues/1594) 必要子片，复用收到的同一Bundle，配对真实RunningConfigState，提供原始CoreConfig与实际Core绑定；不改变有效配置或推进ready，不复制wire/DB真相。具体API和文件生命周期由PM按Reference冻结，完整Apply/F05调用仍后继。

Reviewer `01a0e7d3-7281-7911-b255-1c628c5eeeff` 实际Sol/max/完全访问never、只读shared cwd，取得 `7fd78725` 及两份blob。delivery273已accepted，最新turn `01a0e7d3-735c-7e82-985e-43a84043947c` 自然completed/error=null/最后final，精确归档并列表读回。实际Reference为Xray `5ca6f4b7` 的handler/用户边界、3x-ui `2730e4d0` 的完整配置重建和1Panel `e7ef3574` 的文件恢复不等于进程结果；采用/排除与精确源码均见永久判断。Supervisor只验收这份跨域判断，未做产品终验。F05不得递归反调自身重启；Core重建后全部当前限制成功才ready。完整Apply/Agent/资格同步保持后继，不能用mock/noop或空provider冒充链路。

## 资源与公开协作

共享根继续使用唯一文档分支；本地main仍被旧归档managed树登记占用，不覆盖/删除旧树。`/home/capi/.codex/worktrees/node-traffic/xui`已核clean detached于185fe4be、无活动Role，是前任显式移交的未归档活动树，供下一PM准备新任务分支。#1498旧归档资源差异独立保留，全部STATUS保全资源保持。

本片为quota enforcement主线依赖，不可投Zcode；没有新Reference manifest/UI corpus/PM16资产brief/PM15formatter触发。公开队列/远端分支每次自然调度fresh核对，动态证据留#1592，不写成永久规则。
