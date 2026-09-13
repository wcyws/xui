# Supervisor 正式交接：单运行状态与 Core 启动

日期：2026-09-13。移交方 `01a098b7-7cf0-7c71-a06c-d12f867b6f29`（capi，assigned `/home/capi/.codex/worktrees/afd7/xui`）。交接 Issue [#1192](https://github.com/wcyws/xui/issues/1192)、PR [#1193](https://github.com/wcyws/xui/pull/1193)。这是固定证据快照，当前事实仍需 fresh 查询。

## 原因与执行状态

本 Supervisor 累计接管、删除裁决、单状态迁移和跨 PM 服务依赖通信后，识别上下文旧状态/授权边界混用风险，先冻结新增 Function，允许原派 PM01 #1188、PM08 #1185 自然完成，不催促或强停。两 PM 现均返回最终短证据、completed/idle、归档，临时工作区回收。无待返回 PM、Active Worker、待返修项或待用户裁决 blocker。继任继续自主推进，不因本轮 Function 完成停止项目。

继任仅沿 assigned 工作区的 docs/README 唯一启动链，读 Supervisor route、USER_REQUIREMENTS/USER_DIALOGUE/archive 索引，再读本文件与 STATUS。旧交接和 Review 仅按索引定位需要的历史证据，不通读全历史。

## 本轮合并事实

| 交付 | Issue / PR | merge | 能力边界 |
| --- | --- | --- | --- |
| 删除批准与参考源码规则 | #1181 / #1183 | `81be36bb0d355405dc13046c1be63c0dde9f3d5a` | 原文及全局/Role 文档同步 |
| 单运行状态和读取链 | #1182 / #1184 | `0b19d8bd076fc67c3b5cf45a213faa3d5ed92711` | N03-F07/F08、N07-F01、N02-F10、N10-F03 |
| Xray service 绑定 provider | #1188 / #1194 | `dfdac1a7092ad7753c5e8b229df9a089e27b5486` | N00-F03 最小真实绑定与 reload |
| 指定配置启动 | #1185 / #1190 | `399c001d1cacc83930c39baa39ba37945d7bad5f` | N04-F02 消费 provider、启动、进程核对 |

以上 Issue 均 CLOSED，PR 均 MERGED。移交方 fresh fetch 后产品 origin/main 为 `399c001d`；#1193 将在此基础完成文档合并。不要将本文固定 SHA 当后续最新基线。

此前 Bundle v2 #1172 (`949124c7`)、候选检查 #1174 (`31b9fdda`)、Bundle 检查 #1176 (`fff39164`) 已交付；前任交接 #1178 (`913e15cc`)、本轮 Reviewer 文档 #1180 (`e998fdb5`)、迁移收口 #1187 (`4e809ed3`)、服务依赖协调 #1191 (`97a47e5c`) 已合并。

## 代码与验证证据入口

- [PM08 单状态任务](../pm/PM08/workers/running-state-1182.md)：v6 前向事务保留唯一旧 active 元数据为 unknown 来源，删除旧表/索引/非 active 元数据。v1-v5 与 runner 保持；RunningConfigRepo Get/Upsert→service→runtime.status registry/handler 与同 service PM09 collector。旧 Slot API/slot.list 不兼容，无双轨。PM 独立 Go1.27.1 六包验证和最后 repo 复验通过，含新库/旧 v4-v5 升级、重开、两个消费者、其他数据保留和回滚、失败不推进标识/元数据；验收树与 merge 相同。
- [PM01 绑定任务](../pm/PM01/workers/n00-f03-xray-service-1188.md)：`internal/node/install/xray_unit.go` 的 `BindXrayService(binary, configPath)`，固定 xray.service，env -u 清两种 confdir 后 binary run -config，实际 Install/reload 与 FragmentPath/无 DropInPaths 核对。拒绝 DryRun/覆盖并保留 cause/文件。PM 独立 install+cmd/xnode、systemd255 特殊路径 verify、无 shell 环境清理、cause/覆盖/Agent 验证通过；产品 `2bfeaf34`、最终 `aea6d06f`，合并整树一致。不下载、不生成配置、不启动服务、不写运行状态。
- [PM08 启动任务](../pm/PM08/workers/n04-f02-start-configured-core-1185.md)：`ConfiguredCore{Binary,ConfigPath}`；停止/未安装前提→真实 binder→systemctl start→N04-F05→exe 文件身份、精确 NUL argv、两种 confdir 检查。inactive/mismatch 不成功，不自动 stop/retry/recovery。N04-F05 读取失败保持零快照/cause；已有观察状态不被后续错误隐藏。PM 独立 install+xray 联测、指定 trafficpolicy 回归、gofmt/diff-check 通过，验收 `99c0acd73d9bfb9077bc0c451df24f6da7e3b0a9` 与 merge 整树一致。宿主 supervisord，验证是测试接缝及 provider 行为，未执行真实 systemd/Xray 部署。

两项精确测试例外均在原 #1185 同一 Worker 收口，不是新 Function：

1. `internal/node/state/trafficpolicy/repository_test.go` 旧 CurrentVersion=5 断言改为 v6（仅断言/消息两行），保留 policy 功能断言，无 PM10 生产改动。PM01 曾在 `97a47e5c` 独立复现；PM08 验证并交接 [#715 comment](https://github.com/wcyws/xui/issues/715#issuecomment-5651166857)。
2. install 内部测试→deploy→xray→install 产生测试 import cycle，生产无环。`bootstrap_test.go` 中跨包 consumer 证明移至新 `bootstrap_contract_test.go`（install_test），保留内部 identity/replay/fail-forward 与等价真实 Bootstrapper→MetaRepository→BundleTargetValidator 证明。无 PM01 生产改动，交接 [#21 comment](https://github.com/wcyws/xui/issues/21#issuecomment-5651166940)。

Supervisor 只核对短证据、路径、Git/GitHub/生命周期，不代替 PM 产品终验或再跑全仓测试。三个产品 PM 已同步各自 README、唯一任务、catalog/必要跨 owner 文档和 tracking。#41 已写最终状态，两项测试例外无剩余债。

## 用户裁决与参考项目

最新原文在 [批准记录](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)：

> 同意你的删除操作,  请补充一条, 我反复强调不清楚的实现细节可以用参考项目(仔细审核源码), 如果参考项目有大的冲突, 可以来问我.  否则按参考项目的最优实现方向来做(结合本项目)

已批准且交付：旧 Bundle Slot/暂存切换/A-B 校验及消费者；随后旧 A/B 状态/API、slot.list、PM09 槽读取替换和 v6 数据迁移。旧 active 来源只保留为未核实，不冒充 applied/running revision；非 active 元数据已获准删除。不重问、不重做。

保留：整个 state.db 与其他表/计数/raw baseline、历史 migration、配置/二进制文件、正在运行服务及必要失败恢复。整个 DB、物理旧文件及失败恢复删除不在授权内；以后真需删除业务，先说明具体作用/原因/影响并询问。已决单配置、中心 Push、离线规则不重问。

Reference 必须仔细读实际源码并结合 XUI，不只看报告。PM/Worker 已分别记录采用/拒绝：1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 UI/API/router/nginx check/reload 与读取，Xray-install `e741a4f5` install-release.sh:482-634，Xray-core `5ca6f4b7` main/main.go、main/run.go、common/platform/platform.go，systemd v255 `db11bab3` is-active。文件写入/reload 成功不是运行身份确认，旧文件恢复不证明旧进程恢复。参考精确版本和路径见对应任务与 reference_manifest；不重复发起 Reference 专项。

## 后续工作边界

完整 Apply、运行确认 writer、N07-F04/N08-F06、PM10 资格与限制计划/执行、生产 Agent composition、中心 polling/Dashboard 仍未由这些任务交付。启动原语不是完整 Apply，单例 unknown 来源不是真实运行确认。不能用 policy 存储、no-op、空接口、unknown 回执冒充成功，失败恢复不得绕过最新限制或清账。

继任 fresh 查 current catalog 和 provider/consumer，选下一依赖闭合最小片；跨 PM 状态迁移确需时派 Reviewer。不要直接恢复旧 Review 的后继列表作为新派遣。当前没有用户产品方向 blocker，普通技术/环境/签名由 owning PM 按参考源码解决。

## 生命周期与保全

已 fresh 核对归档列表、completed/idle 与干净工作区后回收：

| Role | task | assigned 临时目录 |
| --- | --- | --- |
| Reviewer | `01a098b9-4f11-7441-b539-a7242f1ccbc4` | 8891 |
| PM08 迁移 | `01a098c6-64a8-7bb0-8271-9c35d129b354` | e08c |
| PM01 绑定 | `01a098e2-68dd-78e2-adcd-7c539adbca80` | 327c |
| PM08 启动 | `01a098df-4146-7210-92b1-d3ea9f00f187` | ea70 |

三 Worker 分别 `01a098c8-d2f0-78d1-bfaa-1371d889f076`（92b6）、`01a098e4-c426-7211-9055-67f28797e4b0`（0404）、`01a098f7-81be-72d2-9e64-a641edde41d9`（71a8），由 PM 归档/回收。最终归档列表可见全部 PM/Worker，临时 worktree 注册与目录已移除，产品任务本地/远端分支回收。

前任 capi `01a09821-6930-72f2-a5d8-9f81ae36058a` 已归档。共享 `/work/xui` 仍旧 main `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，原 index/文档成果保留，禁止 reset/clean/checkout/merge/rebase。保留 `/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`、root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 及其工作区。其他历史 worktree/分支不恢复、不清理。

本任务 afd7 工作区及 `/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913` 保留。当前 Go `/home/capi/.local/go1.27.1`、gh wcyws、sudo 可用，继任仍自行核验。当前 DELIVERY：Supervisor/Reviewer/PM Astra medium，Worker Luna max；最多 5 正式活动 Session 含 Supervisor、最多 2 PM 各 1 Worker，Reviewer 计入总数。未来以 fresh current 为准。禁止 subagent 冒充正式 Role；Zcode 未启用。

## 完整可复制接管提示词

```text
你是新的正式 XUI Supervisor，接替 capi 01a098b7-7cf0-7c71-a06c-d12f867b6f29。持续履行 Supervisor 职责，不停在中间汇报、不重复索取常规 Role 派遣授权。前任因累计上下文状态混用风险冻结新增 Function，已等待全部已派 PM 自然返回并归档/回收；这是正式上下文交接，不是因一轮 Function 完成停止项目。

严格走 assigned worktree 的 docs/README.md 唯一启动链、Supervisor route、USER_REQUIREMENTS/USER_DIALOGUE/archive 索引，再读 docs/core/SUPERVISOR_HANDOFF_2026-09-13_RUNTIME.md 和 STATUS。不要通读全部历史。先 fresh 核验当前 Linux capi 自身 HOME/CODEX_HOME/配置/认证、实际 gpt-6-astra/medium、完全访问/approval never、assigned cwd、Git/GitHub/Role 与实际代码。必要时只在自己的干净 assigned worktree 对齐 fresh origin/main，不操作共享 /work/xui。

最近已交付：#1184 单运行状态与 IPC/PM09 读取，merge 0b19d8bd；#1194 真实 Xray service 绑定，merge dfdac1a7；#1190 N04-F02 指定配置启动和进程核对，merge 399c001d。相关 Issue 全 CLOSED，两项测试例外亦修复并交接 #21/#715。PM/Worker 全返回、归档，临时工作区/产品分支已回收。最终证据与验证局限见交接文件；未执行真实 systemd/Xray 部署，不将测试通过称为实际部署成功。

用户已批准且交付旧 Bundle 与旧 A/B 状态/API/slot.list 迁移及非 active 元数据删除；唯一 active 来源仅作为未核实元数据。不要重问或重复实现。整个 state.db、物理配置/二进制文件与失败恢复删除不在授权内；未来确需删除业务先说明作用/原因/影响并问用户。实现细节不清楚时仔细审核参考项目实际源码，结合 XUI 自主采用最优方向，重大冲突才来问用户，不把普通技术决定上交。

Supervisor 保持轻量：用户裁决、高层状态、全局路由；正式 Reviewer/PM Astra medium，Worker Luna max，实际并发和 ownership 以 fresh current 为准。你管理 PM/Reviewer，PM 管理 Worker、独立验收/返修/产品合并及收口；不越级、不代写或终验产品。每个 Role 自行维护任务/文档/索引/历史，派遣明确路径、用户环境、模型、验证和交接。正式独立任务，不用 subagent 冒充；Zcode 未启用。

完整 Apply、真实运行确认 writer、N07-F04/N08-F06、PM10 资格/限制执行、生产 Agent composition 和中心观察仍有缺口。fresh 选择下一依赖闭合最小任务，需要跨 PM 判断时调用 Reviewer，不恢复历史候选队列。不得用存储、命令成功、unknown/no-op/空接口冒充真实运行及限制成功。

共享 /work/xui 保留旧 main 06ccb0e3 及原 index/文档成果，禁止 reset/clean/checkout/merge/rebase。保留 /tmp/xui-docs-preserve-20260912-01a09617、/home/capi/.codex/task-artifacts/xui-docs-1167-20260913，root 旧 Supervisor 01a09617-d2f8-7d01-ad41-2b302b12d828 和工作区；不恢复它。前任 assigned /home/capi/.codex/worktrees/afd7/xui 亦保留。当前 Go /home/capi/.local/go1.27.1 使用前核验。

接管后 fresh 确认无待返回 PM，核对最近 PR/Issue/分支/worktree，向前任回报短接管证据并归档 01a098b7-7cf0-7c71-a06c-d12f867b6f29；自行同步 current 的继任事实，再持续自主推进，不等待前任逐函数指令。以后自身再次出现上下文污染风险时，冻结新增 Function、不催促强停已派 PM，等全部自然返回后持久化并正式交接。
```
