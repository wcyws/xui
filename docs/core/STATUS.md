# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实，使用前仍须 fresh 查询 Git/GitHub/Role。

## 当前角色与交接

Supervisor `01a09913-773d-70f0-be5a-dd40a7e23fc1`，assigned `/home/capi/.codex/worktrees/3bfa/xui`。2026-09-13 fresh 核验 capi 自身 HOME/CODEX_HOME/config/auth、实际 Astra medium、danger-full-access/approval never、sudo、Go1.27.1 与 GitHub wcyws；接管时 assigned 干净，HEAD=origin/main=`9f81897d4d958d0c4304e809580d4ed5257893ad`。前任 `01a098b7-7cf0-7c71-a06c-d12f867b6f29` 已收到接管证据并归档，afd7 工作区保留。

#1184/#1194/#1190/#1193 均 MERGED，#1182/#1188/#1185/#1192 CLOSED。归档列表确认原三个 PM、三个 Worker 与 Reviewer 已归档，交接列明七个临时工作区已回收，无原链待返回 PM。没有恢复历史 Role 或 Zcode；历史 worktree/分支不清理。

正式 Reviewer `01a09914-b8bf-77e0-8238-cb6a8828af2c` 已完成[跨 PM 判断](https://github.com/wcyws/xui/issues/41#issuecomment-5651222086)、返回并归档，干净 fb2e 工作区已回收。N07-F08 尚缺可核实 revision 来源；N07-F04/N08-F06 尚缺 PM10 资格/限制执行 provider，不能用现有 collection policy 或 unknown writer 填补。

PM08 N04-F08 已通过 #1200 合并并最终返回，PM/Worker 均归档，6f49/5759 临时工作区及任务分支已回收。现已派正式 PM10 `01a09936-0748-7d20-91fd-e366f6b84ff7`（assigned `a878/xui`，Astra medium），仅实现直接消费者 N06-F06，消费明确给定的用户/入站目标并调用真实 N04-F08。PM 负责 Worker、最小合同、独立验证/合并和领域文档收口；N06-F05、资格/账本及生产 composition 不在本片。活动事实以 fresh Session 为准，Supervisor 持续推进。

## 已交付能力

- [#1200](https://github.com/wcyws/xui/pull/1200)，merge `914a6fd27463deacc187a09e58bda627d10c08c3`，#1199 CLOSED：N04-F08 `UserProvider.RemoveVLESSUser` 真实 HandlerService 热移除。PM 独立使用官方 Xray v26.7.28 验证目标认证用户删除、新认证失败、对照用户数据往返及真实错误/cause；最终合并产品树与验收树一致。[最终短证据](https://github.com/wcyws/xui/issues/41#issuecomment-5651351457)、[PM10 交接](https://github.com/wcyws/xui/issues/715#issuecomment-5651349710)。PM08 README/task、N04-F08 catalog/Reference 已同步。本片不承诺存量连接全断或配额/Apply/生产 Agent 完成，未执行 systemd 节点部署。

- [#1184](https://github.com/wcyws/xui/pull/1184)，merge `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，#1182 CLOSED：N03-F07/F08、N07-F01、N02-F10、N10-F03 的单运行状态持久化与真实 IPC/PM09 读取链。v6 前向事务保留唯一 active 元数据为未核实来源，删除旧槽表/索引/非 active 元数据；历史 v1-v5 和公共 runner 保留。旧 Slot API/slot.list 已替换。其他 state、用量/raw baseline、配置/二进制文件、服务及失败恢复保留。证据见 [PM08 迁移任务](../pm/PM08/workers/running-state-1182.md)。
- [#1194](https://github.com/wcyws/xui/pull/1194)，merge `dfdac1a7092ad7753c5e8b229df9a089e27b5486`，#1188 CLOSED：N00-F03 实际 Xray service 绑定与 daemon-reload provider，核对有效 unit 来源和无覆盖，清除两种 confdir 环境来源；绑定不代表启动。证据见 [PM01 任务](../pm/PM01/workers/n00-f03-xray-service-1188.md)。
- [#1190](https://github.com/wcyws/xui/pull/1190)，merge `399c001d1cacc83930c39baa39ba37945d7bad5f`，#1185 CLOSED：N04-F02 消费真实 binding→start→N04-F05→进程 exe/argv/confdir 核对；未运行或不匹配不返回成功，不自动 stop/retry/recovery。证据见 [PM08 启动任务](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)。
- 三片均由 PM 独立进行针对性 Go1.27.1 验证，验收树与各自合并树一致。启动片 install+xray 联测与指定 trafficpolicy 回归通过；两项测试例外已闭合并交接 #21/#715。宿主运行 supervisord，未执行真实 systemd/Xray 部署，不能据测试宣称已部署成功。Supervisor 未代替 PM 终验产品。
- 先前 Bundle v2/直接消费者 #1172、候选检查 #1174、Bundle 检查 #1176 已交付。检查链、持久化、启动原语均不等于完整 Apply。文档审查/继任/批准见 #1178、#1180、#1183。

## 后继与裁决

完整 Apply、真实运行确认 writer、PM10 资格/限制执行、生产 Agent composition、中心 polling/Dashboard 仍未由上述任务交付。继任根据 current catalog 和真实 provider/consumer 选择下一依赖闭合的最小任务；跨 PM 状态迁移需要时调用 Reviewer，不恢复历史候选队列。policy 存储、unknown 回执、命令成功或空接口不能冒充运行与限制成功。

用户[已批准](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)旧 A/B API/数据迁移，已交付，不重问、不重复实现。失败恢复、整个数据库、物理旧文件删除不在批准内。实现细节先仔细审核参考源码，结合 XUI 自主选择；重大冲突才问用户。当前没有待用户裁决的产品 blocker。Zcode 未启用。

## 保全

共享 `/work/xui` 本地 main 保留旧 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238` 和原 main/index/文档成果，禁止 reset/clean/checkout/merge/rebase 覆盖。保留 `/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`、root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 及其工作区；不清理其他历史 worktree。前任 capi `01a09821-6930-72f2-a5d8-9f81ae36058a` 已归档，共享工作区保留。

前任 Supervisor assigned `/home/capi/.codex/worktrees/afd7/xui` 保留。各 Role 只在自身 assigned 工作区工作；当前用户 Go `/home/capi/.local/go1.27.1` 使用前核验。临时直接消费者授权不改变永久 ownership。
