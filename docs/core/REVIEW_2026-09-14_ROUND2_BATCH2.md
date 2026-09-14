# 第二轮跨域文档复核续批：catalog 与 PM02/03/04/09/11–15

沿用 [#1303](https://github.com/wcyws/xui/issues/1303)、`codex/docs-repair-1303`、[PR #1304](https://github.com/wcyws/xui/pull/1304)。首批读取/修改基线 `a236c4e3a01f14e28bbf57dd28daab9e1fede2bd`，fresh `origin/main` 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。只集成获授权文档；前批 [#1307 报告](REVIEW_2026-09-14_ROUND2.md) 的阅读范围与本批分别记录。续读 PM02/03/04 的基线为 `bcd370002511bcb158cc5c17c40f4d0aaff57266`，包含前次 `3f2848f7` 与 Supervisor 索引更新。本报告累计记录各批实际范围，不代表总任务完成；不合并总 PR。

## 已修订及依据

1. **C00-F01**：完整合同和 ownership CSV 同步为实际 database、HTTP/HTTPS、SecretCodec 来源配置，返回 `ControllerConfig,error`，删除不存在的 SSH timeout/polling interval/workdir 字段说明及“缺少字段都用默认值”的误导。`internal/controller/app/config.go:82` 的读取、默认值、JSON/env 覆盖与校验，和 [冻结 wire](../pm/PM00/workers/controller-runnable-config-startup-contract-640.md#frozen-configuration-wire)一致：启用 transport 的 bind 必填，至少一个 transport 启用；密钥内容与 TLS 文件校验由后续 preflight 完成。配置字段完整列表引用唯一任务，不另建一份字段表。
2. **C06-F02**：完整合同/CSV 的 Output 改为 `error`；`internal/controller/tasks/registry.go:37` 对重复 kind 返回 `controller.task_handler_already_registered` 并保留原 handler。保留启动 caller 必须处理失败的原目标，不把 leaf 实现冒充完整启动编排。
3. **C02-F76**：`httpapi/router.go:71` 已注册 Task List，`httpapi/tasks/handler.go:114` 的成功/失败都走 C02-F03 `WriteAPIResultContext`。增加 `C02-F01 → C02-F76`、`C02-F76 → C02-F03`，同步完整合同/CSV 的 Calls 与 Caller。原 C29-F17、C28-F04 等消费边保留；API_COMMANDS 的 Task List 目标无需改写。
4. **C02-F50**：本批全文读 Kernel List task 和真实 HTTP handler 后，确认该 GET 只读 path/context，没有 DecodeJSON；删除 `C02-F50 → C02-F02`，同步 CSV、完整合同及 DecodeJSON 反向 caller。保留 C25-F04 和 C02-F03 真边。`app/controller.go:117` 与 `router.go:73` 证明实际装配；不是仅据 PR merged 判定。
5. **Xboard 报告**：全文读后删除中心持久配置、离线策略、迟报归属、Relay 计量与旧 Slot 的过期提问，引用 [PRODUCT 的两层流量](PRODUCT.md#两层流量与限制)、[中心保存与节点应用](PRODUCT.md#中心保存与节点应用)及 P0。保留固定 commit、外部源码链接、静态链路发现、采用/拒绝理由和研究限制。本批未重新 clone 或开展 Xboard 源码研究，不声称现行产品目标已实现。
6. **通用文档规则**：PM09 三份 task 的“已有 PM 结论所以免读 Reference”改为 canonical 先实际阅读规则，原固定版本和领域结论保留。PM09 三份 task 的独立 worktree/root/禁止 assigned `/work/xui` 等旧启动限定，及 PM09/PM13 的重复或缺索引启动顺序，改为唯一入口、DELIVERY/GITHUB、PM 路由引用；未改领域接口、验证或实现状态。PM06 报告只将账号/home/provider 流水改为中性环境核验一句。
7. **前批报告收敛**：实际读取 PM00 两份已修任务、PM07 README 后续/状态段与 Bundle task，确认前批 PM00/PM07 待办已清；从 Reviewer 旧待办表删除，留下 PM09 未决。#1314 的 merge 是 `7a6bf1ec`，PM07 修订已在本分支；不重写这两个 owner 的领域成果。

## 本批阅读范围

第二部分目标目录共113份 Markdown（README、workers，另含 PM16/WEB）；首批全文17份，本次续读56份（PM02 34、PM03 11、PM04 11；读取基线共2300行），累计全文73份，剩余40份未读。全文指逐行读正文，不代表相应领域全代码或实现验收。目录枚举只用于生成下方未读清单；PM04 本次已逐份重读原文，未以其前轮完成声明替代阅读。

### 首批全文：第二部分逐文件

| 文件 | 本批结论 |
|---|---|
| [pm/PM09/README.md](../pm/PM09/README.md) | 全文；未修改，领域冲突交 PM09。 |
| [pm/PM09/workers/c01-f35-f36-snapshot-repository.md](../pm/PM09/workers/c01-f35-f36-snapshot-repository.md) | 全文；已修通用规则/待 owner 领域问题详见上下文。 |
| [pm/PM09/workers/c28-f01-persisted-summary-reader.md](../pm/PM09/workers/c28-f01-persisted-summary-reader.md) | 全文；已修通用规则/待 owner 领域问题详见上下文。 |
| [pm/PM09/workers/c28-f04-recent-tasks.md](../pm/PM09/workers/c28-f04-recent-tasks.md) | 全文；已修通用规则/待 owner 领域问题详见上下文。 |
| [pm/PM09/workers/dashboard-summary-read-contract-625.md](../pm/PM09/workers/dashboard-summary-read-contract-625.md) | 全文；未修改，领域冲突交 PM09。 |
| [pm/PM09/workers/n10-f03-collect-slot-snapshot.md](../pm/PM09/workers/n10-f03-collect-slot-snapshot.md) | 全文；已修通用规则/待 owner 领域问题详见上下文。 |
| [pm/PM09/workers/n10-f03-v5-consumer-assertion.md](../pm/PM09/workers/n10-f03-v5-consumer-assertion.md) | 全文；已修通用规则/待 owner 领域问题详见上下文。 |
| [pm/PM11/README.md](../pm/PM11/README.md) | 全文；通用规则无需改；领域范围见下方边界。 |
| [pm/PM12/README.md](../pm/PM12/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM12/workers/N09-F06.md](../pm/PM12/workers/N09-F06.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM13/README.md](../pm/PM13/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM13/workers/C02-F50.md](../pm/PM13/workers/C02-F50.md) | 全文；仅修通用启动顺序；真实 handler 的 catalog 假边另修。 |
| [pm/PM13/workers/C25-F04.md](../pm/PM13/workers/C25-F04.md) | 全文；未修改，旧 consumer 状态交 PM13。 |
| [pm/PM13/workers/c25-f01-get-system-info.md](../pm/PM13/workers/c25-f01-get-system-info.md) | 全文；未修改，保留既有实现与验证说明。 |
| [pm/PM14/README.md](../pm/PM14/README.md) | 首批全文；本次追加授权修正本地任务入口与 leaf/整链边界。 |
| [pm/PM14/workers/C27-F01.md](../pm/PM14/workers/C27-F01.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM15/README.md](../pm/PM15/README.md) | 全文；通用规则无需改；领域范围见下方边界。 |

### 首批其他全文、局部与未读

- 启动/current 全文：`docs/README.md`、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive/README 索引、routes/REVIEWER、routes/PM_INDEX、DELIVERY、GITHUB、ZCODE_COLLABORATION、REVIEW_PROGRESS、前批 ROUND2 报告。索引里的历史目标未默认展开。
- 第一部分/已修问题全文：PM00 `DOCUMENT_REVIEW_1310.md`、`workers/controller-runnable-config-startup-contract-640.md`、`workers/C01-F29.md`、`workers/c00-f03-nodes-composition-140.md`；PM06 `DOCUMENT_REPAIR_1303.md`；PM07 `DOCUMENT_REVIEW_1303.md`、`workers/bundle-single-config-1171.md`；Xboard 报告含固定源码链接定义。
- 产品/领域局部：PRODUCT 的运行、P0、中心保存、两层流量、重置、Core/Agent/readiness 相关段；PM07 README 88–145 的 Reference、后续依赖、状态与任务入口。PM00/01/05/17 其余已交付范围未重做；PM06/07其余领域 task 未纳入第二部分。
- 代码全文：`internal/controller/app/config.go`、`internal/controller/tasks/registry.go`、`internal/controller/httpapi/router.go`、`internal/controller/dashboard/persisted_summary_reader.go`、`internal/controller/telemetry/snapshot.go`、`internal/node/metrics/slot_snapshot.go`、`internal/controller/app/start_controller.go`、`internal/controller/httpapi/systemops/handler.go`、`internal/node/cert/reload_xray_after_renew.go`、`internal/controller/backup/backup.go`。
- 代码局部：`cmd/xpanel-controller/main.go:35–100`、`app/controller.go:80–129` 的真实 reader/service/transport 装配；`httpapi/tasks/handler.go:108–147` 的 Task List；`httpapi/common/response.go:1–95` 的公共 writer；`app/migrations.go` 只定位 Snapshot 注册。其余源码与产品测试未全文读取、未运行。
- Catalog 局部完整 Function 段：C00-F01、C02-F01/F02/F03/F50/F76、C06-F02、C25-F04、N09-F06、C27-F01；对应 CSV/edge 定向核对。API_COMMANDS 只读有关 Task/Draft/Kernel HTTP 与 Node command 目标段，其余 catalog 不计全文。前批 Draft 装配、Task/Dashboard 修订本批仅确认相关内容仍在，没有重做其整条验收。
- GitHub 只用 live metadata 辅助：#1314、#1093、#1153、#1184、#1115 已合并，以及 #1304 仍指向本分支；不把 PR 状态当内容审核。

## 交给 owner 的精确后续

行号对应本批最终文档；跨域代码只用于证明已存在接口，不授权改变领域产品行为。

| Owner | 位置 | 已核实事实与建议 |
|---|---|---|
| PM09 | `README.md:151,171,188–199`；`workers/dashboard-summary-read-contract-625.md:9` | `telemetry/snapshot.go` 已定义 offline 与三字段 schema，`persisted_summary_reader.go:46–124` 已按真实 snapshot/freshness 聚合；`main.go:65–85` 注入真实 reader 而 scheduler 为 nil。删除“read model 须实现”“offline 是 future input”，把 polling 初始化状态与独立 persisted reader 的可信性分开。`start_controller.go:41–48` 只记录 scheduler 缺失/失败，没有将 reader 强制 unavailable；不得通过倒改产品 readiness 目标消除文档冲突。 |
| PM09 | `workers/c01-f35-f36-snapshot-repository.md:19,33`；`workers/c28-f01-persisted-summary-reader.md:28` | 后续 read model/production gate 已存在：command 构造同库 Node/Snapshot repositories，BuildController 注入 reader，app migration 注册 Snapshot definitions。保留任务原 leaf 范围和验证，修正仍作 current 的未来装配描述；polling/collection/parser 仍是另一个缺口。 |
| PM09 | `workers/c28-f04-recent-tasks.md:2,13–14` | Task List 的真实 C02-F76 已通过 BuildRouter/TaskListReader 消费 C28-F04；#1115 已合并 `2c571dd7`。修正当前 Ready 待验收和模糊 future HTTP 描述；保留 opaque Task、排序、原始错误和独有测试证据。 |
| PM09 | `workers/n10-f03-collect-slot-snapshot.md:5–13,29–40`；`workers/n10-f03-v5-consumer-assertion.md:7–14` | current `metrics/slot_snapshot.go:6–29` 只有 RunningConfigProvider/GetRunningConfig 与 RunningConfigSnapshotCollector；#1184 已合并。删除被替代的 SlotPair/GetSlots 目标与重复执行段，保留 #807/#828 固定提交及迁移断言修正的独有历史验证，不用 Closed banner 代替清理；不得删尚有效的其他 state/raw baseline/失败恢复合同。 |
| PM13 | `workers/C25-F04.md:7,54–55` | C02-F50 handler、router 与 production KernelListReader injection 都存在，#1093 合并 `09059a74`。删除 C02-F50 尚未实现说法；保留旧测试结果和 UI/安装/Task 等有效范围边界。README 本地任务入口已由本次追加授权修正。 |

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
| [pm/PM04/workers/C02-F27.md](../pm/PM04/workers/C02-F27.md) | 全文；未修改；末尾已解决 catalog 旧待办交 PM04。 |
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
| PM04 | `workers/C02-F27.md:38` | 末尾仍说 C02-F27→C02-F02 调用边不符；README 已记录前轮修正，current CSV/edge 已无此边。owner 删除已解决旧待办，保留 bodyless GET 与错误链证据。其余10份任务/README正文已重读，显式 GetTx/ListBindingsByNodeTx 与真实 PM17 consumer 局部代码一致；未宣称全域实现审计。 |

C07-F02 catalog 的磁盘/内存/端口目标与当前五命令探测范围不同；本批只定位代码入口，未把这些规划删掉，也未把 arm/386 的探测识别误作产品发布支持。P0 双架构与下载前拒绝其他架构仍以 PRODUCT 为准。

## 第二部分未读逐文件清单

以下40份均为**本轮续批未读**；前轮扫描/完成报告不作全文证据。下批补 PM08/10/16，原总任务尚未完成。

- `docs/pm/PM08/README.md`
- `docs/pm/PM08/workers/N04-F01-test-config.md`
- `docs/pm/PM08/workers/n02-f10-handle-slot-list.md`
- `docs/pm/PM08/workers/n03-f06-slot-repo-get-pair.md`
- `docs/pm/PM08/workers/n04-f02-start-configured-core-1185.md`
- `docs/pm/PM08/workers/n04-f03-stop-active.md`
- `docs/pm/PM08/workers/n04-f04-restart-active.md`
- `docs/pm/PM08/workers/n04-f05-get-runtime-status.md`
- `docs/pm/PM08/workers/n04-f06-query-stats.md`
- `docs/pm/PM08/workers/n04-f08-remove-vless-user-1199.md`
- `docs/pm/PM08/workers/n04-f10-get-xray-boot-id.md`
- `docs/pm/PM08/workers/n04-f10-production-provider.md`
- `docs/pm/PM08/workers/n04-f11-read-recent-logs.md`
- `docs/pm/PM08/workers/n07-f01-get-slots.md`
- `docs/pm/PM08/workers/n07-f03-check-candidate-config-1173.md`
- `docs/pm/PM08/workers/n08-f01-inspect-bundle.md`
- `docs/pm/PM08/workers/n08-f02-validate-bundle-target.md`
- `docs/pm/PM08/workers/n08-f03-extract-bundle.md`
- `docs/pm/PM08/workers/n08-f04-apply-policy-document.md`
- `docs/pm/PM08/workers/n08-f05-check-bundle-config-1175.md`
- `docs/pm/PM08/workers/running-state-1182.md`
- `docs/pm/PM10/README.md`
- `docs/pm/PM10/workers/n03-f10-counter-get.md`
- `docs/pm/PM10/workers/n03-f12-counter-add-delta.md`
- `docs/pm/PM10/workers/n03-f12-n05-f04-atomic-raw-boot.md`
- `docs/pm/PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md`
- `docs/pm/PM10/workers/n03-f23-n03-f24-current-traffic-policy.md`
- `docs/pm/PM10/workers/n03-f23-n03-f24-full-collection-policy.md`
- `docs/pm/PM10/workers/n05-f02-parse-xray-stat-name.md`
- `docs/pm/PM10/workers/n05-f03-compute-delta.md`
- `docs/pm/PM10/workers/n05-f04-apply-counter-delta.md`
- `docs/pm/PM10/workers/n05-f05-compute-node-usage.md`
- `docs/pm/PM10/workers/n06-f06-disable-vless-client-1203.md`
- `docs/pm/PM16/README.md`
- `docs/pm/PM16/WEB.md`
- `docs/pm/PM16/workers/c29-f02-nodes-page.md`
- `docs/pm/PM16/workers/c29-f13-system-page.md`
- `docs/pm/PM16/workers/c29-f17-tasks-page.md`
- `docs/pm/PM16/workers/dashboard-rest-consumer-629.md`
- `docs/pm/PM16/workers/web-production-artifact-656.md`

## 验证与交接

前次 `3f2848f7` 文档验证：14个允许文件；534个 Function 中7行指定字段与完整合同一致；新增2条真实调用边、删除1条 Kernel GET DecodeJSON 假边，相关 Calls/Caller/edge 三方正反向一致；其他函数字段、ownership/points 和调用边不变。91个本地链接（含20个锚点）、允许路径与 `git diff --check` 通过；不运行产品测试，不宣称端到端验收。校验计数与 commit 回执见 #1303。

本次 `bcd37000` 后续批验证：23个允许文档；534个 Function 中8行指定字段同步完整合同与 CSV，精确删除5条假边，相关 Calls/Caller/edge 正反向一致，其余字段、ownership/points 与调用边不变。检查本次修改文件及56份全文范围的265个本地链接（含44个锚点）、逐文件清单、40份未读范围、允许路径与 `git diff --check` 均通过。内容结论另由上方实际正文/代码证据支撑，链接通过不代表实现完成；未运行产品测试。

REVIEW_PROGRESS 与前批 Reviewer 报告已引用本文件。全局 archive/README 已由 Supervisor 的 `bcd37000` 增加本报告入口；本次新覆盖数量由 Supervisor 更新高层索引/STATUS，USER_REQUIREMENTS/STATUS/全局索引未改。保留原总分支/PR，由 Supervisor 决定总 PR 后续；不操作旧 stack/保全 refs、不创建其他 Role 或任务。

Zcode: none（本批是跨域文档集成，没有交付新 Function 或触发领域 Reserve 的产品实现；现有用户授权禁止额外投递，所发现领域问题交原 owner，不制造独立任务）。
