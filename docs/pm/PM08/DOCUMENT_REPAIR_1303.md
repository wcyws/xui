# PM08 第二轮文档修复 — #1303

[PM README](README.md) · [总任务 #1303](https://github.com/wcyws/xui/issues/1303) ·
[总 PR #1304](https://github.com/wcyws/xui/pull/1304) · [领域 tracking #41](https://github.com/wcyws/xui/issues/41)

2026-09-14，原 PM08 `01a0991a-20ca-7d72-b726-4887611ce0fa` 复用；Supervisor
`01a09faf-573f-7843-8e8e-b68563c61d41` 授权串行使用 `/work/xui`、`codex/docs-repair-1303`。
起点/远端分支 `4c0a97d8a618f550c99955435d07f5c28d521bce`；fetch 后 main/origin/main
`7a6bf1ec37a0d43e42075abb4585bda02c20e251`。只改本目录，GitHub 只同步 #41/#1303；
无 Worker/subagent、无产品变更/测试、无新 Issue/branch/PR，不合并或关闭总任务，不操作旧 stack/保全 refs。
最终 exact commit 由同次 #41/#1303 回执定位，避免文件自引用提交哈希。

实际 session 为 gpt-6-astra/medium、danger-full-access/approval never；capi 自有
HOME=/home/capi、CODEX_HOME=/home/capi/.codex，config/auth/GH 文件存在且属当前用户；
GH=wcyws，sudo -n 到 UID 0。未输出凭据，未借其他用户环境。旧产品任务环境不是本轮权限来源。

## 实际逐文件阅读与改动

本轮独立全文读取起点 PM08 全部 21 份（README + 20 任务），不是转述 Reviewer 阅读声明。
9 份修订，12 份不改；另新增本报告，共 10 个改动文件。

| 文件 | 本轮读取 | 改动 |
|---|---|---|
| [README.md](README.md) | 全文 | 修改：A/B/C；索引、当前消费者/缺口与本轮状态 |
| [workers/N04-F01-test-config.md](workers/N04-F01-test-config.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n02-f10-handle-slot-list.md](workers/n02-f10-handle-slot-list.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n03-f06-slot-repo-get-pair.md](workers/n03-f06-slot-repo-get-pair.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n04-f02-start-configured-core-1185.md](workers/n04-f02-start-configured-core-1185.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n04-f03-stop-active.md](workers/n04-f03-stop-active.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n04-f04-restart-active.md](workers/n04-f04-restart-active.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n04-f05-get-runtime-status.md](workers/n04-f05-get-runtime-status.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n04-f06-query-stats.md](workers/n04-f06-query-stats.md) | 全文 | 修改：A；清除 counter 等待，精确 context/error API，保留 wire/hash/reset 证明 |
| [workers/n04-f08-remove-vless-user-1199.md](workers/n04-f08-remove-vless-user-1199.md) | 全文 | 修改：B；真实 N06-F06 consumer，保留 pinned Core 双用户/错误证明 |
| [workers/n04-f10-get-xray-boot-id.md](workers/n04-f10-get-xray-boot-id.md) | 全文 | 修改：A；formatter 与已实现进程 provider 分工 |
| [workers/n04-f10-production-provider.md](workers/n04-f10-production-provider.md) | 全文 | 修改：A；已解决发现缺口，保留固定版本 cause/identity 证明 |
| [workers/n04-f11-read-recent-logs.md](workers/n04-f11-read-recent-logs.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n07-f01-get-slots.md](workers/n07-f01-get-slots.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n07-f03-check-candidate-config-1173.md](workers/n07-f03-check-candidate-config-1173.md) | 全文 | 修改：B；现有 CheckBundleConfig consumer，保留 fixture 证明 |
| [workers/n08-f01-inspect-bundle.md](workers/n08-f01-inspect-bundle.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n08-f02-validate-bundle-target.md](workers/n08-f02-validate-bundle-target.md) | 全文 | 未改；保留接口/固定版本证据 |
| [workers/n08-f03-extract-bundle.md](workers/n08-f03-extract-bundle.md) | 全文 | 修改：C；规划 F06 上层，保留旧 N02-F09-shaped harness/失败清理证明 |
| [workers/n08-f04-apply-policy-document.md](workers/n08-f04-apply-policy-document.md) | 全文 | 修改：C；规划 F06 上层，保留完整策略/SQLite 证明，澄清 zero-store |
| [workers/n08-f05-check-bundle-config-1175.md](workers/n08-f05-check-bundle-config-1175.md) | 全文 | 修改：B/C；真实直接检查链与未实现 Apply 上层分开 |
| [workers/running-state-1182.md](workers/running-state-1182.md) | 全文 | 未改；保留接口/固定版本证据 |

## 来源与未读边界

- 全文启动链：docs/README → USER_REQUIREMENTS → USER_DIALOGUE → archive/README → routes/PM_INDEX → PM08 README；
  完整 DELIVERY、GITHUB、ZCODE_COLLABORATION，以及 STATUS、catalog/README。按 current 治理，不沿用旧任务权限。
- [BATCH2](../../core/REVIEW_2026-09-14_ROUND2_BATCH2.md) 只把 PM08 逐文件表、PM08-A/B/C 和相关边界段计为本轮定向阅读；
  未把全报告/所有其他 PM 材料计为全文。PRODUCT 定向读“中心保存与节点应用”“两层流量与限制”。
- A 全文源码：`internal/node/xray/get_xray_boot_id.go`、`get_xray_boot_id_provider.go`、`stats.go`，
  `internal/node/traffic/counter_service.go`；定向 `internal/node/state/counters/repository.go:130–235` 的 SQL/AddDelta。
  全文 [PM10 cycle/raw/boot 证据](../PM10/workers/n03-f12-n05-f04-independent-cycle-delta.md)。
- B 全文源码：`internal/node/quota/disable_vless_client.go`、`internal/node/xray/remove_vless_user.go`、
  `internal/node/deploy/check_candidate_config.go`、`check_bundle_config.go`。
- C 全文源码：`internal/node/deploy/extract_bundle.go`、`apply_policy.go`；定向 `extract_bundle_test.go:350–385`
  的 `callExtractBundleAsN02F09`。在 internal/cmd 的 Go 源码检索相关函数定义/调用，区分测试和 production 源码；
  没有 ApplyBundle、CollectTrafficOnce、EnforceQuota 实现，现有 Extract/Policy 没有 production Apply caller。
- catalog 定向读 FUNCTION_CONTRACTS 的 N04-F06/F08/F10、N05-F04、N06-F06、N07-F03、N08-F03/F04/F05/F06；
  用 CSV parser 读相关 13 行 calls/called_by，并核对直接 edges。catalog 记录规划，不替代源码接入事实。
- GitHub fresh 核对 #41 正文、#1303/#1304 状态，以及 PR #754/#814/#1205/#1176/#1200/#787/#824 的 MERGED 与 merge SHA。
  #41 旧正文仍写 N06-F06 缺失、旧 worktree current 和 Zcode disabled；本轮直接改正。
- 未读：PM08 现有文件无未读；本报告全文自查。外部 Xray/安装器/1Panel/Xboard 源码、本领域全部测试、
  其他 PM 全目录、完整 catalog/API、archive 索引的历史目标均未在本轮全文重读；不声称重新完成产品验收。
  原 harness、版本/commit/hash、真实 Core 与固定版本测试证据保留在对应任务，不改写为本轮新实验。

## 修复结论与最小验证

- A：进程事实由 boot-ID provider 发现并调用 formatter；N05-F04 → N03-F12 独立 cycle/raw/boot 原子提交已交付（#814）。
  两处旧等待已删除，N05-F01/Agent 编排仍缺。
- B：N06-F06 → N04-F08、N08-F05 → N07-F03 均已存在真实直接调用；资格、N06-F05、Agent/完整 Apply 仍缺，
  认证移除不承诺存量连接立即断开，全部用户限制要求不降低。
- C：Apply 的直接规划上层为 N08-F06，N02-F09 是间接入口；旧 N02-F09-shaped harness 仅为成功 staging
  外围清理证明。N08-F04 catalog 另保留 N02-F03 registry 关系，未删改且不据此声明接线。ApplyBundle 尚未实现。
- 静态检查通过：22 份 Markdown 共 106 个本地链接/锚点，README 的 20 任务 + 本报告入口完整；12 条相关
  calls/called_by/edge 双向一致；仓内没有指向本次改名标题的旧片段引用。`git diff --check` 和相对起点
  10 个本目录 Markdown 的路径检查通过。不运行 Go/build/race/vet/smoke，未修改测试。
- 本轮没有新产品选择或跨 owner 合同冲突。Supervisor 需据本回执更新 BATCH2 PM08-A/B/C 状态及全局索引；
  本 PM 未改全局报告/catalog/索引/其他 PM。保留原全部用户限制、资格、Agent、运行确认 writer 和完整 Apply 缺口。

## Zcode 与交接

Zcode: none，原因明确：fresh open Reserve 为 #287/#288/#289/#292；已读相关 #287/#292 正文及 live labels。
#287 要求 main 接受新增 Reference manifest ID，本轮没有新增 Reference；#292 要求 PM15 formatter/格式稳定，
与本轮 PM08 文档修复无关；#288/#289 为 UI 语料/资产，不属本领域。没有可独立投递项，不新建任务或改变队列。
旧产品 Worker 不恢复；本 PM 提交/push 后交还原总分支，等待 Supervisor 归档。
Git status 的既有 Edge Profile 2 目录权限警告在接管时已存在；该范围外目录未访问或修改，不处理其权限。
