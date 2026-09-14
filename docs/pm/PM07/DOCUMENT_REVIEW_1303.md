# PM07 第二轮文档修复

本轮处理 `docs/pm/PM07/**` 及追加授权的本领域 tracking #7，沿总 [Issue #1303](https://github.com/wcyws/xui/issues/1303) / [PR #1304](https://github.com/wcyws/xui/pull/1304) 交付。读取与修改基线为 `30b17d66b407e9750f103c86c4606be2c36a0333`；实际共享 cwd `/work/xui`、原分支 `codex/docs-repair-1303`。不恢复产品 #1171 的 Worker，不新增产品能力。

## 逐文件全文复核

以下三份是修订前本领域全部 Markdown 文件；均已全文阅读，而非仅扫描命中行。本报告新增后也全文自查。

| 文件 | 阅读范围 | 修订与保留 |
|---|---|---|
| [README](README.md) | 全文 | 删除 #1171 仍待派遣、旧 Session/worktree/分支执行快照与运行状态迁移仍待开发的误导；明确 #1172、#1184 已交付，slot.list 已替换；保留中心 Push、真实运行确认、限制与失败恢复目标，新增本报告索引。Reference 统一引用 canonical，并将既有研究与本轮实际阅读区分。 |
| [Bundle 单配置接口](workers/bundle-single-config-1171.md) | 全文 | 移除旧 Worker 启动、allowlist、分支释放/归档指令和 Zcode 禁用段；删除 slot.list 继续保留的过期要求，以 #1184 当前迁移事实替换。保留精确 v2 wire/阶段/错误、Core 中立容器、独有验证与固定交付 SHA；区分结果 DTO、迁移 source 和已确认运行状态。 |
| [Core-neutral 历史证据](workers/bundle-core-neutral-correction.md) | 全文 | 保留 #690 的独有来源、媒体类型、opaque/同 kind 替换及历史验证边界；补 PR 链接，将“新任务”入口改为已交付接口证据，避免恢复旧执行含义。 |

## 核对依据与实际范围

- 启动文档全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive 索引、PM_INDEX；DELIVERY、GITHUB、ZCODE_COLLABORATION 全文。STATUS 用于对照领域缺口，未修改全局 current。
- 用户产品裁决定向阅读：PRODUCT 的高级配置、中心保存与节点应用、两层限制、计数与 Core 扩展边界；全文读取 archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md。已批准的旧 A/B/slot.list 删除不重问，其他 state/计数/文件/恢复不扩大删除。
- 当前源码：全文读取 `internal/contracts/bundle/bundle.go`、`doc.go`，`migrations/node/slots/migrations.go`，`internal/node/slots/service.go`，`internal/node/ipc/deployment/slot_list_handler.go`，`internal/node/metrics/slot_snapshot.go`，以及 deploy 的 `check_bundle_config.go`、`check_candidate_config.go`、`apply_policy.go`；局部核对 state/slots/repository.go 的 DTO、Get/Upsert/状态约束与 bundle_target.go 的 schema/Node/diagnostic 实现。现存带 slots/slot_list 文件名不代表旧 wire 仍支持。
- 生产调用搜索用于定位：未找到完整 ApplyBundle/ApplyRunningConfig、CreateRevision/BuildDeploymentBundle/ConfirmDeployment 实现；Controller deployment 目录尚不存在。结合真实叶子实现、PRODUCT 与 PM08/PM10/PM17 README 的相关状态段判断缺口，不将搜索当成全仓源码审核。
- GitHub fresh 核实：#1172 MERGED=`949124c7016fdb3bf3b236a801ffdf133675a53d`；#1184 MERGED=`0b19d8bd076fc67c3b5cf45a213faa3d5ed92711`，其 body 的 v6/服务/IPC/collector 与源码一致。#1303/#1304 仍 OPEN、目标原分支一致；#7 正文已按当前领域合同与两次交付整理，历史验证保留对应版本边界。
- Reference 只定向查阅既有 1Panel/Xboard 报告的配置应用、回执与离线边界段；本轮未重读外部参考源码，不把旧研究报告的“已读”据为本轮工作。普通实现选择仍统一服从 [参考项目与提问顺序](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)。
- 未读范围：其他 PM 全部任务、全仓源码/测试、全部 catalog/API、无关历史与外部参考源码；不声称这些范围完成全文审核。本轮不运行产品测试，保留 #1172/#1184 原验证证据。

## 真实剩余与跨域交接

本领域确认：Bundle/v2 与单运行状态存取/IPC/collector 基础已交付；候选检查与 policy 落库不能代替完整 Apply、限制执行或运行确认。部署 revision 固定、PM10 同次资格/限制消费、真实应用与恢复编排、回报到中心已应用确认仍需产品实现；本轮不删除这些规划，也不重复派遣已完成迁移。

PM07 tracking [#7](https://github.com/wcyws/xui/issues/7) 已按追加授权完成正文整理：删除过时的迁移待做、slot.list 保留、Zcode 禁用及旧 Role/Worker/cwd 阶段状态，保留 #1172/#1184 合同、独有验证和真实 Apply/revision/enforcement/中心确认缺口；关联 #1303/#1304。该项已收口，不再列为跨域剩余。

范围外仍留给 Reviewer：`docs/core/REFERENCE_2026-09-12_XBOARD.md` 原第 74 行要求确认浏览器/中心存储，原第 82–96 行列离线与旧 Slot 为待裁决；现行 PRODUCT 与用户批准已有答案。建议删除过期提问并保留固定源码发现/实际限制。本轮仅定向阅读这些段，不修改全局报告，也不声称其已完成清理。

Zcode: none（本轮为原领域文档串行补漏，用户禁止创建或投递其他任务；未发生新的产品 Function/Reserve 触发。共享 Bundle/schema 本身也属于协议禁止投递范围）。接口已启用，此回执不把本轮无投递写成长期禁用。

## 文档验证

已全文自查修订后四文件；20 个本地链接/锚点、10 个现存实现路径及两次合并祖先关系检查通过。diff 仅在本领域、无产品改动，`git diff --check` 通过。最终提交与 push 结果由 #1303 短回执承接；总 PR 合并及共享工作区收口仍由 Supervisor 完成。
