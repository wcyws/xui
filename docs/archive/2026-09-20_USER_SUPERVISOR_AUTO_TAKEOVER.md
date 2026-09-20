# 2026-09-20 Supervisor 自动交接

## 用户原始表达

> 自动交接吧

原文来自前任 Supervisor 本轮用户消息；自动交接入口与新任务委派均明确记录该授权。它替代上一份包的手动接续方式，不要求用户复制提示词或再次说开始。

## 本次委派原文

以下为新任务收到的完整委派正文，环境路径是本次事实，不作为后继目录要求。

```text
<codex_delegation>
  <source_thread_id>01a0b89e-64fe-78e1-a817-40c7f723a84b</source_thread_id>
  <input>你是 XUI 新 Supervisor，用户已明确要求“自动交接吧”，授权本次自动接管并继续产品主线。先从实际 assigned cwd 的 docs/README.md 完成唯一启动链，再读 /tmp/xui-supervisor-auto-handoff-20260920.md 和其引用的完整交接包 /home/capi/.codex/task-artifacts/supervisor-push-intake-1325/manual-handoff.md；提示和历史 SHA 不能代替当前文档或 fresh 事实。新 assigned worktree 即正式工作目录，不要求回共享 /work/xui 修改。

使用 capi 自有 HOME=/home/capi、CODEX_HOME=/home/capi/.codex 及其 GitHub 认证，实际核验 Astra/medium、完全访问/never。Supervisor 只管理正式 PM/Reviewer、全局文档与高层生命周期，不接管 Worker、产品实现、独立验收、返修或产品 PR 合并。正式 PM/Reviewer Astra/medium，Worker Luna/max（仅所属 PM 确认真不可用时在同一 Worker 切 Terra/max）。各 Role 都负责自身权属文档。监控上下文和职责漂移，不把下级局部结论当全局指令。

本轮 F06 #1328、F23 #1329、全局文档 #1326 均已合并；main 最近 fresh=ee08b0f3b6c9a2a16cd3f5f57fc708de4367a7cf，所有已派角色自然完成归档，无待返回任务。候选下一项 PM17 C10-F08，须 fresh 排重和依赖核对后再派正式 PM；不恢复已完成角色，不先开整个 Push。最终回执 https://github.com/wcyws/xui/issues/1325#issuecomment-5748537707 。严格保全 c002 原目录/锁、六个 refs/pm17-preserve、旧分支与证据包；c002 本轮最终发现缺失后已从校验归档恢复，确切经过见包，勿声称始终存在。禁止广泛 prune。

请先报告 fresh 接管确认，再自主继续，不等待用户再次说开始。用户本次“自动交接吧”原文与接管事实由你在自身全局文档工作中持久化，替代旧包手动交接方式。旧 Supervisor 01a0b89e-64fe-78e1-a817-40c7f723a84b（host remote-ssh-codex-managed:capi）只等待原生启动确认后结束本轮，不再改仓库或调度；你确认旧任务自然结束、无活动工作后归档它。不要在旧任务仍等待你启动时归档，也不要再自动创建第三个 Supervisor。</input>
</codex_delegation>
```

## 接管事实与保全边界

新 Supervisor `01a0bdd4-dfcc-7e60-b321-9a16216fa0c5` 在实际 assigned cwd 完成唯一启动链，实际 turn 为 Astra/medium、danger-full-access/never；使用当前用户自己的 HOME、Codex HOME 与 GitHub 认证。fetch 后 HEAD=main=origin/main=`ee08b0f3b6c9a2a16cd3f5f57fc708de4367a7cf`，工作树干净。#1326/#1328/#1329 均已合并，#1325 已关闭。

前任 `01a0b89e-64fe-78e1-a817-40c7f723a84b` 最新 turn completed/error=null，已无活动工作；新任务报告 fresh 接管后，原生归档回执成功。未恢复已完成 PM/Reviewer，未创建第三个 Supervisor。

c002 在前任最终核查时曾目录缺失、登记及锁仍在，缺失原因未确定；前任从校验归档恢复后，记录全部856个普通文件逐字节一致。本轮只重新核对目录、锁、HEAD与tracked clean，不冒称重新做了856文件校验，也不声称目录始终存在。六个 preservation refs、旧 stack bundle和stack.json现存；继续保留旧分支与证据，禁止广泛prune。

