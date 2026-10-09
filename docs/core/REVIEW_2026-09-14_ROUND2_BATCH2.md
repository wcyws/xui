# 第二轮跨域文档复核续批：catalog 与其余 PM 任务

本批在 [#1303](https://github.com/wcyws/xui/issues/1303)、`codex/docs-repair-1303`、[PR #1304](https://github.com/wcyws/xui/pull/1304) 交付，已由 Supervisor 完成合并与收口。首批读取/修改基线 `a236c4e3a01f14e28bbf57dd28daab9e1fede2bd`，当时 `origin/main` 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。只集成获授权文档；前批 [#1307 报告](REVIEW_2026-09-14_ROUND2.md) 的阅读范围与本批分别记录。续读 PM02/03/04 的基线为 `bcd370002511bcb158cc5c17c40f4d0aaff57266`，包含前次 `3f2848f7` 与 Supervisor 索引更新。末批 PM08/10/16 基线为 `ef99371464a5ed264d10d78402bec5f1ecfe082d`。本报告累计记录各批实际范围；总任务生命周期见[#1303最终回执](https://github.com/wcyws/xui/issues/1303#issuecomment-5664495295)，不将报告范围扩大为全产品验收。

## 已修订及依据

1. **C00-F01**：完整合同和 ownership CSV 同步为实际 database、HTTP/HTTPS、SecretCodec 来源配置，返回 `ControllerConfig,error`，删除不存在的 SSH timeout/polling interval/workdir 字段说明及“缺少字段都用默认值”的误导。`internal/controller/app/config.go:82` 的读取、默认值、JSON/env 覆盖与校验，和 [冻结 wire](../pm/PM00/workers/controller-runnable-config-startup-contract-640.md#frozen-configuration-wire)一致：启用 transport 的 bind 必填，至少一个 transport 启用；密钥内容与 TLS 文件校验由后续 preflight 完成。配置字段完整列表引用唯一任务，不另建一份字段表。
2. **C06-F02**：完整合同/CSV 的 Output 改为 `error`；`internal/controller/tasks/registry.go:37` 对重复 kind 返回 `controller.task_handler_already_registered` 并保留原 handler。保留启动 caller 必须处理失败的原目标，不把 leaf 实现冒充完整启动编排。
3. **C02-F76**：`httpapi/router.go:71` 已注册 Task List，`httpapi/tasks/handler.go:114` 的成功/失败都走 C02-F03 `WriteAPIResultContext`。增加 `C02-F01 → C02-F76`、`C02-F76 → C02-F03`，同步完整合同/CSV 的 Calls 与 Caller。原 C29-F17、C28-F04 等消费边保留；API_COMMANDS 的 Task List 目标无需改写。
4. **C02-F50**：本批全文读 Kernel List task 和真实 HTTP handler 后，确认该 GET 只读 path/context，没有 DecodeJSON；删除 `C02-F50 → C02-F02`，同步 CSV、完整合同及 DecodeJSON 反向 caller。保留 C25-F04 和 C02-F03 真边。`app/controller.go:117` 与 `router.go:73` 证明实际装配；不是仅据 PR merged 判定。
5. **Xboard 报告**：全文读后删除中心持久配置、离线策略、迟报归属、Relay 计量与旧 Slot 的过期提问，引用 [PRODUCT 的两层流量](PRODUCT.md#两层流量与限制)、[中心保存与节点应用](PRODUCT.md#中心保存与节点应用)及 P0。保留固定 commit、外部源码链接、静态链路发现、采用/拒绝理由和研究限制。本批未重新 clone 或开展 Xboard 源码研究，不声称现行产品目标已实现。
6. **通用文档规则**：PM09 三份 task 的“已有 PM 结论所以免读 Reference”改为 canonical 先实际阅读规则，原固定版本和领域结论保留。PM09 三份 task 的独立 worktree/root/禁止 assigned `/work/xui` 等旧启动限定，及 PM09/PM13 的重复或缺索引启动顺序，改为唯一入口、DELIVERY/GITHUB、PM 路由引用；未改领域接口、验证或实现状态。PM06 报告只将账号/home/provider 流水改为中性环境核验一句。
7. **前批报告收敛**：实际读取 PM00 两份已修任务、PM07 README 后续/状态段与 Bundle task，确认前批 PM00/PM07 待办已清；从 Reviewer 旧待办表删除；PM09 后续修订复核见下方。#1314 的 merge 是 `7a6bf1ec`，PM07 修订已在本分支；不重写这两个 owner 的领域成果。

## 本批阅读范围

第二部分目标目录共113份 Markdown（README、workers，另含 PM16/WEB）；首批全文17份，续读56份（PM02 34、PM03 11、PM04 11；读取基线共2300行），末批全文40份（PM08 21份1134行、PM10 12份763行、PM16 7份489行，共2386行），累计全文113份；此113份清单已无未读。全文指逐行读正文，不代表相应领域全代码或实现验收。目录枚举只用于核对逐文件范围；PM04 本次已逐份重读原文，未以其前轮完成声明替代阅读。

### 首批全文：第二部分逐文件

| 文件 | 本批结论 |
|---|---|
| [pm/PM09/README.md](../pm/PM09/README.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/c01-f35-f36-snapshot-repository.md](../pm/PM09/workers/c01-f35-f36-snapshot-repository.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/c28-f01-persisted-summary-reader.md](../pm/PM09/workers/c28-f01-persisted-summary-reader.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/c28-f04-recent-tasks.md](../pm/PM09/workers/c28-f04-recent-tasks.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/dashboard-summary-read-contract-625.md](../pm/PM09/workers/dashboard-summary-read-contract-625.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/n10-f03-collect-slot-snapshot.md](../pm/PM09/workers/n10-f03-collect-slot-snapshot.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM09/workers/n10-f03-v5-consumer-assertion.md](../pm/PM09/workers/n10-f03-v5-consumer-assertion.md) | 首批全文；末批定向复核 5f39de74 修订，原已确认领域待办已清。 |
| [pm/PM11/README.md](../pm/PM11/README.md) | 全文；通用规则无需改；领域范围见下方边界。 |
| [pm/PM12/README.md](../pm/PM12/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM12/workers/N09-F06.md](../pm/PM12/workers/N09-F06.md) | 全文；保留有效接口与验证，产品目标与 leaf 边界继续保留。 |
| [pm/PM13/README.md](../pm/PM13/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM13/workers/C02-F50.md](../pm/PM13/workers/C02-F50.md) | 首批全文；仅修通用启动顺序和 catalog 假边；末批定向核实 8a26d805 的真实 consumer 说明。 |
| [pm/PM13/workers/C25-F04.md](../pm/PM13/workers/C25-F04.md) | 首批全文；末批定向核实 8a26d805，旧 consumer 待办已清。 |
| [pm/PM13/workers/c25-f01-get-system-info.md](../pm/PM13/workers/c25-f01-get-system-info.md) | 全文；未修改，保留既有实现与验证说明。 |
| [pm/PM14/README.md](../pm/PM14/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM14/workers/C27-F01.md](../pm/PM14/workers/C27-F01.md) | 全文；保留有效接口与验证，产品目标与 leaf 边界继续保留。 |
| [pm/PM15/README.md](../pm/PM15/README.md) | 全文；通用规则无需改；领域范围见下方边界。 |

### 首批其他全文、局部与未读

- 启动/current 全文：`docs/README.md`、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive/README 索引、routes/REVIEWER、routes/PM_INDEX、DELIVERY、GITHUB、ZCODE_COLLABORATION、REVIEW_PROGRESS、前批 ROUND2 报告。索引里的历史目标未默认展开。
- 第一部分/已修问题全文：PM00 `DOCUMENT_REVIEW_1310.md`、`workers/controller-runnable-config-startup-contract-640.md`、`workers/C01-F29.md`、`workers/c00-f03-nodes-composition-140.md`；PM06 `DOCUMENT_REPAIR_1303.md`；PM07 `DOCUMENT_REVIEW_1303.md`、`workers/bundle-single-config-1171.md`；Xboard 报告含固定源码链接定义。
- 产品/领域局部：PRODUCT 的运行、P0、中心保存、两层流量、重置、Core/Agent/readiness 相关段；PM07 README 88–145 的 Reference、后续依赖、状态与任务入口。PM00/01/05/17 其余已交付范围未重做；PM06/07其余领域 task 未纳入第二部分。
- 代码全文：`internal/controller/app/config.go`、`internal/controller/tasks/registry.go`、`internal/controller/httpapi/router.go`、`internal/controller/dashboard/persisted_summary_reader.go`、`internal/controller/telemetry/snapshot.go`、`internal/node/metrics/slot_snapshot.go`、`internal/controller/app/start_controller.go`、`internal/controller/httpapi/systemops/handler.go`、`internal/node/cert/reload_xray_after_renew.go`、`internal/controller/backup/backup.go`。
- 代码局部：`cmd/xpanel-controller/main.go:35–100`、`app/controller.go:80–129` 的真实 reader/service/transport 装配；`httpapi/tasks/handler.go:108–147` 的 Task List；`httpapi/common/response.go:1–95` 的公共 writer；`app/migrations.go` 只定位 Snapshot 注册。其余源码与产品测试未全文读取、未运行。
- Catalog 局部完整 Function 段：C00-F01、C02-F01/F02/F03/F50/F76、C06-F02、C25-F04、N09-F06、C27-F01；对应 CSV/edge 定向核对。API_COMMANDS 只读有关 Task/Draft/Kernel HTTP 与 Node command 目标段，其余 catalog 不计全文。前批 Draft 装配、Task/Dashboard 修订本批仅确认相关内容仍在，没有重做其整条验收。
- GitHub 只用 live metadata 辅助：#1314、#1093、#1153、#1184、#1115 已合并，以及 #1304 仍指向本分支；不把 PR 状态当内容审核。

## 已解决 owner 问题的复核

- PM09 `5f39de74`：定向核对七份文档的实际修订正文与差异，并全文读 [领域报告](../pm/PM09/DOCUMENT_REPAIR_1303.md)。reader/polling 分离、真实 Task List consumer、单运行 collector 及旧 assertion 证据均已整理；四条原待办已删除。本次仅把其报告启动账号/home/cwd流水改为中性描述，领域原文不变。
- PM04 `5c39cdfb`：实际 diff 已删除 C02-F27 已解决 catalog 待办；对应 current edge 仍无 DecodeJSON 假边，原 bodyless GET/验证保留。
- PM13 `8a26d805`：逐项读取 README、C02-F50、C25-F04 的修订 diff；已改为真实 HTTP/只读 UI consumer，并区分写操作/Task 后继。结合本次 Web/route/app 代码再次确认接入，不以 commit 声明替代内容核对。
- PM02 `068d80e5`：全文读领域修复报告，定向核对16份改动文档的修订正文，确认 host-key、CredentialView、已接入 consumer 与旧 catalog 待办已整理；不是重做34份全文。四条旧文档待办从本报告删除，逐文件状态同步。host-key 确认链与 CredentialView ID 的后续交付见 [Node onboarding](../pm/PM02/workers/node-onboarding.md)，此处不再列当前欠账。按 PRODUCT“Node 修改合同”、API_COMMANDS HTTP目标及完整 `nodes/update.go`、`credentials/view.go`，本次同步修正 C03-F02 responsibility 四字段范围、C04-F05 debug 的含 id 目标/三字段事实；完整合同与 CSV 一致，调用/反向关系未变。PM02报告中两项 catalog 请求已处理；本次按追加授权同步其报告请求状态，全局索引已由 Supervisor 登记。
- PM09 报告指出的 `internal/controller/dashboard/summary.go:44–45` 旧 provider 注释仍在允许文档范围外；交 PM09/PM00 后续获授权时处理，不计作产品或文档业务缺口已清零。

N09-F06 catalog 的失败恢复/限制重施加及 C27-F01 的配置打包/UI 目标均保留：现有 leaf 未覆盖并不等于目标错误。PM11/PM15 本批只有 README、没有 task；已理解产品边界，未开展对应全领域代码审计，不声称领域清零或实现完成。

## PM02/03/04 续读与修订（基线 bcd37000）

### 已落盘

- PM02/03 中14份任务和 PM03 README 的通用 Reference、启动入口/权限/目录、旧 Session 或已完成任务的重复提交指令已清理；保留原固定提交、接口、允许路径与独有验证。C02-F11 不再用旧“Worker 禁写文档”免除文档责任，后续任务仍须显式授权其证据路径；未借此授权产品修改。没有新增外部源码研究声明。
- C02-F08、C02-F13、C02-F71 实际没有请求 body 解码，删除三条到 C02-F02 的假边；C03-F06 只直接调用 C05-F04，删除到 C04-F04/C05-F01 的两条间接关系误列，保留经过 C05-F02 的真实依赖链。所有完整合同/CSV/反向 caller 同步。
- C02-F08 的输入/职责明确当前 bodyless、无 query/filter 的七字段 Node 列表；C03-F05 明确当前空 NodeFilter 与持久字段投影，filter/sort 和最近 Snapshot 的有效后继规划保留，不添加尚未存在的 Snapshot provider 边。C02-F13 事件名按真实 handler 改为 `API_NODE_SSH_TEST`。
- PM12/13/14 README 按追加授权用真实本地 task 替换“暂无任务”，分别明确 restart adapter、系统读取/Kernel HTTP、SQLite Artifact 的交付不等于对应完整业务链完成。前述入口问题已从剩余 owner 表删除。

### 全文逐文件

| 文件 | 本次处理 |
|---|---|
| [pm/PM02/README.md](../pm/PM02/README.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/C02-F11.md](../pm/PM02/workers/C02-F11.md) | 前批全文；通用规则修订证据保留；相关PM02文档待办已清，本次未重读。 |
| [pm/PM02/workers/C03-F02.md](../pm/PM02/workers/C03-F02.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/C04-F06-F07-secret-codec.md](../pm/PM02/workers/C04-F06-F07-secret-codec.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f06-node-repo-create-136.md](../pm/PM02/workers/c01-f06-node-repo-create-136.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f07-node-repo-get-190.md](../pm/PM02/workers/c01-f07-node-repo-get-190.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f08-node-repo-update-617.md](../pm/PM02/workers/c01-f08-node-repo-update-617.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f09-node-repo-delete-407.md](../pm/PM02/workers/c01-f09-node-repo-delete-407.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f10-node-repo-list-178.md](../pm/PM02/workers/c01-f10-node-repo-list-178.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f57-credential-repo-create-75.md](../pm/PM02/workers/c01-f57-credential-repo-create-75.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f58-credential-repo-get-81.md](../pm/PM02/workers/c01-f58-credential-repo-get-81.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f59-credential-repo-update-112.md](../pm/PM02/workers/c01-f59-credential-repo-update-112.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f60-list-94.md](../pm/PM02/workers/c01-f60-list-94.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f61-credential-repo-delete-125.md](../pm/PM02/workers/c01-f61-credential-repo-delete-125.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c01-f61-fk-conflict-145.md](../pm/PM02/workers/c01-f61-fk-conflict-145.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f08-handle-list-nodes.md](../pm/PM02/workers/c02-f08-handle-list-nodes.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f09-handle-create-node-314.md](../pm/PM02/workers/c02-f09-handle-create-node-314.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f13-handle-test-node-ssh.md](../pm/PM02/workers/c02-f13-handle-test-node-ssh.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f71-list-credentials-101.md](../pm/PM02/workers/c02-f71-list-credentials-101.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f72-handle-create-credential-109.md](../pm/PM02/workers/c02-f72-handle-create-credential-109.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f73-get-credential-92.md](../pm/PM02/workers/c02-f73-get-credential-92.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f74-update-credential-122.md](../pm/PM02/workers/c02-f74-update-credential-122.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c02-f75-delete-credential-161.md](../pm/PM02/workers/c02-f75-delete-credential-161.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c03-f01-create-node-311.md](../pm/PM02/workers/c03-f01-create-node-311.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c03-f05-list-nodes.md](../pm/PM02/workers/c03-f05-list-nodes.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c03-f06-test-node-ssh.md](../pm/PM02/workers/c03-f06-test-node-ssh.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c04-f01-create-credential-106.md](../pm/PM02/workers/c04-f01-create-credential-106.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c04-f02-update-credential-117.md](../pm/PM02/workers/c04-f02-update-credential-117.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c04-f03-delete-credential-155.md](../pm/PM02/workers/c04-f03-delete-credential-155.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f04-resolve-auth-84.md](../pm/PM02/workers/c04-f04-resolve-auth-84.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f05-mask-credential-87.md](../pm/PM02/workers/c04-f05-mask-credential-87.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c04-f08-get-credential-89.md](../pm/PM02/workers/c04-f08-get-credential-89.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c04-f09-list-credentials-97.md](../pm/PM02/workers/c04-f09-list-credentials-97.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM02/workers/c05-f02-host-key-provider.md](../pm/PM02/workers/c05-f02-host-key-provider.md) | 前批全文；本次定向核对 068d80e5 修订正文，已解决对应文档待办；产品差距保留。 |
| [pm/PM03/README.md](../pm/PM03/README.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C05-F01-SSH-DIAL-184.md](../pm/PM03/workers/C05-F01-SSH-DIAL-184.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM03/workers/C05-F02-CONNECTION-POOL.md](../pm/PM03/workers/C05-F02-CONNECTION-POOL.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md](../pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM03/workers/C05-F04-RUN.md](../pm/PM03/workers/C05-F04-RUN.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C05-F05-RUN-STREAM.md](../pm/PM03/workers/C05-F05-RUN-STREAM.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C05-F06-UPLOAD.md](../pm/PM03/workers/C05-F06-UPLOAD.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C05-F07-DOWNLOAD.md](../pm/PM03/workers/C05-F07-DOWNLOAD.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md](../pm/PM03/workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C07-F04-INSTALL-NODE-LAYOUT.md](../pm/PM03/workers/C07-F04-INSTALL-NODE-LAYOUT.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md](../pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md) | 前批全文；本次定向核对 cb261384 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [pm/PM04/README.md](../pm/PM04/README.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/C01-F12.md](../pm/PM04/workers/C01-F12.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/C02-F26.md](../pm/PM04/workers/C02-F26.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/C02-F27.md](../pm/PM04/workers/C02-F27.md) | 前批全文；末批核实 5c39cdfb，已解决旧待办删除。 |
| [pm/PM04/workers/C09-F01.md](../pm/PM04/workers/C09-F01.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/C09-F08.md](../pm/PM04/workers/C09-F08.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/C09-F11.md](../pm/PM04/workers/C09-F11.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/c01-f11-client-create.md](../pm/PM04/workers/c01-f11-client-create.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/c01-f12-f18-tx-read.md](../pm/PM04/workers/c01-f12-f18-tx-read.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/c01-f16-client-binding-upsert.md](../pm/PM04/workers/c01-f16-client-binding-upsert.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM04/workers/c01-f18-list-bindings-by-node.md](../pm/PM04/workers/c01-f18-list-bindings-by-node.md) | 全文；未修改，不冒充逐函数实现验收。 |

### 必要证据的实际读取范围

- 本次未重读无变化的全套启动文档；fresh 核对原 branch/PR/head、权限与自有环境，按最新授权续读。USER_REQUIREMENTS/DELIVERY 仅复核通用 Reference、唯一入口与 assigned cwd 相关段；PRODUCT 定向读 Node 修改、节点自下载和 host-key 裁决；未展开全局历史。
- 代码全文：`internal/controller/nodes/list.go`、`nodes/test_ssh.go`、`nodes/host_key_provider.go`、`bootstrap/node_state.go`、`bootstrap/layout.go`、`credentials/view.go`、`drafts/get.go`。
- 代码局部：`httpapi/nodes/handler.go:1–170,220–380`（DTO、PATCH/Create/List/SSH handler）；`httpapi/credentials/handler.go:190–223`（List）；`sshtransport/manager.go:85–205`（Node/Auth/host-key/Dial/publish）；`store/nodes/host_key.go:1–180`（首见/相同/替换事务）；`bootstrap/environment.go:1–120`（探测命令与入口）；`app/controller.go:80–123`、`httpapi/router.go:55–76`（真实注入/路由）；`store/clients/get.go:1–95`、`store/clients/list.go:1–100`、`drafts/preview.go:63–115`（显式同 tx 与普通 GET 区分）；`node/install/bootstrap.go:185–207`、`node/install/templates.go:46–86`（无参数 Agent unit）。其余相关符号仅定位，不计全文。
- PM01 README 仅定位已记录 writer 缺口和 config-only unit 完成状态，未重做其领域。PM12/13/14 README 本次只重核对应任务入口，领域任务全文证据属于首批。
- Catalog 全段定向读 C02-F02/F08/F13/F71、C03-F05/F06、C04-F04、C05-F01、C07-F02；其余直接相关 CSV/edge 定向核对。API_COMMANDS 的 Node/SSH/Credential 路由与 CredentialView 目标只局部读取；其他 API、代码和测试未完整审查。
- Fresh GitHub 已核对 #973/#978/#981/#987/#990/#993/#996/#999/#1002/#1005/#1126/#1132 merged；只为已读正文/代码提供生命周期旁证，不据此宣称整条业务验收。未运行产品测试或读取/操作旧 stack、保全 refs。

### PM03 发现处理结果

定向核对 `cb261384` 的修订正文与必要代码，不重做前批11份全文；[PM03 报告](../pm/PM03/DOCUMENT_REPAIR_1303.md)保留其独立全文范围与原验证。

| 原发现 | 已解决的文档问题与证据 | 保留的产品边界 |
|---|---|---|
| pool/RunStream 无 consumer 旧状态 | C05-F02/F04/F05 与 README 已写明真实 consumer；`app/controller.go:93–117` 接入 pool、SSH test、Kernel reader，Bootstrap layout/state 实际调用 RunStream。 | 本批未验收运行链；后续 Bootstrap 见 [PM03](../pm/PM03/workers/bootstrap-managed-node.md)，当前其余缺口见 STATUS。 |
| Upload / already-uploaded 旧输入 | C05-F06、C07-F06 已按 PRODUCT 节点自下载目标整理；`node_state.go:35–38,156–161` 仍只携带 NodeID/本地产物路径，不把路径当校验证据。 | 后续下载/校验编排已由 [PM03](../pm/PM03/workers/bootstrap-managed-node.md)交付；此行仅保留当时查读范围。 |
| config-only 与待 merge 旧阻塞 | C07-F04/F06 已记录 #990/#993 合并；`templates.go:77` 无参数 ExecStart 与文档一致。 | 后续同源配置 writer 与管理安装已由 [#1813](../pm/PM03/workers/bootstrap-managed-node.md)接通。 |

C07-F02 catalog 的磁盘/内存/端口目标与当前五命令探测范围不同；本批只定位代码入口，未把这些规划删掉，也未把 arm/386 的探测识别误作产品发布支持。P0 双架构与下载前拒绝其他架构仍以 PRODUCT 为准。

## PM08/10/16 末批全文复核（基线 ef993714）

### 已修与范围

- 全文逐行读下列40份，先前73份不重复计数。只修改通用 Reference、旧 Role 启动/账号/目录/重复派遣指令及真实任务入口；保留产品合同、固定源码版本、独有测试/失败证据和有效后继规划。原已删除 Review 的启动引用改到现行 PRODUCT/catalog；Reference 豁免改为 canonical 实际源码优先，没有开展或编造新的外部研究。
- PM08/10/16 README 本地任务入口补齐；旧 Session/环境流水删除，技术基线和复现实验保留。PM10 N06-F06 的旧 Worker 一律禁写文档指令改为 DELIVERY 责任与显式证据路径授权，不扩展产品路径。
- 实际 `ApiProvider → hooks → restApiClient → HTTP router` 证明四条遗漏边：C29-F01→C02-F58、C29-F02→C02-F08、C29-F13→C02-F08/C02-F50。完整合同、CSV 与反向 caller 同步增加；原 C29-F17→C02-F76 和有效未来边保持。
- N05-F05 的 debug 说明原本把 policy 读取归入纯函数；按真实 `node_usage.go` 改为显式 mode/deltas 计算、上层负责经 N03-F24 读取；N05-F01 的规划调用不表示已实现。三模式、无默认值、UI及全局额度目标均不变。其余 catalog 未作为全局审查。

### 逐文件全文

| 文件 | 本次结果 |
|---|---|
| [PM08/README.md](../pm/PM08/README.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/N04-F01-test-config.md](../pm/PM08/workers/N04-F01-test-config.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n02-f10-handle-slot-list.md](../pm/PM08/workers/n02-f10-handle-slot-list.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n03-f06-slot-repo-get-pair.md](../pm/PM08/workers/n03-f06-slot-repo-get-pair.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f02-start-configured-core-1185.md](../pm/PM08/workers/n04-f02-start-configured-core-1185.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM08/workers/n04-f03-stop-active.md](../pm/PM08/workers/n04-f03-stop-active.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f04-restart-active.md](../pm/PM08/workers/n04-f04-restart-active.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f05-get-runtime-status.md](../pm/PM08/workers/n04-f05-get-runtime-status.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f06-query-stats.md](../pm/PM08/workers/n04-f06-query-stats.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n04-f08-remove-vless-user-1199.md](../pm/PM08/workers/n04-f08-remove-vless-user-1199.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n04-f10-get-xray-boot-id.md](../pm/PM08/workers/n04-f10-get-xray-boot-id.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n04-f10-production-provider.md](../pm/PM08/workers/n04-f10-production-provider.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n04-f11-read-recent-logs.md](../pm/PM08/workers/n04-f11-read-recent-logs.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n07-f01-get-slots.md](../pm/PM08/workers/n07-f01-get-slots.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n07-f03-check-candidate-config-1173.md](../pm/PM08/workers/n07-f03-check-candidate-config-1173.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n08-f01-inspect-bundle.md](../pm/PM08/workers/n08-f01-inspect-bundle.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n08-f02-validate-bundle-target.md](../pm/PM08/workers/n08-f02-validate-bundle-target.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n08-f03-extract-bundle.md](../pm/PM08/workers/n08-f03-extract-bundle.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n08-f04-apply-policy-document.md](../pm/PM08/workers/n08-f04-apply-policy-document.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/n08-f05-check-bundle-config-1175.md](../pm/PM08/workers/n08-f05-check-bundle-config-1175.md) | 前批全文；本次定向核对 d719d495 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM08/workers/running-state-1182.md](../pm/PM08/workers/running-state-1182.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM10/README.md](../pm/PM10/README.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f10-counter-get.md](../pm/PM10/workers/n03-f10-counter-get.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f12-counter-add-delta.md](../pm/PM10/workers/n03-f12-counter-add-delta.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f12-n05-f04-atomic-raw-boot.md](../pm/PM10/workers/n03-f12-n05-f04-atomic-raw-boot.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md](../pm/PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f23-n03-f24-current-traffic-policy.md](../pm/PM10/workers/n03-f23-n03-f24-current-traffic-policy.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n03-f23-n03-f24-full-collection-policy.md](../pm/PM10/workers/n03-f23-n03-f24-full-collection-policy.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n05-f02-parse-xray-stat-name.md](../pm/PM10/workers/n05-f02-parse-xray-stat-name.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM10/workers/n05-f03-compute-delta.md](../pm/PM10/workers/n05-f03-compute-delta.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n05-f04-apply-counter-delta.md](../pm/PM10/workers/n05-f04-apply-counter-delta.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n05-f05-compute-node-usage.md](../pm/PM10/workers/n05-f05-compute-node-usage.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM10/workers/n06-f06-disable-vless-client-1203.md](../pm/PM10/workers/n06-f06-disable-vless-client-1203.md) | 前批全文；本次定向核对 492e9249 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/README.md](../pm/PM16/README.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/WEB.md](../pm/PM16/WEB.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/workers/c29-f02-nodes-page.md](../pm/PM16/workers/c29-f02-nodes-page.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/workers/c29-f13-system-page.md](../pm/PM16/workers/c29-f13-system-page.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/workers/c29-f17-tasks-page.md](../pm/PM16/workers/c29-f17-tasks-page.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/workers/dashboard-rest-consumer-629.md](../pm/PM16/workers/dashboard-rest-consumer-629.md) | 前批全文；本次定向核对 acd43555 对应修订，原文档发现已解决；产品边界及固定验证保留。 |
| [PM16/workers/web-production-artifact-656.md](../pm/PM16/workers/web-production-artifact-656.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |

### PM08/10/16 发现处理结果

本次按下表定向核对 owner 修订与必要代码；前40份全文证据属于上批，不在本次重复计数。

| 原发现 | owner 修订与核实证据 | 保留的产品边界 |
|---|---|---|
| PM08-A | `d719d495`：BootID formatter/provider 分工及 QueryStats 等待句已修；`get_xray_boot_id_provider.go:12–34` 实际发现进程，counter service/repo 已传独立 cycle/raw/boot。 | N05-F01 与 Agent 采集仍缺。 |
| PM08-B | 同提交：N04-F08/N07-F03 task 已说明真实 consumer；`quota/disable_vless_client.go:22–33` 和 `deploy/check_bundle_config.go:16–22` 直接调用存在。 | 资格、全部用户限制、Agent/完整 Apply 尚未闭合。 |
| PM08-C | 同提交：N08-F03/F04 task 已改为 N08-F06 直接规划上层；旧 N02-F09-shaped harness 明确只为测试。完整合同/CSV 保留 N02-F09→N08-F06→leaf。 | ApplyBundle 尚未实现，保留 N02-F03 registry 目标关系。 |
| PM10-A | `492e9249`：repo/service 完整六参数、raw/boot 同次写回与三模式 alias 已一致；`counter_service.go:21`、`counters/repository.go:166`、`node_usage.go` 与修订相符。`delta.go` 也支持负值说明限于非负 raw 输入。 | 独立 cycle provider 完成不等于完整采集或账本。 |
| PM10-B | 同提交：四字段完整 policy、mode-only 兼容委托、已组合 migration/Apply consumer 已修；`trafficpolicy/repository.go:75–167`、`core/migrate.go:80–82`、`deploy/apply_policy.go:24–37` 相符。 | 存储成功不代表运行确认与限制执行。 |
| PM10-C | 同提交：稳定身份与同次编译映射已说明；`compiler/inbounds.go:26–55,84–118`、`drafts/preview.go:106–132` 与原 PM04 provider 证据相符；N04-F08 重复交接已删。 | 节点实际已应用映射、资格/N06-F05、跨节点账本与 Agent 仍缺。 |
| PM16-A | `acd43555`：WEB/Dashboard task 已列四 GET 及五个 unavailable 方法；`restApiClient.ts:267–382`、`router.go:64–74`、app 装配相符。 | 普通 TaskRecord 不等于 rich Task/stream，页面写操作仍待实现。 |
| PM16-B | 同提交：Nodes/System 已合并状态与固定验证分开，Tasks #1140 状态亦同步；原 System SSR 证据未夸大成浏览器交互证明。 | 没有重跑 UI/浏览器测试或宣称整页目标完成。 |

### 末批其他阅读与限制

- 唯一启动链、三份 Reviewer current 与 PM09 领域报告全文；DELIVERY 已有完整阅读，本次定向复核 assigned cwd/文档责任；GITHUB 全文重核；ZCODE_COLLABORATION 本次只读职责/准入相关段。archive 索引目标无新的裁决冲突，未默认展开历史。PM09/04/13 修订仅按上述问题读取相关 diff/正文，不重复计入113份。
- 本次代码全文：`internal/node/traffic/node_usage.go`、`traffic/counter_service.go`、`quota/disable_vless_client.go`、`deploy/check_bundle_config.go`、`deploy/apply_policy.go`、`xray/get_xray_boot_id_provider.go`；`web/src/pages/{DashboardPage,NodesPage,SystemPage}.tsx`、`web/src/hooks/useApiData.ts`、`web/src/api/context.tsx`、`web/src/App.tsx`。
- 代码局部：`internal/node/state/counters/repository.go:90–215`、`state/trafficpolicy/repository.go:1–185`、`state/core/migrate.go:1–110`、`deploy/extract_bundle.go:95–178`；`internal/contracts/trafficpolicy/trafficpolicy.go:1–45`；`internal/controller/clients/types.go`、`clients/list_node_clients.go:1–115`、`drafts/preview.go:95–143` 与身份符号定位；`internal/xraymodel/compiler/inbounds.go:1–165,170–182,305–321`；`web/src/api/restApiClient.ts:260–395` 和路由常量；Controller router:50–82、app/controller:85–126、command:62–83。未读其余函数体/测试或声称整包审计。
- PRODUCT 定向读中心保存、两层限制、raw reset、三种计量；API_COMMANDS 定向读相应 Node/Dashboard/Kernel/Task 路由；catalog 全段读 N04-F08/F10、N03-F12/F23/F24、N05-F04/F05、N08-F03/F04/F06、C29-F01/F02/F13/F17，随后核对相关 C02 反向字段。其余 catalog/全部 API 不计全文。
- GitHub fresh 查询 #1009/#1095/#1205/#814/#821/#824/#1176/#754 均已 merged，仅作已读代码/正文的交付旁证；无产品测试、浏览器测试、外部 Reference 新研究或保全资源操作。

## 第二部分未读范围

原113份 README/task/WEB 逐文件清单已全部全文读取，没有剩余文件。这个分母不包括 PM00/01/05/17 已另交付范围、PM06/07其他领域任务、后续新增文件、全部源码/测试、全部 catalog 或历史索引目标；未读代码范围如上，不据此宣称全产品文档或端到端验收完成。上述 owner 已修正文档并经本次定向核实；本总任务已由 Supervisor 合并及收口，见 #1303 最终回执。PM06 另18份沿前轮证据、本轮未重读，不属于113份清单。

## 验证与交接

前次 `3f2848f7` 文档验证：14个允许文件；534个 Function 中7行指定字段与完整合同一致；新增2条真实调用边、删除1条 Kernel GET DecodeJSON 假边，相关 Calls/Caller/edge 三方正反向一致；其他函数字段、ownership/points 和调用边不变。91个本地链接（含20个锚点）、允许路径与 `git diff --check` 通过；不运行产品测试，不宣称端到端验收。校验计数与 commit 回执见 #1303。

本次 `bcd37000` 后续批验证：23个允许文档；534个 Function 中8行指定字段同步完整合同与 CSV，精确删除5条假边，相关 Calls/Caller/edge 正反向一致，其余字段、ownership/points 与调用边不变。检查本次修改文件及56份全文范围的265个本地链接（含44个锚点）、逐文件清单、40份未读范围、允许路径与 `git diff --check` 均通过。内容结论另由上方实际正文/代码证据支撑，链接通过不代表实现完成；未运行产品测试。

末批 `ef993714` 后验证：30个允许文档；534个 Function 中仅7行指定字段同步完整合同/CSV，精确新增4条 Web 消费边，没有删除边；相关 Calls/Caller/edge 正反向及 ownership 一致，其他所有字段与既有调用边保持。40份全文清单的基线2386行、累计113份清单及 README 本地任务入口逐项核对；修改文件与本批40份范围内340个本地链接（含58个锚点）、PM09仅指定环境段变更、允许路径与 `git diff --check` 通过。逐项 diff 自审确认仅通用指令/目录及获授权 catalog/current 修订；产品目标、独有验证和有效规划保留。计数与链接用于验证文档结构，内容结论由实际全文和上述代码证据支撑；没有运行产品测试。

REVIEW_PROGRESS 与前批 Reviewer 报告已引用本文件。全局 archive/README 已由 Supervisor 的 `bcd37000` 增加本报告入口；既有覆盖已由 Supervisor 登记；最终结果与总任务状态由 Supervisor 更新高层索引/STATUS，USER_REQUIREMENTS/STATUS/全局索引未改。保留原总分支/PR，由 Supervisor 决定总 PR 后续；不操作旧 stack/保全 refs、不创建其他 Role 或任务。

Zcode: none（本批是跨域文档集成，没有交付新 Function 或触发领域 Reserve 的产品实现；现有用户授权禁止额外投递，所发现领域问题交原 owner，不制造独立任务）。

## 最终定向核验与范围

读取基线 `ac9310b5d6c2a073d03199e45288fe244654ce1f`，总分支仍为 `codex/docs-repair-1303`，main/origin/main 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。本次核实 PM02 `068d80e5`、PM03 `cb261384`、PM08 `d719d495`、PM10 `492e9249`、PM16 `acd43555` 与治理同步 `582551d0`；此前 PM09/04/13 的实际修订证据承接上批。上述 owner 发现的文档修订已完成，处理结果与逐文件状态已同步；没有把产品缺口或有效未来调用边删除。

| 本次范围 | 实际读取/核对方式 |
|---|---|
| 启动链 | 全文 fresh 读 docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive/README、routes/REVIEWER；三份 owned current 承接已读版本并定向核对变化。DELIVERY/GITHUB/ZCODE 相对治理提交无差异，复用完整阅读。 |
| 五份 PM 修复报告 | 全文读 PM02/03/08/10/16 的 DOCUMENT_REPAIR_1303；仅同步已解决跨owner请求和总任务措辞，PM08环境段改为中性一句，原验证和领域目标不变。 |
| 1Panel 报告 | 全文；删除旧产品差异/离线待确认口吻并引用 PRODUCT 当前裁决，保留固定版本源码事实、失败限制及未研究商业组件的边界。未重新研究外部源码。 |
| owner 原文与治理入口 | 按发现定向核对上述提交的相关 diff/修订正文；PM02内容核验承接治理批，catalog两字段再次核对；README、PR模板、提醒/索引核对582551d0及当前状态。没有重读或新增113份全文计数。 |
| 必要产品事实 | 本次全文：Node traffic 的 counter_service、delta、node_usage，Xray get_xray_boot_id_provider，deploy/check_bundle_config，quota/disable_vless_client。局部：Controller app:80–127、router:52–82、bootstrap/node_state:30–42,145–166，Node install/templates:64–85、counters/repository:148–207、trafficpolicy/repository:70–167、core/migrate:72–91、deploy/apply_policy:16–45，compiler/inbounds:24–55,84–118、drafts/preview:104–134，Web restApiClient:265–388；其余相关事实承接前批代码证据，产品树相对main未变。 |
| 合同与结构 | PRODUCT 中心保存、两层限制、Node修改、节点自下载段定向读取；catalog/CSV/边按下述结构校验，不称全部合同正文重审。完整docs本地链接/锚点与入口扫描仅证明结构可达。 |

已确认的范围外建议保留三项：PM09/PM00 `internal/controller/dashboard/summary.go:44–45` 的旧 provider 注释；PM03 `internal/controller/bootstrap/node_state.go:31–33` 的 already-uploaded 注释；PM16 `web/src/api/restApiClient.ts:4–6` 的旧 REST 范围注释。三处均未改代码，不需要新产品取舍。

产品缺口只在 [STATUS](STATUS.md#尚未闭合的主链)与各 PM current 维护。本批阅读不构成产品验收；旧 host-key、CredentialView ID、下载/配置 writer、流量/Apply 与 Web 写入口欠账已由后续产品任务更新，不能从本报告恢复派工。原113份清单已读不等于这些能力完成；PM06另18份本轮未重读，全部源码、测试、历史与新增未列文档未作全文验收。本次允许路径内已确认内容发现均已处理；结构检查发现的下述5项历史入链已由 Supervisor 补齐，仍不能保证未读内容或以后执行零问题。

最终文档验证结果与 exact commit 见 #1303/#1304 同次回执；本次没有产品变更或测试，不增加流程 gate。Supervisor已同步最终结果、历史入链及Issue/PR旧待办；总PR/Issue/main/Role终态见#1303最终回执；Reviewer 不合并或关闭总任务。Zcode none：公开 Reserve #287 没有新增 accepted Reference ID，#288 没有本轮独立离线场景包需求；文档复核没有可独立投递项，不改变已启用接口或制造任务。


### 最终验证结果与 Supervisor 索引补项

临时校验命令 `python3 /tmp/reviewer-final-doc-check.py` 与 `git diff --check`：本次9个允许文档；总 PR 相对 main 共108个文件，仅 docs/** 与 PR模板。534个Function的ID、owner、points及其他非合同字段不变；本总PR修改21行32字段，与完整合同对应字段一致（Markdown竖线转义归一），调用图精确新增6条/删除6条，剩余边内容不变。788条边与全部CSV Calls/Caller的ID集合双向一致，module/active ownership与PM数量/点数映射通过。本次未修改catalog。

全量合同结构比对还显示129处既有文本差异，分布于43个Function：含1处Markdown竖线转义，其余为未改条目的详略、标点、链接或说明分置。已查看差异文本，不据此重写所有合同；这不是534个Function逐篇内容/源码验收，也不宣称两种表示逐字相同。相关本总PR21条均已单独校验。正文判断继续保留完整合同中的细节与验证，CSV简述不能用于抹去它们。

完整376份docs Markdown结构扫描：排除代码块/行内Go泛型示例后，1367个本地链接（其中176个锚点）无失效；从docs/README按真实Markdown链接遍历，曾发现下列5份未入链文件，Supervisor已在 `docs/archive/README.md` 补齐并复验。该扫描不计全文；下表保留Reviewer的实际阅读范围：

| 文件（相对docs） | 已落实索引 / Reviewer阅读范围 |
|---|---|
| `archive/2026-08-30_USER_DIALOGUE_ZCODE_ASYNC_NONBLOCKING.md` | 已在“用户原始表达”加链接；本次全文18行，原文保全不改。 |
| `archive/2026-09-06_USER_ZCODE_UNLOCK_VISIBILITY.md` | 已在同节加链接；本次全文12行，原文保全不改。 |
| `core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md` | 已在“仍有用的技术证据”按相关性登记历史身份/采集研究；本次仅读1–20行，不将旧报告设为current合同。 |
| `core/REVIEW_2026-08-29_C09_F08_PROVIDER_CONTRACT.md` | 已在同节登记原provider依赖证据；本次仅读1–18行，当前实现以active合同和PM04任务为准。 |
| `core/REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md` | 已在同节登记原compiler身份映射研究；本次仅读1–18行，旧签名/状态不得覆盖当前PM06合同。 |

archive/README 的 PM10条目、STATUS、提醒与总Issue/PR旧待办已由Supervisor同步。上述用户原文和独有证据继续保留。总 PR #1304 已合并；最终校验计数/提交见本报告验证结果，生命周期终态见 #1303 最终回执。

Supervisor补链后复验：376份Markdown、1367个本地链接、175个锚点无失效，从docs/README可达全部文档；五项补链已闭合。最终5份全局current/索引/生命周期同步只改文档；总PR仍为108个允许文件。catalog相对Reviewer最终核验未变，534个Function与788条双向边再次通过，未重作内容全文审查。
