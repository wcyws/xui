# 第二轮跨域文档复核续批：catalog 与其余 PM 任务

沿用 [#1303](https://github.com/wcyws/xui/issues/1303)、`codex/docs-repair-1303`、[PR #1304](https://github.com/wcyws/xui/pull/1304)。首批读取/修改基线 `a236c4e3a01f14e28bbf57dd28daab9e1fede2bd`，fresh `origin/main` 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。只集成获授权文档；前批 [#1307 报告](REVIEW_2026-09-14_ROUND2.md) 的阅读范围与本批分别记录。续读 PM02/03/04 的基线为 `bcd370002511bcb158cc5c17c40f4d0aaff57266`，包含前次 `3f2848f7` 与 Supervisor 索引更新。末批 PM08/10/16 基线为 `ef99371464a5ed264d10d78402bec5f1ecfe082d`。本报告累计记录各批实际范围，不代表总任务完成；不合并总 PR。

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
| [pm/PM02/README.md](../pm/PM02/README.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/C02-F11.md](../pm/PM02/workers/C02-F11.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM02/workers/C03-F02.md](../pm/PM02/workers/C03-F02.md) | 全文；仅修通用规则，领域问题见后表。 |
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
| [pm/PM02/workers/c02-f08-handle-list-nodes.md](../pm/PM02/workers/c02-f08-handle-list-nodes.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM02/workers/c02-f09-handle-create-node-314.md](../pm/PM02/workers/c02-f09-handle-create-node-314.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f13-handle-test-node-ssh.md](../pm/PM02/workers/c02-f13-handle-test-node-ssh.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM02/workers/c02-f71-list-credentials-101.md](../pm/PM02/workers/c02-f71-list-credentials-101.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f72-handle-create-credential-109.md](../pm/PM02/workers/c02-f72-handle-create-credential-109.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f73-get-credential-92.md](../pm/PM02/workers/c02-f73-get-credential-92.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f74-update-credential-122.md](../pm/PM02/workers/c02-f74-update-credential-122.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c02-f75-delete-credential-161.md](../pm/PM02/workers/c02-f75-delete-credential-161.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c03-f01-create-node-311.md](../pm/PM02/workers/c03-f01-create-node-311.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c03-f05-list-nodes.md](../pm/PM02/workers/c03-f05-list-nodes.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM02/workers/c03-f06-test-node-ssh.md](../pm/PM02/workers/c03-f06-test-node-ssh.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f01-create-credential-106.md](../pm/PM02/workers/c04-f01-create-credential-106.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f02-update-credential-117.md](../pm/PM02/workers/c04-f02-update-credential-117.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f03-delete-credential-155.md](../pm/PM02/workers/c04-f03-delete-credential-155.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f04-resolve-auth-84.md](../pm/PM02/workers/c04-f04-resolve-auth-84.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f05-mask-credential-87.md](../pm/PM02/workers/c04-f05-mask-credential-87.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f08-get-credential-89.md](../pm/PM02/workers/c04-f08-get-credential-89.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c04-f09-list-credentials-97.md](../pm/PM02/workers/c04-f09-list-credentials-97.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM02/workers/c05-f02-host-key-provider.md](../pm/PM02/workers/c05-f02-host-key-provider.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/README.md](../pm/PM03/README.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C05-F01-SSH-DIAL-184.md](../pm/PM03/workers/C05-F01-SSH-DIAL-184.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM03/workers/C05-F02-CONNECTION-POOL.md](../pm/PM03/workers/C05-F02-CONNECTION-POOL.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md](../pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md) | 全文；未修改，不冒充逐函数实现验收。 |
| [pm/PM03/workers/C05-F04-RUN.md](../pm/PM03/workers/C05-F04-RUN.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C05-F05-RUN-STREAM.md](../pm/PM03/workers/C05-F05-RUN-STREAM.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C05-F06-UPLOAD.md](../pm/PM03/workers/C05-F06-UPLOAD.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C05-F07-DOWNLOAD.md](../pm/PM03/workers/C05-F07-DOWNLOAD.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md](../pm/PM03/workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C07-F04-INSTALL-NODE-LAYOUT.md](../pm/PM03/workers/C07-F04-INSTALL-NODE-LAYOUT.md) | 全文；仅修通用规则，领域问题见后表。 |
| [pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md](../pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md) | 全文；仅修通用规则，领域问题见后表。 |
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

### 新增 owner 精确待办

路径相对各 PM 目录，行号按本次修订后文件；未改领域业务或状态。所列实现差距不是删除产品目标的理由。

| Owner | 位置 | 事实与建议 |
|---|---|---|
| PM02 | `workers/c05-f02-host-key-provider.md:14–25,47,94,110` | 仍把 changed key 自动替换成功、禁止 manual confirm 当冻结目标，并称 PM03 pool 未实现。真实 provider `host_key_provider.go:76–128`、repo `host_key.go:134–178` 仍自动替换，manager `manager.go:130–150` 已绑定；PRODUCT:252 已要求 key/地址变化经 UI 确认。owner 应区分历史实现与现行目标、删除过时目标/未接入状态，保留首次/相同/持久化/失败不变等验证；实际确认链缺口留产品任务，不反向放宽用户裁决。 |
| PM02 | `workers/c02-f71-list-credentials-101.md:3–5`、`workers/c02-f72-handle-create-credential-109.md:5`、`workers/c02-f73-get-credential-92.md:5`、`workers/c02-f74-update-credential-122.md:5`、`workers/c04-f01-create-credential-106.md:3`、`workers/c04-f05-mask-credential-87.md:3`、`workers/c04-f08-get-credential-89.md:7`、`workers/c04-f09-list-credentials-97.md:5–7` | CredentialView 的有效当前 API 目标要求 id/name/type/updated_at（API_COMMANDS:7、C02-F71 debug）；真实 `credentials/view.go:8–21` 和 List handler 只有三字段，没有 id。owner 对齐相关 task 的目标/实现缺口并保留既有三字段验证记录；本批没有把 catalog/API 的 id 目标倒改掉。 |
| PM02 | `workers/C03-F02.md:30–31,81`；`workers/c03-f06-test-node-ssh.md:17,42–57`；`workers/c03-f05-list-nodes.md:6,23–24,38–39`；`workers/c02-f08-handle-list-nodes.md:66–68` | C02-F11 PATCH、C02-F13 SSH test、C02-F08 list 已在 app/router 注入注册。删除“consumer 未实现”和已合并 PR 仍待验收/merge 的 current 说法，保留对应 leaf 原边界。C28-F01 真实 persisted reader直接用 C01-F10，不把它误列成已接通 C03-F05；C28-F02 等规划保留。 |
| PM02 | `workers/c02-f08-handle-list-nodes.md:47–48,66–68`；`workers/c02-f13-handle-test-node-ssh.md`“文档冲突”；`workers/c03-f05-list-nodes.md:78–79`；`workers/c03-f06-test-node-ssh.md:62–63` | 本次 catalog 已修 bodyless/间接假边和当前 Node list 描述；owner 删除已解决的“未来 catalog integration”旧待办，保留尚未接入的 Snapshot/筛选规划，不凭它新增 provider。 |
| PM03 | `workers/C05-F02-CONNECTION-POOL.md:5`；`workers/C05-F05-RUN-STREAM.md:45` | pool 已由 Run/RunStream 等消费，Bootstrap layout 与 state initializer 已消费 RunStream；`app/controller.go` 已接 SSH test/Kernel HTTP，不能继续以“当前没有上层 production caller”描述领域现状。任务原“本片没改上层”仍是可保留历史范围。 |
| PM03 | `workers/C05-F06-UPLOAD.md:37`；`workers/C07-F06-INITIALIZE-NODE-STATE.md:23,31,35,55` | “优先 C07-F03 Upload”与“already-uploaded agent”仍是旧 Bootstrap 输入说明。PRODUCT:190–206 已要求节点自下载且执行前校验；真实 `node_state.go:35–38,156–161` 只有 NodeID/AgentBinary 与 init命令。owner 改为节点本地已校验产物路径，区分尚缺下载/校验编排；保留通用 SFTP 与现有 init 参数，不开发或假称自下载完成。 |
| PM03 | `workers/C07-F06-INITIALIZE-NODE-STATE.md:61–62,129–131`；`workers/C07-F04-INSTALL-NODE-LAYOUT.md:3,98` | Agent unit 已是 `templates.go:77` 的无参数 ExecStart，旧“unit违反config-only”阻塞应删除；`InitNodeConfig`/C07-F06 没有 Core/API 传递与 writer 的缺口仍有效，PM03 README:113、PM01 README:105 已区分。#993/#990 已 merged，删除仍待验收/merge 的旧状态；保留 C07-F09 未闭合的真实范围。 |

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
| [PM08/README.md](../pm/PM08/README.md) | 全文；修通用 Reference/旧环境流水与完整任务入口；领域合同未改。 |
| [PM08/workers/N04-F01-test-config.md](../pm/PM08/workers/N04-F01-test-config.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n02-f10-handle-slot-list.md](../pm/PM08/workers/n02-f10-handle-slot-list.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n03-f06-slot-repo-get-pair.md](../pm/PM08/workers/n03-f06-slot-repo-get-pair.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f02-start-configured-core-1185.md](../pm/PM08/workers/n04-f02-start-configured-core-1185.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM08/workers/n04-f03-stop-active.md](../pm/PM08/workers/n04-f03-stop-active.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f04-restart-active.md](../pm/PM08/workers/n04-f04-restart-active.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f05-get-runtime-status.md](../pm/PM08/workers/n04-f05-get-runtime-status.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n04-f06-query-stats.md](../pm/PM08/workers/n04-f06-query-stats.md) | 全文；修通用指令；旧 N05-F04 依赖状态交 PM08-A。 |
| [PM08/workers/n04-f08-remove-vless-user-1199.md](../pm/PM08/workers/n04-f08-remove-vless-user-1199.md) | 全文；修通用指令；已接入消费者旧状态交 PM08-B。 |
| [PM08/workers/n04-f10-get-xray-boot-id.md](../pm/PM08/workers/n04-f10-get-xray-boot-id.md) | 全文；未改；formatter/provider 分工旧描述交 PM08-A。 |
| [PM08/workers/n04-f10-production-provider.md](../pm/PM08/workers/n04-f10-production-provider.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM08/workers/n04-f11-read-recent-logs.md](../pm/PM08/workers/n04-f11-read-recent-logs.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n07-f01-get-slots.md](../pm/PM08/workers/n07-f01-get-slots.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n07-f03-check-candidate-config-1173.md](../pm/PM08/workers/n07-f03-check-candidate-config-1173.md) | 全文；修 Reference/通用指令；后继检查已存在交 PM08-B。 |
| [PM08/workers/n08-f01-inspect-bundle.md](../pm/PM08/workers/n08-f01-inspect-bundle.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n08-f02-validate-bundle-target.md](../pm/PM08/workers/n08-f02-validate-bundle-target.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM08/workers/n08-f03-extract-bundle.md](../pm/PM08/workers/n08-f03-extract-bundle.md) | 全文；修通用指令；旧唯一上层交 PM08-C，保留文件/清理验证。 |
| [PM08/workers/n08-f04-apply-policy-document.md](../pm/PM08/workers/n08-f04-apply-policy-document.md) | 全文；修通用指令；旧上层描述交 PM08-C，保留完整策略验证。 |
| [PM08/workers/n08-f05-check-bundle-config-1175.md](../pm/PM08/workers/n08-f05-check-bundle-config-1175.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM08/workers/running-state-1182.md](../pm/PM08/workers/running-state-1182.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM10/README.md](../pm/PM10/README.md) | 全文；修旧 Role 流水及完整任务入口；两层额度目标未改。 |
| [PM10/workers/n03-f10-counter-get.md](../pm/PM10/workers/n03-f10-counter-get.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM10/workers/n03-f12-counter-add-delta.md](../pm/PM10/workers/n03-f12-counter-add-delta.md) | 全文；修通用指令；旧参数/raw/cycle 合同交 PM10-A。 |
| [PM10/workers/n03-f12-n05-f04-atomic-raw-boot.md](../pm/PM10/workers/n03-f12-n05-f04-atomic-raw-boot.md) | 全文；修通用指令；已解决 current 缺口与 cycle 参数交 PM10-A。 |
| [PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md](../pm/PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md) | 全文；修通用指令；有效接口、规划与独有验证保留。 |
| [PM10/workers/n03-f23-n03-f24-current-traffic-policy.md](../pm/PM10/workers/n03-f23-n03-f24-current-traffic-policy.md) | 全文；修通用指令；mode-only/current migration/consumer 旧状态交 PM10-B。 |
| [PM10/workers/n03-f23-n03-f24-full-collection-policy.md](../pm/PM10/workers/n03-f23-n03-f24-full-collection-policy.md) | 全文；修旧 Role/失效入口；已具备 identity 与编译映射交 PM10-C。 |
| [PM10/workers/n05-f02-parse-xray-stat-name.md](../pm/PM10/workers/n05-f02-parse-xray-stat-name.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM10/workers/n05-f03-compute-delta.md](../pm/PM10/workers/n05-f03-compute-delta.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |
| [PM10/workers/n05-f04-apply-counter-delta.md](../pm/PM10/workers/n05-f04-apply-counter-delta.md) | 全文；修 Reference/通用指令；旧签名/写回边界交 PM10-A。 |
| [PM10/workers/n05-f05-compute-node-usage.md](../pm/PM10/workers/n05-f05-compute-node-usage.md) | 全文；未改领域语义；bool/两模式旧说明交 PM10-A。 |
| [PM10/workers/n06-f06-disable-vless-client-1203.md](../pm/PM10/workers/n06-f06-disable-vless-client-1203.md) | 全文；修通用指令/文档责任；旧 compiler 身份说明及已清 catalog 待办交 PM10-C。 |
| [PM16/README.md](../pm/PM16/README.md) | 全文；修通用 Reference措辞与完整任务入口；领域语义未改。 |
| [PM16/WEB.md](../pm/PM16/WEB.md) | 全文；未改；生产仅 Dashboard 旧说明交 PM16-A。 |
| [PM16/workers/c29-f02-nodes-page.md](../pm/PM16/workers/c29-f02-nodes-page.md) | 全文；修通用指令；merge-ready 旧状态交 PM16-B。 |
| [PM16/workers/c29-f13-system-page.md](../pm/PM16/workers/c29-f13-system-page.md) | 全文；修通用指令；未合并旧状态交 PM16-B。 |
| [PM16/workers/c29-f17-tasks-page.md](../pm/PM16/workers/c29-f17-tasks-page.md) | 全文；修启动/model通用指令；九字段任务与 opaque payload 保留。 |
| [PM16/workers/dashboard-rest-consumer-629.md](../pm/PM16/workers/dashboard-rest-consumer-629.md) | 全文；未改；生产唯一请求旧说明交 PM16-A，原 Dashboard 证明保留。 |
| [PM16/workers/web-production-artifact-656.md](../pm/PM16/workers/web-production-artifact-656.md) | 全文；未修改；保留有效接口、规划及独有验证，不等于全部代码验收。 |

### 新增 owner 精确待办

下列位置为末批修改后的相应 PM 相对路径；领域业务/状态不在 Reviewer 修改权限，交 Supervisor 协调对应 owner。旧合同应直接整理，保留有效规划和独有验证，不搬到新快照。

| 项目/Owner | 精确位置 | 证据与所需修订 |
|---|---|---|
| PM08-A | `workers/n04-f10-get-xray-boot-id.md:9`；`workers/n04-f06-query-stats.md` Lifecycle closeout 的 N05-F04 等待句 | `xray/get_xray_boot_id_provider.go:12–34` 已从 systemctl MainPID、/proc stat 读取并调用 formatter；N05-F01 只传 context，不自行发现进程。`traffic/counter_service.go:21`/`state/counters/repository.go:166` 已闭合独立 cycle/raw/boot，#814 已 merge。删除已解决 provider 缺口，保留 N05-F01 未实现与原 formatter/QueryStats 验证。 |
| PM08-B | `workers/n04-f08-remove-vless-user-1199.md` Interface、Implementation、PM acceptance 的 no production consumer；`workers/n07-f03-check-candidate-config-1173.md:22` | `quota/disable_vless_client.go:22–33` 真实循环调用 N04-F08（#1205），catalog/README 已正确；`deploy/check_bundle_config.go:16–22` 已调用 N07-F03（#1176）。区分原 leaf 没改上层与现行上层已存在；资格、Agent/完整 Apply 仍缺，不承诺存量连接立即断开。 |
| PM08-C | `workers/n08-f03-extract-bundle.md` Canonical behavior/Ready handoff/Lifecycle 的 sole N02-F09；`workers/n08-f04-apply-policy-document.md:51,64` | PRODUCT 单配置应用与 catalog 已是 N02-F09→N08-F06→Extract/Policy。代码目前只有可调用 leaf，没有 ApplyBundle 编排；应写有效规划 N08-F06 是直接上层，不能声称已接入。保留旧 N02-F09-shaped harness 的独有验证，区分测试 helper 与产品 caller。 |
| PM10-A | `workers/n03-f12-counter-add-delta.md:5–31`；`workers/n05-f04-apply-counter-delta.md` 输入/调用与 raw 排除段；`workers/n03-f12-n05-f04-atomic-raw-boot.md:7–11`；`workers/n05-f05-compute-node-usage.md:3–5` | 当前 repo/service 已接 scope、directional delta、独立 cycleDelta、rawUplink/rawDownlink、bootID；同一 UPSERT 累计并替换 baseline。`traffic/node_usage.go:5–40` alias string-backed 三模式 MAX/SUM/outbound-only，非 bool 两模式。以现行独立 cycle 合同取代错误说明，保留原固定版本验证；不删除 SUM compatibility alias，不把 pure leaf 当采集/账本链完成。 |
| PM10-B | `workers/n03-f23-n03-f24-current-traffic-policy.md:7,25`、Implementation current、Residual handoff；`workers/n03-f23-n03-f24-full-collection-policy.md` 旧下游 build-failure交接 | `contracts/trafficpolicy/trafficpolicy.go:16–35` 已是四字段完整 typed 文档；`state/trafficpolicy/repository.go:75–167` 完整单行替换/读取，mode-only 方法仅兼容委托；`state/core/migrate.go:80–82` 已组合 traffic/slots，`deploy/apply_policy.go:24–37` 已真实消费。#821/#824/#1184 证据区分原失败与已修断言，删除尚待接通的假缺口；N05-F01及资格/全局B目标保留。 |
| PM10-C | `workers/n03-f23-n03-f24-full-collection-policy.md` 末尾等待 PM04/compiled maps；`workers/n06-f06-disable-vless-client-1203.md:21,50` | PM04 `clients/types.go:9–18`/`list_node_clients.go:55–78` 已给稳定统计身份。PM06 `compiler/inbounds.go:26–55,84–118,178,317–318` 用显式 XrayUserStatIdentity 覆盖 Core email，返回同次 ClientIdentities/InboundBindings；`drafts/preview.go:106–132` 已消费编译输入，不能再写只输出 display ClientIR.Email。Node已应用映射/资格/N06-F05/Agent仍未闭合，不能据编译输出造成功。N04-F08 catalog/README已接N06-F06，删除重复交接，仅PM08 task残留由PM08-B处理。 |
| PM16-A | `WEB.md:52–58,70–77`；`workers/dashboard-rest-consumer-629.md:3` | `restApiClient.ts:267–364` 有 summary/nodes/kernels/tasks 四条 GET，页面/hooks/ApiProvider 与 router/app 均接通。删除“唯一 Dashboard/其余全部 unavailable”；保留 rich listTasks/getTask/watchTask 在 `restApiClient.ts:373–382` 仍 unavailable 与无stream边界，通用 TaskRecord 列表不等于 rich Task。 |
| PM16-B | `workers/c29-f02-nodes-page.md:3` 与 merge-ready 标题；`workers/c29-f13-system-page.md:56` | fresh #1009 merge `c5b0afe9`、#1095 merge `a96f911e`；实际 Node/System 页面及 REST/provider 存在。owner 清理已合并却待merge状态，保留旧测试/浏览器scope；catalog中的新增/SSH/Bootstrap和系统写操作目标未被当前只读实现替代。 |

### 末批其他阅读与限制

- 唯一启动链、三份 Reviewer current 与 PM09 领域报告全文；DELIVERY 已有完整阅读，本次定向复核 assigned cwd/文档责任；GITHUB 全文重核；ZCODE_COLLABORATION 本次只读职责/准入相关段。archive 索引目标无新的裁决冲突，未默认展开历史。PM09/04/13 修订仅按上述问题读取相关 diff/正文，不重复计入113份。
- 本次代码全文：`internal/node/traffic/node_usage.go`、`traffic/counter_service.go`、`quota/disable_vless_client.go`、`deploy/check_bundle_config.go`、`deploy/apply_policy.go`、`xray/get_xray_boot_id_provider.go`；`web/src/pages/{DashboardPage,NodesPage,SystemPage}.tsx`、`web/src/hooks/useApiData.ts`、`web/src/api/context.tsx`、`web/src/App.tsx`。
- 代码局部：`internal/node/state/counters/repository.go:90–215`、`state/trafficpolicy/repository.go:1–185`、`state/core/migrate.go:1–110`、`deploy/extract_bundle.go:95–178`；`internal/contracts/trafficpolicy/trafficpolicy.go:1–45`；`internal/controller/clients/types.go`、`clients/list_node_clients.go:1–115`、`drafts/preview.go:95–143` 与身份符号定位；`internal/xraymodel/compiler/inbounds.go:1–165,170–182,305–321`；`web/src/api/restApiClient.ts:260–395` 和路由常量；Controller router:50–82、app/controller:85–126、command:62–83。未读其余函数体/测试或声称整包审计。
- PRODUCT 定向读中心保存、两层限制、raw reset、三种计量；API_COMMANDS 定向读相应 Node/Dashboard/Kernel/Task 路由；catalog 全段读 N04-F08/F10、N03-F12/F23/F24、N05-F04/F05、N08-F03/F04/F06、C29-F01/F02/F13/F17，随后核对相关 C02 反向字段。其余 catalog/全部 API 不计全文。
- GitHub fresh 查询 #1009/#1095/#1205/#814/#821/#824/#1176/#754 均已 merged，仅作已读代码/正文的交付旁证；无产品测试、浏览器测试、外部 Reference 新研究或保全资源操作。

## 第二部分未读范围

原113份 README/task/WEB 逐文件清单已全部全文读取，没有剩余文件。这个分母不包括 PM00/01/05/17 已另交付范围、PM06/07其他领域任务、后续新增文件、全部源码/测试、全部 catalog 或历史索引目标；未读代码范围如上，不据此宣称全产品文档或端到端验收完成。PM02/03与本批PM08/10/16领域问题仍待owner，本总任务保持进行。

## 验证与交接

前次 `3f2848f7` 文档验证：14个允许文件；534个 Function 中7行指定字段与完整合同一致；新增2条真实调用边、删除1条 Kernel GET DecodeJSON 假边，相关 Calls/Caller/edge 三方正反向一致；其他函数字段、ownership/points 和调用边不变。91个本地链接（含20个锚点）、允许路径与 `git diff --check` 通过；不运行产品测试，不宣称端到端验收。校验计数与 commit 回执见 #1303。

本次 `bcd37000` 后续批验证：23个允许文档；534个 Function 中8行指定字段同步完整合同与 CSV，精确删除5条假边，相关 Calls/Caller/edge 正反向一致，其余字段、ownership/points 与调用边不变。检查本次修改文件及56份全文范围的265个本地链接（含44个锚点）、逐文件清单、40份未读范围、允许路径与 `git diff --check` 均通过。内容结论另由上方实际正文/代码证据支撑，链接通过不代表实现完成；未运行产品测试。

末批 `ef993714` 后验证：30个允许文档；534个 Function 中仅7行指定字段同步完整合同/CSV，精确新增4条 Web 消费边，没有删除边；相关 Calls/Caller/edge 正反向及 ownership 一致，其他所有字段与既有调用边保持。40份全文清单的基线2386行、累计113份清单及 README 本地任务入口逐项核对；修改文件与本批40份范围内340个本地链接（含58个锚点）、PM09仅指定环境段变更、允许路径与 `git diff --check` 通过。逐项 diff 自审确认仅通用指令/目录及获授权 catalog/current 修订；产品目标、独有验证和有效规划保留。计数与链接用于验证文档结构，内容结论由实际全文和上述代码证据支撑；没有运行产品测试。

REVIEW_PROGRESS 与前批 Reviewer 报告已引用本文件。全局 archive/README 已由 Supervisor 的 `bcd37000` 增加本报告入口；本次新覆盖数量由 Supervisor 更新高层索引/STATUS，USER_REQUIREMENTS/STATUS/全局索引未改。保留原总分支/PR，由 Supervisor 决定总 PR 后续；不操作旧 stack/保全 refs、不创建其他 Role 或任务。

Zcode: none（本批是跨域文档集成，没有交付新 Function 或触发领域 Reserve 的产品实现；现有用户授权禁止额外投递，所发现领域问题交原 owner，不制造独立任务）。
