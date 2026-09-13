# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实，使用前仍须 fresh 查询 Git/GitHub/Role。

## 当前角色与交接

Supervisor `01a099dd-2ed9-7d70-96f2-fb0df46a1730`（capi，assigned `/home/capi/.codex/worktrees/c002/xui`）已完成唯一启动链与 fresh 接管。实际 rollout 为 `gpt-6-astra` / `medium`、`danger-full-access` / `approval never`；使用 capi 自身 HOME/CODEX_HOME/config/auth，sudo 可用，GitHub `wcyws`，Go1.27.1 已核验，无凭据输出。native read 可恢复且 active；read 顶层 cwd 显示 `/home/capi`，实际 session_meta/turn_context/命令 cwd 一致为 assigned c002，不以顶层摘要覆盖实际工作区。

接管 HEAD 与 fresh `origin/main` 均为 `b0d33f636198df1feadb15cfa0876a916cd66829`；#1218/#1220 MERGED、#1217/#1219 CLOSED。#1212/#1216 合并 SHA 与[正式编译交接](SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)一致。前任 `01a09948-5140-7d81-b776-dc265f309646` 已收到短接管回执，归档成功并在归档列表；851f 干净且保全包存在。

原派 PM 已最终返回。最后 PM06 `01a09968-9414-7fa2-a64a-15f21d6d2724` 本轮 native wait 再次确认 completed 和最终短证据，归档列表一致；6f98/601b/e230/6cc7/ef25 均已无目录，没有继承待返回 PM/Worker。历史 Role 不恢复。

接管文档 #1222 已合并，#1221 已关闭。本轮 PM05 `01a099e0-ce03-7f61-9d2c-9ce4946c67d4` 已返回 C11-F07 最终短证据；产品 #1226 MERGED、#1225 CLOSED，#22/README 已同步，无 Active 或待返回 Worker。PM05 native wait 确认 completed/final 后已归档且列表确认，干净 assigned 7a67 已回收。

fresh C17-F07 合同与代码核对：必需 provider C11-F07 已交付，ApplyRawPatch 仍未实现。已创建新正式 PM06 `01a09a0a-0245-70c1-b317-604bc26ee636`，assigned `0bd4/xui`；native list/wait 为 active，实际 rollout 为 Astra medium、完全访问/never，自身环境与 sudo 已核验。唯一任务 C17-F07 消费 helper，校验 patch 后必需 API/统计/稳定身份并返回字段错误；普通实现与验收由 PM 自主执行，完整 C17-F01/maps/Apply 仍是后继。

C17-F07 沿同一 #1227 / draft PR #1228 继续。用户已批准高级 patch 不直接增删用户或修改认证信息，由中心模型管理身份关系；同时要求实际参考 ref 面板模板/配置生成/高级覆盖代码。已通知 PM06 解除等待，定向核对源码后冻结合同并自主继续唯一 Worker/独立验收，无需再批准普通技术选择。PM 已实际核对 3x-ui `2730e4d0` 模板、DB 用户注入及 API/统计保护，确认可参考其职责分离；自动补回行为与 XUI 已明确的冲突报错按既有裁决取舍，无需再问。Xboard 为订阅模板，只作身份来源分离佐证。具体源码与采用边界由 PM 落任务/manifest；后续 Worker 事实以 #298/native Session 为准。用户纠正已落实为统一参考调查顺序和入口/Role 路由优化，不仅追加提醒。完整原文见[身份边界批准](../archive/2026-09-13_USER_RAW_PATCH_APPROVAL.md)。

高层文档 #1224 已 MERGED，merge `2578d6a5671ac75edfac456f0c974453cafe45df`，#1223 CLOSED；参考优先顺序、入口/Role 路由与用户批准均已进入 main。先前 Git 已落地但 GitHub metadata 未同步的异常已在原 PR 刷新后解决，未另开替代 PR，任务分支已回收。

当前 Supervisor 因本轮多次用户规则纠正、两条 PM 链及 GitHub/主线状态异常积累的混用风险，冻结新增 Function。PM06 正常继续 C17-F07；其已确认唯一 Worker `01a09a36-356d-7f20-8d11-819cab4c1d0e`（assigned e0fe）正式启动、Luna/max/完全访问/never 核验通过。Supervisor 不管理 Worker、不催促或中断已派工作；等待 PM06 最终短证据或明确 blocker 后，按文档任务 #1229 fresh 持久化并自动创建正式继任。当前仍有待返回 PM06，不得按 idle 或阶段性消息提前交接。

## 已交付能力

