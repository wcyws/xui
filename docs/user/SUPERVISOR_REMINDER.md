# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-21 本任 `01a0c1b0-c1a8-70e2-bc57-7f984522d3bc` 在 App 实际 `/work/xui` 自动接管，Astra/medium、danger-full-access/never、自有环境已核。fetch 并取得 #1392 文档同步规则；前任 latest 自然 completed/error=null 后已原生归档回核。唯一全局链 [#1393](https://github.com/wcyws/xui/issues/1393)，[完整原文与目录证据](../archive/2026-09-21_USER_DIRECTORY_TAKEOVER.md)。

目录整理已按来源、保留价值和影响收口：旧文档工作树对应已合并 #958/#961，无独有成果，迁入后已定向回收，分支/提交保留；明确保全的 Zcode 镜像留在 `/work/xui/.worktrees/zcode-mirror-docs`。#291/#1265 的固定 Go/Xray 工具与验证样例留在 `/work/xui/.local/zsb-r06`，72 MB 可重建缓存已清理；旧临时验证脚本/样例已收进项目，失效绝对路径改为相对路径，原四个JSON与固定产物一致且机械核对通过。其他 /work 项目和指定 c002/锁/refs/bundle 不动。

前轮快照 CLI 和版本化解析已沿 #1389/#1391 交付，本轮不重复实现或计分。目录整理后已推进 PM10 累计贡献事务入账 repository，#1396 已由 owning PM 合并；完整 F11→F12 资格同步、生产 Agent/scheduler/config writer、SSH/polling/store 与 PM07 applied 仍独立，不能用 nil/noop、空策略或默认版本凑链。五源原 DTO、旧/解绑累计与逐行时间保留，当前 PEM 与最近持久结果分开，观察非原子、ok 非 ready。

文档更新须立即发布精确路径/commit/PR，沿 Supervisor→PM/Reviewer、PM→Worker 通知；相关工作分支继续前取得适用版本并回执。Reviewer 的[公开判断](https://github.com/wcyws/xui/issues/1393#issuecomment-5754501795)已由 PM10 [#1395](https://github.com/wcyws/xui/issues/1395)/[#1396](https://github.com/wcyws/xui/pull/1396)兑现，不重复派遣。PM 与 Worker 已分别取得 be23f140 的精确文档版本，七份全局文件 blob 一致；全局正文仍由 Supervisor 维护。Reviewer 已自然归档回核并回收 clean 0f75；PM10 已合并产品并完成 Worker 生命周期；PM latest 自然 completed/error=null 后已原生归档回核，clean detached 9f17 已定向回收。[最终包](https://github.com/wcyws/xui/issues/715#issuecomment-5754676412)完整，无活动下级或待返修任务。因上下文累积，本轮收口后自动交接；继任继续 fresh 选择最小后继，不把普通汇报或本轮交接条件当作主线停令。


## 已交付文档结果

第二轮限定范围的文档内容修订与复核已完成；用户优先关注的全局治理、启动入口与模板已一致，已知领域文档发现及报告/索引残留已清。结果见[STATUS](../core/STATUS.md)、[治理结论](../core/REVIEW_2026-09-14_ROUND2.md#全局治理收敛)与[范围报告](../core/REVIEW_2026-09-14_ROUND2_BATCH2.md)。不把这次文档完成当作产品完成或未来零错误保证。

[#1303](https://github.com/wcyws/xui/issues/1303)/[#1304](https://github.com/wcyws/xui/pull/1304)最终回执记录合并、main与Role/分支终态，使用前fresh核验。原任务不得因报告中的历史待办重复启动；本次修正只同步生命周期，不增加原报告的阅读或产品验证范围。

## 执行要点

- 删除已失效、错误和重复内容；保留用户原文、有效合同与必要证据，同步修复引用，不用标签或搬运旧快照代替清理。
- 本地main收口后与origin/main一致，不再冻结旧checkout；仍明确保全的其他worktree/ref/证据包不动。
- 只管理PM/Reviewer，不接管Worker或产品验收。完成普通技术/文档选择，只有关键产品行为、范围冲突或未授权业务删除才询问用户。
- 按最新turn与最终证据判断任务状态；等待中的任务占原槽，不把idle/timeout当失败，也不据此重复创建。
- 自然调度/等待/收口时核对Zcode公开状态和PM具体回执，不声称后台实时唤醒。
- 察觉上下文开始影响理解时停止新增工作，让已派Role自然返回后持久化交接；不把旧轮停止要求套到新授权。
