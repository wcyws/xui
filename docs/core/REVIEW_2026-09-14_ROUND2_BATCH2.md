# 第二轮跨域文档复核续批：catalog 与 PM09/11–15

沿用 [#1303](https://github.com/wcyws/xui/issues/1303)、`codex/docs-repair-1303`、[PR #1304](https://github.com/wcyws/xui/pull/1304)。本批读取/修改基线 `a236c4e3a01f14e28bbf57dd28daab9e1fede2bd`，fresh `origin/main` 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。只集成获授权文档；前批 [#1307 报告](REVIEW_2026-09-14_ROUND2.md) 的阅读范围与本批分别记录。本批不合并总 PR。

## 已修订及依据

1. **C00-F01**：完整合同和 ownership CSV 同步为实际 database、HTTP/HTTPS、SecretCodec 来源配置，返回 `ControllerConfig,error`，删除不存在的 SSH timeout/polling interval/workdir 字段说明及“缺少字段都用默认值”的误导。`internal/controller/app/config.go:82` 的读取、默认值、JSON/env 覆盖与校验，和 [冻结 wire](../pm/PM00/workers/controller-runnable-config-startup-contract-640.md#frozen-configuration-wire)一致：启用 transport 的 bind 必填，至少一个 transport 启用；密钥内容与 TLS 文件校验由后续 preflight 完成。配置字段完整列表引用唯一任务，不另建一份字段表。
2. **C06-F02**：完整合同/CSV 的 Output 改为 `error`；`internal/controller/tasks/registry.go:37` 对重复 kind 返回 `controller.task_handler_already_registered` 并保留原 handler。保留启动 caller 必须处理失败的原目标，不把 leaf 实现冒充完整启动编排。
3. **C02-F76**：`httpapi/router.go:71` 已注册 Task List，`httpapi/tasks/handler.go:114` 的成功/失败都走 C02-F03 `WriteAPIResultContext`。增加 `C02-F01 → C02-F76`、`C02-F76 → C02-F03`，同步完整合同/CSV 的 Calls 与 Caller。原 C29-F17、C28-F04 等消费边保留；API_COMMANDS 的 Task List 目标无需改写。
4. **C02-F50**：本批全文读 Kernel List task 和真实 HTTP handler 后，确认该 GET 只读 path/context，没有 DecodeJSON；删除 `C02-F50 → C02-F02`，同步 CSV、完整合同及 DecodeJSON 反向 caller。保留 C25-F04 和 C02-F03 真边。`app/controller.go:117` 与 `router.go:73` 证明实际装配；不是仅据 PR merged 判定。
5. **Xboard 报告**：全文读后删除中心持久配置、离线策略、迟报归属、Relay 计量与旧 Slot 的过期提问，引用 [PRODUCT 的两层流量](PRODUCT.md#两层流量与限制)、[中心保存与节点应用](PRODUCT.md#中心保存与节点应用)及 P0。保留固定 commit、外部源码链接、静态链路发现、采用/拒绝理由和研究限制。本批未重新 clone 或开展 Xboard 源码研究，不声称现行产品目标已实现。
6. **通用文档规则**：PM09 三份 task 的“已有 PM 结论所以免读 Reference”改为 canonical 先实际阅读规则，原固定版本和领域结论保留。PM09 三份 task 的独立 worktree/root/禁止 assigned `/work/xui` 等旧启动限定，及 PM09/PM13 的重复或缺索引启动顺序，改为唯一入口、DELIVERY/GITHUB、PM 路由引用；未改领域接口、验证或实现状态。PM06 报告只将账号/home/provider 流水改为中性环境核验一句。
7. **前批报告收敛**：实际读取 PM00 两份已修任务、PM07 README 后续/状态段与 Bundle task，确认前批 PM00/PM07 待办已清；从 Reviewer 旧待办表删除，留下 PM09 未决。#1314 的 merge 是 `7a6bf1ec`，PM07 修订已在本分支；不重写这两个 owner 的领域成果。

## 本批阅读范围

第二部分目标目录共113份 Markdown（README、workers，另含 PM16/WEB）；本批全文17份，剩余96份未读。全文指逐行读正文，不代表相应领域全代码或实现验收。目录枚举只用于生成下方未读清单；PM04 前轮证据不计为本批全文。

### 全文：第二部分逐文件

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
| [pm/PM12/README.md](../pm/PM12/README.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM12/workers/N09-F06.md](../pm/PM12/workers/N09-F06.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM13/README.md](../pm/PM13/README.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM13/workers/C02-F50.md](../pm/PM13/workers/C02-F50.md) | 全文；仅修通用启动顺序；真实 handler 的 catalog 假边另修。 |
| [pm/PM13/workers/C25-F04.md](../pm/PM13/workers/C25-F04.md) | 全文；未修改，旧 consumer 状态交 PM13。 |
| [pm/PM13/workers/c25-f01-get-system-info.md](../pm/PM13/workers/c25-f01-get-system-info.md) | 全文；未修改，保留既有实现与验证说明。 |
| [pm/PM14/README.md](../pm/PM14/README.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM14/workers/C27-F01.md](../pm/PM14/workers/C27-F01.md) | 全文；保留有效接口与验证，待 owner 问题见下表。 |
| [pm/PM15/README.md](../pm/PM15/README.md) | 全文；通用规则无需改；领域范围见下方边界。 |

### 其他全文、局部与未读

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
| PM12 | `README.md:133` | 目录实际有已全文读取的 `workers/N09-F06.md`，真实 `cert/reload_xray_after_renew.go` 实现 restarter leaf。修复“暂无任务”并链接；不能将 leaf 当作签发/续签/限制重施加全链完成。 |
| PM13 | `README.md:115`；`workers/C25-F04.md:7,54–55` | 目录已有三份 task，C02-F50 handler、router 与 production KernelListReader injection 都存在，#1093 合并 `09059a74`。修复本地任务入口，删除 C02-F50 尚未实现说法；保留旧测试结果和 UI/安装/Task 等有效范围边界。 |
| PM14 | `README.md:121` | 本地 `workers/C27-F01.md` 和真实 `backup/backup.go` 已交付 SQLite Artifact leaf；修复“暂无任务”的入口。配置文件打包、HTTP/UI 下载与完整恢复属于有效目标，不能因叶子只做 DB snapshot 而删除。 |

N09-F06 catalog 的失败恢复/限制重施加及 C27-F01 的配置打包/UI 目标均保留：现有 leaf 未覆盖并不等于目标错误。PM11/PM15 本批只有 README、没有 task；已理解产品边界，未开展对应全领域代码审计，不声称领域清零或实现完成。

## 第二部分未读逐文件清单

以下均为**本批未读**；没有据其文件名、扫描或前轮报告下内容完成结论。后续依次补 PM02/03/04/08/10/16，可直接使用原路径恢复。

- `docs/pm/PM02/README.md`
- `docs/pm/PM02/workers/C02-F11.md`
- `docs/pm/PM02/workers/C03-F02.md`
- `docs/pm/PM02/workers/C04-F06-F07-secret-codec.md`
- `docs/pm/PM02/workers/c01-f06-node-repo-create-136.md`
- `docs/pm/PM02/workers/c01-f07-node-repo-get-190.md`
- `docs/pm/PM02/workers/c01-f08-node-repo-update-617.md`
- `docs/pm/PM02/workers/c01-f09-node-repo-delete-407.md`
- `docs/pm/PM02/workers/c01-f10-node-repo-list-178.md`
- `docs/pm/PM02/workers/c01-f57-credential-repo-create-75.md`
- `docs/pm/PM02/workers/c01-f58-credential-repo-get-81.md`
- `docs/pm/PM02/workers/c01-f59-credential-repo-update-112.md`
- `docs/pm/PM02/workers/c01-f60-list-94.md`
- `docs/pm/PM02/workers/c01-f61-credential-repo-delete-125.md`
- `docs/pm/PM02/workers/c01-f61-fk-conflict-145.md`
- `docs/pm/PM02/workers/c02-f08-handle-list-nodes.md`
- `docs/pm/PM02/workers/c02-f09-handle-create-node-314.md`
- `docs/pm/PM02/workers/c02-f13-handle-test-node-ssh.md`
- `docs/pm/PM02/workers/c02-f71-list-credentials-101.md`
- `docs/pm/PM02/workers/c02-f72-handle-create-credential-109.md`
- `docs/pm/PM02/workers/c02-f73-get-credential-92.md`
- `docs/pm/PM02/workers/c02-f74-update-credential-122.md`
- `docs/pm/PM02/workers/c02-f75-delete-credential-161.md`
- `docs/pm/PM02/workers/c03-f01-create-node-311.md`
- `docs/pm/PM02/workers/c03-f05-list-nodes.md`
- `docs/pm/PM02/workers/c03-f06-test-node-ssh.md`
- `docs/pm/PM02/workers/c04-f01-create-credential-106.md`
- `docs/pm/PM02/workers/c04-f02-update-credential-117.md`
- `docs/pm/PM02/workers/c04-f03-delete-credential-155.md`
- `docs/pm/PM02/workers/c04-f04-resolve-auth-84.md`
- `docs/pm/PM02/workers/c04-f05-mask-credential-87.md`
- `docs/pm/PM02/workers/c04-f08-get-credential-89.md`
- `docs/pm/PM02/workers/c04-f09-list-credentials-97.md`
- `docs/pm/PM02/workers/c05-f02-host-key-provider.md`
- `docs/pm/PM03/README.md`
- `docs/pm/PM03/workers/C05-F01-SSH-DIAL-184.md`
- `docs/pm/PM03/workers/C05-F02-CONNECTION-POOL.md`
- `docs/pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md`
- `docs/pm/PM03/workers/C05-F04-RUN.md`
- `docs/pm/PM03/workers/C05-F05-RUN-STREAM.md`
- `docs/pm/PM03/workers/C05-F06-UPLOAD.md`
- `docs/pm/PM03/workers/C05-F07-DOWNLOAD.md`
- `docs/pm/PM03/workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md`
- `docs/pm/PM03/workers/C07-F04-INSTALL-NODE-LAYOUT.md`
- `docs/pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md`
- `docs/pm/PM04/README.md`
- `docs/pm/PM04/workers/C01-F12.md`
- `docs/pm/PM04/workers/C02-F26.md`
- `docs/pm/PM04/workers/C02-F27.md`
- `docs/pm/PM04/workers/C09-F01.md`
- `docs/pm/PM04/workers/C09-F08.md`
- `docs/pm/PM04/workers/C09-F11.md`
- `docs/pm/PM04/workers/c01-f11-client-create.md`
- `docs/pm/PM04/workers/c01-f12-f18-tx-read.md`
- `docs/pm/PM04/workers/c01-f16-client-binding-upsert.md`
- `docs/pm/PM04/workers/c01-f18-list-bindings-by-node.md`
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

本批仅文档验证通过：14个允许文件；534个 Function 中7行指定字段与完整合同一致；新增2条真实调用边、删除1条 Kernel GET DecodeJSON 假边，相关 Calls/Caller/edge 三方正反向一致；其他函数字段、ownership/points 和调用边不变。91个本地链接（含20个锚点）、允许路径与 `git diff --check` 通过；不运行产品测试，不宣称端到端验收。校验计数与 commit 回执见 #1303。

REVIEW_PROGRESS 与前批 Reviewer 报告已引用本文件。全局 archive/README“本轮有效审查与修订记录”需增加本文件入口，由 Supervisor 维护；USER_REQUIREMENTS/STATUS/全局索引未改。保留原总分支/PR，由 Supervisor 决定总 PR 后续；不操作旧 stack/保全 refs、不创建其他 Role 或任务。

Zcode: none（本批是跨域文档集成，没有交付新 Function 或触发领域 Reserve 的产品实现；现有用户授权禁止额外投递，所发现领域问题交原 owner，不制造独立任务）。
