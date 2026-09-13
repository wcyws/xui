# XUI 当前状态

更新时间：2026-09-13。以下为 Supervisor 最近核对的高层事实，使用前仍须 fresh 查询 Git/GitHub/Role。

## 当前角色与交接

Supervisor `01a098b7-7cf0-7c71-a06c-d12f867b6f29`，assigned `afd7/xui`，capi 自身环境、Astra medium、完全访问/approval never 已核验。因累计上下文状态混用风险冻结新增 Function 后，已等全部原派 PM 自然返回。PM08 #1182、PM01 #1188、PM08 #1185 均已合并、最终返回、completed/idle 并归档；其干净临时工作区及任务分支已回收，Worker 生命周期由各 PM 收口。当前无待返回 PM、无 Active Worker。

按 [正式交接](SUPERVISOR_HANDOFF_2026-09-13_RUNTIME.md) 创建新 Supervisor，继任 fresh 接管后同步继任事实、归档本任务并继续自主推进。这是上下文交接，不是因 Function 完成而停止项目。历史任务不恢复。

## 已交付能力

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

本 Supervisor assigned `/home/capi/.codex/worktrees/afd7/xui` 在交接后保留。各 Role 只在自身 assigned 工作区工作；当前用户 Go `/home/capi/.local/go1.27.1` 使用前核验。临时直接消费者授权不改变永久 ownership。
