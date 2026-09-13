# Supervisor 正式交接：稳定身份编译与本地管理 API

2026-09-13；移交方 `01a09948-5140-7d81-b776-dc265f309646`，capi，assigned `851f/xui`。文档任务 [#1217](https://github.com/wcyws/xui/issues/1217)、唯一 PR [#1218](https://github.com/wcyws/xui/pull/1218)。动态事实在继任时 fresh 查询。

## 原因与交接状态

Supervisor 因跨 PM 判断、两次 PM06 派遣及多组基线/验收状态累积，察觉历史状态混用风险，在第二次 PM06 工作期间冻结新 Function。未催促或中断已派任务；两次 PM06 均已自然完成，无待返回 PM 或 Active Worker。Supervisor 没有实现、终验或合并产品；两片均由 owning PM 独立验证并合并。

本轮接管基线 `5739abbb`，已回报并归档前任 `01a09913-773d-70f0-be5a-dd40a7e23fc1`。实际 capi 自身 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth ownership、Astra medium、danger-full-access/approval never、sudo、GitHub wcyws、Go `/home/capi/.local/go1.27.1` 均核验，无凭据输出。接管/调度/交付 current 文档 #1208/#1210/#1214 已合并，#1207/#1209/#1213 已关闭。

最后阶段，PM 通知工具以及 Supervisor 的 wait/list/归档请求未返回回执。已从本机正式 PM rollout 的 `task_complete` 和最终回复确认 C17-F06 自然完成（turn `01a09968-9739-7282-88c9-6bf7b84bd87e`，completed_at `1789282134`），并核对 GitHub tracking #298 的完整最终证据。不能因任务接口无回执重派已完成产品。

PM `01a09968-9414-7fa2-a64a-15f21d6d2724` 的归档请求已发出但结果未确认；干净 `6f98/xui` 保留，继任先 fresh 核对并完成其生命周期。尚未创建继任；本任务保持可恢复。接口恢复时按下方提示新建正式 Supervisor；也可由用户在新任务使用完整提示。新 Supervisor 接管后回报并归档移交方，保全 `851f`。

## 两项交付与真实证明

| 能力 | Issue / PR / merge | 结果与证据 |
|---|---|---|
| C17-F02 稳定身份编译 | #1211 CLOSED / [#1212 MERGED](https://github.com/wcyws/xui/pull/1212) / `4a1d734671086d8c9fd8a0c7414992034ada4b30` | `CompileInbounds(inputs, identities) (CompiledInbounds, error)` 返回 JSON、去重 ClientID/CoreEmail、精确 inbound ID/tag/Core协议/成员 |
| C17-F06 本地管理 API | #1215 CLOSED / [#1216 MERGED](https://github.com/wcyws/xui/pull/1216) / `c6ed930f20771f570cf711e8e0ba76d1155e0d2f` | `CompileLocalAPI(address string) (CompiledLocalAPI, error)` 返回 API/Inbound/Rule，显式 loopback、内部 xui-api、TCP dokodemo-door、StatsService/HandlerService |

C17-F02 从 PM04 真实 SQLite repository/view 取持久稳定身份，按 ClientIR.ID 精确关联，原值进入 Core email；不以 informational Email、UUID 或前缀猜身份。JSON 与映射同次生成，保留输入/label，缺失或矛盾映射零产物，大小写歧义只检查同一 VLESS 入站。PM 独立 Go1.27.1 七包与官方 Xray26.7.28 验证实际 typed VLESS/HY2 编译产物，完全使用返回 email/tag 调用 N06-F06→N04-F08：两个选中入站目标新认证失效，对照用户与未选入站保持。验收 compiler subtree `42bdde4e27762277f0824fb98f9d3d8766e4ca89` 与 final/merge 相同；final `4480b4e0f66c2aeeab74ade8daeb35a1fa0e9289` 与 merge 全树无差异。

- [PM 独立审阅](https://github.com/wcyws/xui/pull/1212#issuecomment-5651584776)、[完整任务与 Reference](../pm/PM06/workers/c17-f02-stable-identities.md)。
- 仅四个 compiler 实现/测试文件、PM06 README/task、C17-F02 catalog 行/段、CONFIG_FIELDS 稳定身份说明；无 label/schema/业务删除，无跨 owner 实现修改。

C17-F06 不猜默认端口、不读 DB/环境、不 SSH、不启停 Core，错误零产物。PM 独立运行 `XRAY_BINARY=/tmp/xui-pm06-c17-f02/core/xray go test -count=1 -v ./internal/xraymodel/compiler -run '^TestCompileLocalAPI'`，官方 Xray26.7.28/5ca6f4b 实际载入新增片段和既有 compiler 产物，在显式 `127.0.0.2:dynamic-port` 读取真实 API 入站计数器，列出并移除编译 VLESS 用户，下一次列表为空。IPv6/localhost 只有片段测试；不重作前片多入站认证矩阵。验收 compiler subtree `751f07b1b6428c2887e4c0ab00b31793a26830ef` 与 final/merge 相同；final `24bb60a7ea184d12d1f6e05ec93802e0f6f8a89d` 与 merge 全树无差异。

- [PM 独立验收](https://github.com/wcyws/xui/pull/1216#issuecomment-5651669314)、[完整任务与 Reference](../pm/PM06/workers/c17-f06-local-api.md)、[最新 tracking](https://github.com/wcyws/xui/issues/298)。
- 仅 local_api.go/local_api_test.go/local_api_integration_test.go、PM06 README/task、C17-F06 catalog 行/段；无调用边、owner、go.mod、Agent、Bundle、migration 或其他产品修改。

## 依赖与未交付边界

[本轮定向 Reviewer](https://github.com/wcyws/xui/issues/715#issuecomment-5651474691) 先定位稳定身份缺口，结论已被 C17-F02 消费。Reference 实际源码含 pinned Xray、Xboard、1Panel；按评论定位，不通读历史。旧 Review 中 compiler 直接输出 informational Email 的状态已被本片替代，不能据历史重新派同一任务。

- 完整 C17-F01 仍须装配并验证 raw patch 后最终 JSON/maps；保留内部 `xui-api`，避免业务 tag 冲突，将 API 规则前置。C17-F06 是真实片段 provider，不是完整总编译器。
- PM10 C23-F09 须消费同次最终编译产物及冻结身份/资格，不得 clients×inbounds 或独立重编译后混用。PM04 view/collection-policy 已有；#715 顶部旧 provider 缺口文字由 PM10 后继精确修正。
- N06-F01/F05、资格、生产 Agent composition 尚缺。PM07/08 须绑定 revision/Bundle 并实际应用后，编译映射才是可信运行目标。
- N07-F08 仍缺可信 revision 来源；N07-F04/N08-F06、完整 Apply、中心观察仍有独立依赖。不要用 policy 存储、unknown/no-op/空接口或命令成功冒充完成。
- 两片仅官方临时 Core 进程验证；没有真实 systemd 节点部署，不保证存量连接全断，不代表完整用户资格、配额、HY2 enforcement 或 Apply 成功。

以上不是新任务队列；继任 fresh 核对 catalog、ownership、provider-consumer 与实际代码后选择依赖闭合最小任务，真实跨 PM 判断才创建 Reviewer。

## Role 生命周期与保全

| Role | task / worktree | 最后核对 |
|---|---|---|
| 定向 Reviewer | `01a09949-bd24-7862-9748-d15dbfb0ac6f` / ef25 | 自然 completed/idle、归档、干净 worktree 回收 |
| C17-F02 PM06 | `01a09950-0a1d-7af0-a913-de33177dcd8a` / e230 | 自然最终返回、归档、干净 worktree 回收 |
| C17-F02 Worker | `01a09951-d664-7133-bc1f-03b4a94ba176` / 6cc7 | PM 确认自然完成归档；目录和注册已无 |
| C17-F06 PM06 | `01a09968-9414-7fa2-a64a-15f21d6d2724` / 6f98 | 正式 rollout 最终完成与 tracking 证据核对；归档请求无回执，干净目录保留 |
| C17-F06 Worker | `01a0996a-8ad8-7011-b327-0b82f8819f26` / 601b | PM 原生 wait 确认自然 completed/idle 后归档；目录和注册已无 |

两个产品分支本地/远端已回收。Reviewer 与首个 Worker 曾出现 list_threads 遗漏，但 native create/read/wait 可恢复且 active，实际模型/权限/assigned cwd 经核验；没有用替代 Session 冒充。PM/Worker 权限初检误报已由实际 sudo UID0 校正，不是产品 blocker。最后的任务接口无回执是另一项工具事实，不能与产品状态混用。

保全 `/work/xui` 旧 main `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238` 及 index/原文档成果，禁止 reset/clean/checkout/merge/rebase；三份指定备份已 fresh 确认存在：`/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`、`/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913`。保留 root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 及其工作区，不恢复、不清理其他历史资源。

旧 `afd7/xui` 在 intake 已不存在且未注册；前任 `3bfa/xui` intake 时存在，后续交接核对时不存在且未注册。来源未核实，本 Supervisor 没有删除或重建两者；不能继续声称目录存在。当前 `851f/xui` 与 PM `6f98/xui` 保留，后者待归档事实确认再按干净临时 worktree 规则处理。

用户已批准交付旧 Bundle 与 A/B 状态/API/slot.list 迁移，非 active 元数据删除不重问不重做；唯一旧 active 来源仍未核实。整个 state.db、物理配置/二进制、失败恢复删除未授权。其他业务删除先说明作用、原因、影响并询问；普通实现先认真读参考源码，技术选择自主处理，重大冲突才交用户。

## 完整可复制正式 Supervisor 提示词

```text
你是新的正式 XUI Supervisor，接替 capi 01a09948-5140-7d81-b776-dc265f309646（assigned /home/capi/.codex/worktrees/851f/xui）。前任因跨PM判断、两次PM06派遣和多轮基线/验收状态混用风险，在C17-F06工作期间冻结新增Function；原派PM已全部自然最终返回，无待返回PM或Active Worker。持续自主推进，不等待逐函数指令，不以一轮Function或中间汇报为停点。

严格从你自己assigned cwd的docs/README.md唯一启动链进入：USER_REQUIREMENTS当前要求、USER_DIALOGUE专题索引、archive索引、Supervisor route、其指定SUPERVISOR_REMINDER/STATUS，再精确读docs/core/SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md。旧VLESS/runtime交接与Review仅按archive索引在需要具体证据时读取，不通读历史或恢复旧队列。

fresh核验当前Linux用户自身HOME/CODEX_HOME/config/auth ownership（不输出secret）、真实gpt-6-astra/medium、danger-full-access/approval never、sudo、GitHub身份、正式Role、assigned cwd及Git/代码。只在自己干净assigned worktree对齐fresh origin/main，不操作共享/work/xui或其他Role工作区。Go /home/capi/.local/go1.27.1 仅为线索，使用前核验。

产品线索：C17-F02 #1212 MERGED 4a1d7346、#1211 CLOSED；真实CompileInbounds(inputs,identities)返回JSON/ClientIdentities/InboundBindings，持久身份进入Core email，精确同次映射且输入/label保留；PM独立SQLite/view→typedVLESS/HY2→官方Core→返回email/tag→N06-F06/N04-F08认证删除通过。C17-F06 #1216 MERGED c6ed930f、#1215 CLOSED；CompileLocalAPI(address)生成显式loopback的API/Inbound/Rule、StatsService/HandlerService、TCP与内部xui-api，PM独立真实127.0.0.2端点统计/用户列表/移除通过。final/merge/验收产品树一致，精确SHA/证据/路径见交接，不把线索当fresh状态。

完整C17-F01须装配并核对raw-patch后最终JSON/maps，保护内部xui-api并前置API规则；C23-F09须用同次编译产物和冻结身份/资格；PM07/08须绑定revision/Bundle并真实Apply后才成为运行目标。N06-F01/F05、资格、Agent composition、N07-F08可信revision来源及完整Apply/中心观察仍缺。#715顶部旧provider描述由PM10后继修正，view/collection policy已有。不要用存储、unknown/no-op、空接口或命令成功冒充完成。两片只证明临时官方Core，不保证存量连接全断，不代表HY2 enforcement/完整配额/Apply/systemd部署。

先fresh核对#1217/#1218文档合并及所有Role生命周期。最后PM06 01a09968-9414-7fa2-a64a-15f21d6d2724已在正式rollout task_complete和tracking #298返回最终证据，通知工具无回执；Supervisor wait/list/归档请求也无回执，因此其归档结果未确认，干净6f98保留。工具恢复后核对并完成归档回收，不重派已完成产品。其Worker601b以及前PM06 e230/Worker6cc7/Reviewer ef25均已自然完成归档回收。向前任回报短接管证据并归档01a09948，保全851f，再同步current继任事实继续推进；没有待返回PM，不需恢复旧任务等待。

Supervisor保持轻量：只管理PM/Reviewer、用户裁决、高层状态与全局路由；不管理Worker，不实现、终验、返修或合并产品。PM管理Worker、独立验证、产品合并和领域收口。正式Role用新独立可见可恢复任务，Supervisor/Reviewer/PM Astra medium，Worker Luna max；并发以fresh DELIVERY为准，不用subagent冒充。派遣明确唯一启动链/Role route/owned current/允许路径、自身环境与模型权限、阶段性文档及索引历史责任、按需证据和冲突链。跨owner唯一集成者明确，普通技术选择自主解决，重大产品冲突才问用户；Zcode未启用。

保全/work/xui旧main06ccb0e3与index/原文档，禁止reset/clean/checkout/merge/rebase；保留/tmp/xui-docs-preserve-20260912-01a09617、/home/capi/.codex/task-artifacts/xui-docs-1167-20260913、/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913，root旧任务01a09617-d2f8-7d01-ad41-2b302b12d828及其工作区，不恢复或清其他历史资源。旧afd7在前任intake已缺失，3bfa在后续核对也缺失且无注册，消失来源未核实，不把旧保留要求冒充目录存在，不擅自重建。保全当前851f；PM6f98先核对归档再回收。

旧Bundle与A/B状态API/slot.list及非active元数据迁移已批准交付，不重问重做；旧active仅未核实来源。整个state.db、物理配置/二进制和失败恢复删除未授权；其他业务删除先说明作用原因影响并问用户。按fresh catalog/ownership/provider-consumer源码选下一依赖闭合最小任务，确需跨PM全局判断才派Reviewer。

主动监控上下文污染和职责漂移，尤其多轮Reviewer/PM通信后自检是否混用历史状态、扩大范围或越级。风险可能影响理解时冻结新Function，不催促或强停已派PM/Worker，等全部PM自然返回最终短证据或明确blocker后fresh持久化正式交接；idle不能单独证明最终返回。不要自行停在接管确认或普通一轮收口。
```