协调与后续证据见 [#1330](https://github.com/wcyws/xui/issues/1330)；前轮完整终态见 [#1325最终回执](https://github.com/wcyws/xui/issues/1325#issuecomment-5748537707)。本次读取限于唯一启动链、相关产品/架构、PM17与直接依赖、指定交接包和Reviewer评论，不是全仓全文审查或产品终验。

## 默认交接方式纠正

用户随后明确：

> 除非我说手动交接, 不然一律自动交接

此为最新持续规则，替代此前委派中的“不自动创建第三个Supervisor”及旧文档可自行选择手动的执行限制。历史原文保留用于追溯，不再作为当前禁令。Supervisor应先完成自身文档和已派任务收口，然后直接创建正式继任者、确认实际启动，由继任者fresh接管并确认旧任务自然结束后归档。本次不要求用户复制提示词或再次确认，交付与启动回执见[#1336](https://github.com/wcyws/xui/issues/1336)。

用户在同轮额外询问：

> 额外问一下当前项目总进度

本次按既有统计基线加已合并新增Function去重估算，结果与方法见STATUS及#1336；没有重做全仓逐项终验，不把实现覆盖当作端到端完成率。

## 默认自动方式下的后继接管

以下保全本次收到的完整委派原文；旧SHA与具体目录仅为该次证据。

```text
<codex_delegation>
  <source_thread_id>01a0bdd4-dfcc-7e60-b321-9a16216fa0c5</source_thread_id>
  <input>你是XUI新正式Supervisor，用户最新明确裁决：“除非我说手动交接, 不然一律自动交接”。本次已授权自动继任并继续产品主线；该裁决覆盖旧包“不自动创建第三个Supervisor”、让用户指定/复制提示词的失效限制。不要为本次接管再次立即交接；以后确需交接时除非用户明确手动，一律自动创建并核实继任，不能只给提示词。

从实际assigned cwd的docs/README.md完成唯一启动链，然后读取最新完整交接入口 /tmp/xui-supervisor-auto-handoff-1336.md。先fresh确认接管再自主继续，无需用户再次说开始。当前main最近d1aad9a8c28c8d2c14f477bcd9c0b6a86a478505，但历史SHA不能替代fetch/当前文档与事实。

角色实核Astra/medium、完全访问/never，使用capi自己的HOME=/home/capi、CODEX_HOME=/home/capi/.codex和GitHub认证。新assigned目录就是正式工作目录，不要求回共享/work/xui修改。Supervisor只管理正式PM/Reviewer、全局文档与高层生命周期，不接管Worker、产品实现/独立验收/返修/产品PR合并。PM/Reviewer Astra/medium，Worker Luna/max；仅所属PM证实不可用才在同一Worker改Terra/max。各Role负责自有current/route/index与相关历史；创建下级写全启动链、allowlist、文档职责、必要历史、冲突上报与环境要求。主动监控上下文和职责漂移，不把局部结论当全局命令；普通技术读Reference实源码后自主择优。

本轮F08 #1333、纯Bundle F09 #1335、全局#1331及最新规则#1337均合并；所有已派PM/Reviewer/Worker自然完成并归档，无待返回或需恢复角色。最新文档回执 https://github.com/wcyws/xui/issues/1336#issuecomment-5748792354 ，前轮产品终态 https://github.com/wcyws/xui/issues/1330#issuecomment-5748726024 。下一步沿Reviewer https://github.com/wcyws/xui/issues/1330#issuecomment-5748645629 ，fresh排重与依赖后选择PM10独立A/B策略及资格来源的最小必要前置，不重复F08/F09或先开整条Push。

用户还问了总进度，已回答实现覆盖约34%（539/1571点，198/534个Function=37.1%），明细 https://github.com/wcyws/xui/issues/1336#issuecomment-5748785902 。这是基线加17项已合并增量，不是端到端完成率；中心配置链具备，完整策略、Push/Apply/回报、贡献账本和相关UI仍未闭合。持久化下一轮新进度时延续口径，不重复计装配/同Function补强。

严格保留c002原目录/锁、六refs/pm17-preserve、旧branch和stack证据；c002曾缺失后恢复，不能声称始终存在。禁止广泛prune和旧stack merge/rebase/删除。Zcode以current协议为准已启用，自然调度/收口核公开返回与Reserve，不专门找活。

旧Supervisor 01a0bdd4-dfcc-7e60-b321-9a16216fa0c5（host remote-ssh-codex-managed:capi）只等待本次原生启动确认后自然结束，不再编辑仓库或调度。你fresh接管并确认旧任务latest turn已completed且无活动工作后归档它，不能在其等待你的启动确认时归档。新接管/归档事实由你在自身全局文档工作中持久化。</input>
</codex_delegation>
```

Supervisor `01a0be06-8624-7822-9cdb-f0f3f0cc2cf8` 在 assigned `/home/capi/.codex/worktrees/e58f/xui` 完成唯一启动链；实际 turn 为 `gpt-6-astra/medium`、`danger-full-access/never`，capi 自有 HOME/CODEX_HOME，GitHub 为 wcyws。fetch 后 HEAD/main/origin/main 均为 `d1aad9a8c28c8d2c14f477bcd9c0b6a86a478505`，工作树干净。前任最新 turn `01a0be01-2454-7382-8d1a-1729907195aa` 自然 completed/error=null，末次工具已完成、无活动工作；本次接管确认后已原生归档，并从 archived 列表回核。未恢复已结束PM/Reviewer。

c002目录/锁及tracked clean、六个preservation refs和旧stack证据包现存；本次未重做归档逐文件校验，也没有执行广泛prune。最新规则已生效，本次继续中心独立策略的最小前置，不因接管立即再次交接；协调与后续证据见[#1338](https://github.com/wcyws/xui/issues/1338)。读取范围限启动链、相关产品/架构、PM10与直接依赖、指定交接与Reviewer证据；不称为全仓审查或产品终验。