- [#1226](https://github.com/wcyws/xui/pull/1226)，merge `aa6da6a4b5f6e76b1000f1079f49fce964e44155`，#1225 CLOSED：C11-F07 `ir.MergeRawPatch(rendered, patch any) (any, error)` 实现 RFC7396 对象递归、null 成员删除和非对象/数组替换，返回独立 UseNumber JSON 值树，保留输入。PM 独立 Go1.27.1 ir/compiler 两包通过，外部示例实际调用 helper→RenderCanonicalJSON；验收/final/merge ir tree 同为 `2de5d8ce`，final head `362aaeae` 与 merge 全树一致。[验收](https://github.com/wcyws/xui/pull/1226#issuecomment-5652365130)、[最终短证据](https://github.com/wcyws/xui/issues/22#issuecomment-5652374261)、[任务](../pm/PM05/workers/C11-F07.md)。nil patch 是 JSON null，不代表未提供 patch。C17-F07 尚未接入，必需 API/统计/身份最终检查未交付；不代表完整编译/Apply/配额完成。

- [#1216](https://github.com/wcyws/xui/pull/1216)，merge `c6ed930f20771f570cf711e8e0ba76d1155e0d2f`，#1215 CLOSED：C17-F06 `CompileLocalAPI(address)` 返回实际 API/Inbound/Rule，显式 loopback 地址、TCP dokodemo-door、内部 `xui-api` tag、StatsService/HandlerService；错误零产物，无默认端口或运行副作用。PM 独立 Go1.27.1 定向单测及官方 Xray26.7.28 临时 Core 验证通过，实际 `127.0.0.2` 端点读取统计并列出/移除编译用户。final `24bb60a7` 与 merge 全树一致，compiler subtree `751f07b1` 与验收一致。[PM验收](https://github.com/wcyws/xui/pull/1216#issuecomment-5651669314)、[任务](../pm/PM06/workers/c17-f06-local-api.md)。IPv6/localhost 仅片段测试；完整 C17-F01 须保留内部 tag、前置 API 规则并检查 raw patch 后结果。

- [#1212](https://github.com/wcyws/xui/pull/1212)，merge `4a1d734671086d8c9fd8a0c7414992034ada4b30`，#1211 CLOSED：C17-F02 `CompileInbounds(inputs, identities)` 返回实际 JSON、去重 ClientID/CoreEmail 和精确 inbound ID/tag/Core协议/成员。持久身份按 ClientIR.ID 精确关联并原值写入 Core email，保留输入与 label，所需身份/tag缺失或冲突失败零产物；同 VLESS 入站拒绝实际 lower-email 歧义。PM 独立 Go1.27.1 七包与官方 Xray26.7.28 SQLite/view→typed VLESS/HY2→实际编译产物→返回 email/tag→N06-F06→N04-F08 通过：两个目标入站新认证失效，对照与未选入站保持。final head `4480b4e0` 与 merge 全树相同，compiler subtree `42bdde4e` 与独立验收一致。[PM审阅证据](https://github.com/wcyws/xui/pull/1212#issuecomment-5651584776)、[任务与下游合同](../pm/PM06/workers/c17-f02-stable-identities.md)。仅编译产物，不是已应用 runtime 映射；没有 HY2 enforcement、真实部署或存量连接全断保证。

- [#1205](https://github.com/wcyws/xui/pull/1205)，merge `1ef5bdd5ffc758e42f315d06621ee28e121d1b87`，#1203 CLOSED：N06-F06 `quota.DisableVLESSClient(ctx, *xray.UserProvider, VLESSClientBinding{Email, InboundTags}) error` 以真实 Core email/入站 tags 顺序调用 N04-F08，首错停止并保留 cause，先前成功不回滚，空 targets 报错。PM 独立官方 Xray 26.7.28 三入站验证两个目标移除、控制用户和第三入站保持，顺序/首错/cause/取消/空目标五项 PASS；merge 产品树与验收 `e7c32325` 一致。[验收](https://github.com/wcyws/xui/pull/1205#issuecomment-5651411036)、[最终短证据](https://github.com/wcyws/xui/issues/715#issuecomment-5651415472)。

- [#1200](https://github.com/wcyws/xui/pull/1200)，merge `914a6fd27463deacc187a09e58bda627d10c08c3`，#1199 CLOSED：N04-F08 `UserProvider.RemoveVLESSUser` 真实 HandlerService 热移除。PM 独立使用官方 Xray v26.7.28 验证目标认证用户删除、新认证失败、对照用户数据往返及真实错误/cause；最终合并产品树与验收树一致。[最终短证据](https://github.com/wcyws/xui/issues/41#issuecomment-5651351457)、[PM10 交接](https://github.com/wcyws/xui/issues/715#issuecomment-5651349710)。PM08 README/task、N04-F08 catalog/Reference 已同步。本片不承诺存量连接全断或配额/Apply/生产 Agent 完成，未执行 systemd 节点部署。

- [#1184](https://github.com/wcyws/xui/pull/1184)，merge `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，#1182 CLOSED：N03-F07/F08、N07-F01、N02-F10、N10-F03 的单运行状态持久化与真实 IPC/PM09 读取链。v6 前向事务保留唯一 active 元数据为未核实来源，删除旧槽表/索引/非 active 元数据；历史 v1-v5 和公共 runner 保留。旧 Slot API/slot.list 已替换。其他 state、用量/raw baseline、配置/二进制文件、服务及失败恢复保留。证据见 [PM08 迁移任务](../pm/PM08/workers/running-state-1182.md)。
- [#1194](https://github.com/wcyws/xui/pull/1194)，merge `dfdac1a7092ad7753c5e8b229df9a089e27b5486`，#1188 CLOSED：N00-F03 实际 Xray service 绑定与 daemon-reload provider，核对有效 unit 来源和无覆盖，清除两种 confdir 环境来源；绑定不代表启动。证据见 [PM01 任务](../pm/PM01/workers/n00-f03-xray-service-1188.md)。
- [#1190](https://github.com/wcyws/xui/pull/1190)，merge `399c001d1cacc83930c39baa39ba37945d7bad5f`，#1185 CLOSED：N04-F02 消费真实 binding→start→N04-F05→进程 exe/argv/confdir 核对；未运行或不匹配不返回成功，不自动 stop/retry/recovery。证据见 [PM08 启动任务](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)。
- 三片均由 PM 独立进行针对性 Go1.27.1 验证，验收树与各自合并树一致。启动片 install+xray 联测与指定 trafficpolicy 回归通过；两项测试例外已闭合并交接 #21/#715。宿主运行 supervisord，未执行真实 systemd/Xray 部署，不能据测试宣称已部署成功。Supervisor 未代替 PM 终验产品。
- 先前 Bundle v2/直接消费者 #1172、候选检查 #1174、Bundle 检查 #1176 已交付。检查链、持久化、启动原语均不等于完整 Apply。文档审查/继任/批准见 #1178、#1180、#1183。

## 后继与裁决

C17-F02 已输出可信的本次入站编译身份与成员，N06-F06→N04-F08 已是真实调用；C17-F06 已生成真实管理 API 片段；完整 C17-F01 尚须装配、保护内部 API tag/规则并核对 raw patch 后最终映射，C23-F09 须消费同次编译产物及冻结身份/资格，PM07/08 须绑定 revision/Bundle 并实际应用后才成为运行目标。不得把 clients/inbounds 做笛卡尔积或独立重编译后混用。N06-F01/F05、资格和 Agent composition 仍缺；N07-F08 仍缺可信 revision 来源，N07-F04/N08-F06、完整 Apply 和中心观察仍未交付。旧 #715 顶部 provider 缺口描述由 PM10 后继修正，实际 PM04 view/collection policy 已存在。本次 Core 验证仅临时进程，不代表 systemd 节点部署、完整限制或存量连接全断。

后续按 current catalog/ownership 与真实调用依赖选择最小任务，跨 PM 冲突才调用 Reviewer；不恢复历史候选队列。policy 存储、unknown 回执、命令成功或空接口不能冒充运行与限制成功。

用户[已批准](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)旧 A/B API/数据迁移，已交付，不重问、不重复实现。失败恢复、整个数据库、物理旧文件删除不在批准内。实现细节先仔细审核参考源码，结合 XUI 自主选择；重大冲突才问用户。C17-F07 身份关系范围已获用户批准，当前没有待用户裁决的产品 blocker。Zcode 未启用。

## 保全

共享 `/work/xui` 本地 main 保留旧 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238` 和原 main/index/文档成果，禁止 reset/clean/checkout/merge/rebase 覆盖。保留 `/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`、root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 及其工作区；不清理其他历史 worktree。前任 capi `01a09821-6930-72f2-a5d8-9f81ae36058a` 已归档，共享工作区保留。

`/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913` 已 fresh 确认存在。旧交接要求保留的 `afd7/xui` 在 intake 已不存在且未注册；`3bfa/xui` intake 时存在，后续交接核对时也已不存在且未注册。消失来源未核实，本任务未删除或重建两者，不继续把旧“保留”状态当作存在证明。前任 `851f/xui` 保持干净并保留，额外 `/home/capi/.codex/task-artifacts/xui-supervisor-851f-20260913` 的 `tracked-worktree.tar.gz` 和 `HEAD.txt` 保留；PM `6f98/xui` 已在归档确认后干净回收。各 Role 只在自身 assigned 工作区工作；当前用户 Go `/home/capi/.local/go1.27.1` 使用前核验。临时直接消费者授权不改变永久 ownership。
