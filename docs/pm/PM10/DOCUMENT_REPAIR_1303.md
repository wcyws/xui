# PM10 第二轮文档修复 — #1303

本批仅修 `docs/pm/PM10/**`，沿 [#1303](https://github.com/wcyws/xui/issues/1303) / [#1304](https://github.com/wcyws/xui/pull/1304) 原总分支 `codex/docs-repair-1303` 提交；总任务由 Supervisor 集成，PM10 不合并/关闭总任务。接管基线 `6e80fb30e0d1b1b971e4447756c0b9f0794b40d7`，main/origin/main 为 `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。旧 N06-F06 产品交付不恢复。

按唯一启动链及完整 DELIVERY/GITHUB/ZCODE_COLLABORATION 核对；实际 Astra/medium、full-access/never、当前用户自有配置认证、GitHub 与所需系统权限已验证。使用获授权的共享目录，工具串行，没有 Worker/subagent、新任务、产品变更或产品测试；保全 refs/旧 stack 未操作。

## 逐文件实际范围

原有 README + 11 份 task 均全文阅读，12/12；修订其中 11 份，1 份核对后不改。新增本报告不计入原文分母。

| 文件 | 阅读与实际处理 |
|---|---|
| [README](README.md) | 全文；修正已交付/未闭合能力，删除已交付 provider 的“建议起步”，保留两层额度目标，链接本报告。 |
| [n03-f10-counter-get](workers/n03-f10-counter-get.md) | 全文；保留 exact row/错误/固定证明，删旧启动/派遣，写明现有写回 provider。 |
| [n03-f12-counter-add-delta](workers/n03-f12-counter-add-delta.md) | 全文；旧两参数、cycle=sum、raw/boot 不变改为完整当前参数及原子提交；保留 #743 固定验证。 |
| [n03-f12-n05-f04-atomic-raw-boot](workers/n03-f12-n05-f04-atomic-raw-boot.md) | 全文；删除已解决“当前缺口”，补独立 cycle 参数，保留 #760 原证明。 |
| [n03-f12-n05-f04-independent-cycle-delta](workers/n03-f12-n05-f04-independent-cycle-delta.md) | 全文；保留正确合同/#814 独立证明，删已结束派遣/Ready handoff，分开已有 identity/policy 与剩余产品目标。 |
| [n03-f23-n03-f24-current-traffic-policy](workers/n03-f23-n03-f24-current-traffic-policy.md) | 全文；改为四字段/完整单读、兼容 mode 委托；迁移组合与 N08-F04 已存在，保留 #769 原 singleton/alias/JSON 修复证明。 |
| [n03-f23-n03-f24-full-collection-policy](workers/n03-f23-n03-f24-full-collection-policy.md) | 全文；保留 #821 typed/原子/升级证明，清旧 build failure 与等待 PM04/compiler/Apply leaf 的假缺口。 |
| [n05-f02-parse-xray-stat-name](workers/n05-f02-parse-xray-stat-name.md) | 全文；代码与说明相符，未改。 |
| [n05-f03-compute-delta](workers/n05-f03-compute-delta.md) | 全文；明确非负结论基于 Xray 非负输入，不冒称函数有负数裁剪。固定证明保留。 |
| [n05-f04-apply-counter-delta](workers/n05-f04-apply-counter-delta.md) | 全文；精确完整签名/参数透传，删除 raw/boot 排除、依赖全部解除和旧待合并指令，保留 #747 service/SQLite 验证。 |
| [n05-f05-compute-node-usage](workers/n05-f05-compute-node-usage.md) | 全文；bool/两模式改为 string 三模式，保留 SUM alias；原 #729 两模式证据不冒充当前全部证明。 |
| [n06-f06-disable-vless-client-1203](workers/n06-f06-disable-vless-client-1203.md) | 全文；改为稳定统计身份覆盖 email/同次 maps，删除 PM08 已解决交接与旧回收待办；保留官方 pin/hash/五项独立验收和原链接。 |

BATCH2 的 PM10-A/B/C 已在上述正文逐项修正。未改 global catalog/current/index、其他 PM 或产品文件，没有删除业务/兼容代码。

## 代码与引用核对边界

- 全文代码：`internal/node/traffic/{counter_service,node_usage,delta,stat_name}.go`、`internal/node/quota/disable_vless_client.go`、`internal/node/state/trafficpolicy/repository.go`、`migrations/node/traffic/migrations.go`、`internal/node/state/core/migrate.go`、`internal/node/deploy/apply_policy.go`、`internal/controller/clients/types.go`。
- 局部代码：counter repository 的类型/Get/SQL/AddDelta（1–235）；shared trafficpolicy 类型与 encode/decode/validation 入口（1–175）；PM04 ListNodeClients（1–120）；PM06 CompileInbounds 类型、主循环、统计身份覆盖和 email renderer（1–200、305–325），CompiledNode metadata 字段；PM17 preview 事务冻结/CompileNode 调用及 stable identity projection。没有把这些局部阅读计成整个 package 审计。
- 只读测试代码定位：core migration 的 v1–v6/CurrentVersion 断言、metrics slot_snapshot 的 production migration fixture、deploy ApplyPolicy 的真实 repository/counter 不变断言；未运行测试。
- current catalog 全段核对 N03-F10/F12/F23/F24、N05-F04/F05、N06-F06 与相关调用边；PRODUCT 只读两层额度/raw reset/三模式段。BATCH2 只核对 PM10-A/B/C 及本领域表项，未全文复审全局报告。
- PM08 N08-F04 完整任务及 N04-F08 直接消费者/固定证明段核对，确认 #824 与 d719d495 已解决旧交接；既有 Xboard/1Panel Reference 只复核与本领域目标、离线边界有关正文，不重新验证外部源码或扩大产品研究。
- 未读：其他 PM 全部任务、其余 catalog/PRODUCT、外部参考源码及全产品测试。本报告不宣称全局清理已完成。

## 检查与交接

仅进行 PM10 Markdown 链接/锚点、本地路径/固定提交引用、DTO/calls/目标一致性、允许路径及 `git diff --check`；已检查 61 个本地链接/锚点、15 个外部文档指向 PM10 的入链和 37 个固定 commit 引用，全部可解析；DTO/调用边与上述现行实现相符，允许路径及 diff-check 通过。入链扫描不计为其他文档全文阅读。具体结果与 exact head 写入 [tracking #715](https://github.com/wcyws/xui/issues/715) 和 #1303 本批回执。旧版本 test/vet/Core 实测仅保留证据，未在本轮执行。

保留产品缺口：N05-F01、节点实际已应用映射、资格/N06-F05、跨节点贡献/去重/资格同步、完整部署/Apply 与 Agent 装配。计数、policy 存取和中心编译映射的存在不等于上述链路完成。

跨 owner 请求处理结果：

1. Reviewer 已全文核对 [1Panel 报告](../../core/REFERENCE_2026-09-12_1PANEL.md)，按 PRODUCT 现行裁决清理旧产品差异/离线待确认口吻；固定来源、外部事实和研究限制保留，没有新增外部研究。
2. Supervisor 已将 #1303 / PR #1304 正文改为本轮原总分支汇总，不另建领域 Issue/PR；Reviewer 已 live 核对。PM10-A/B/C 修订 `492e9249` 的定向复核见 [BATCH2](../../core/REVIEW_2026-09-14_ROUND2_BATCH2.md#pm081016-发现处理结果)。

Zcode: none（公开 Reserve #287 要求 accepted main 出现新 Reference manifest ID；本批仅修正文档，未新增 Reference，该触发未满足。traffic/quota enforcement 本身亦在禁止投递范围，未制造任务）。
