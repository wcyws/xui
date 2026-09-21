# Supervisor 执行提醒

按[唯一入口](../README.md)与[Supervisor路由](../routes/SUPERVISOR.md)履职；职责、模型、并发和任务终态只认[DELIVERY](../core/DELIVERY.md)，Git同步与收口只认[GITHUB](../core/GITHUB.md)。

## 当前接管

2026-09-21 本任 `01a0bf95-a42b-7653-9aca-48117bc120ca` 按用户手动继任，actual Astra/medium、danger-full-access/never，自有用户环境/gh/sudo已核。唯一全局链[#1387](https://github.com/wcyws/xui/issues/1387)/[#1392](https://github.com/wcyws/xui/pull/1392)，[完整委派与本轮证据](../archive/2026-09-21_USER_SNAPSHOT_CLI_TAKEOVER.md)。用户要求尽量自动化、持续迭代；前任手动停止不延伸到本轮，普通接管、汇报和PM/Function收口不是停点。

本轮已交付PM01快照CLI子片[#1389](https://github.com/wcyws/xui/pull/1389)和PM09版本化快照纯解析[#1391](https://github.com/wcyws/xui/pull/1391)。两个PM均完成独立验收，领域README/task/catalog随各自产品PR进入main；无后置文档债。CLI不计完整N01-F01/5点；C22-F03净增1项/2点，F08版本补充不重复计分。

前任、两个PM及定向Reviewer均在latest turn自然completed/error=null、完整返回后归档回核；1981/87d9/25cd/ef3f干净工作区定向回收，Worker649a/12f3及各产品branch由所属PM自然收口。无待返回、返修、恢复或验收Role。c002/锁/HEAD9dbd7b90、六preservation refs、旧PM17分支和bundle保留，不广泛prune。

产品收口基线70d7e6cab37986352cc814de830f778e559666ee已正常同步shared main。用户随后明确允许本任在App实际assigned `/work/xui`完成全局文档，并要求本轮准备交接；停止新增产品调度，沿#1387唯一文档分支/PR完成后自动启动新Supervisor。最终merge与新任务启动回执见#1387，继任须fetch，不能把此产品基线当作最新main。

[本轮Review](https://github.com/wcyws/xui/issues/1387#issuecomment-5751060864)确定PM09自有data版本与纯解析责任，已由#1391兑现。五源原DTO/内部Unavailable/部分失败/大整数/逐行时间保留，当前PEM与最近持久结果分开，观察非原子、ok非ready。生产Agent/scheduler/config writer、SSH/polling/持久编排、PM10账本和PM07applied仍独立，不以nil/noop、空策略或默认版本凑链。PM03 README旧#1304当前措辞留真正owner自然intake，不为此新开专项。

### 最新用户要求与下一轮任务

- 文档更新必须及时供涉及其内容的每个在工作Role及分支取得。发布者按Role链发送准确路径、commit/PR及变化，接收者在继续相关工作前fetch、读取并按GITHUB同步到自己分支，回执已读版本和集成状态；不等任务收口才告知。当前其他已派Role均已归档，本次更新由新Supervisor启动时取得。
- `/work`是多项目父目录，XUI资料归入`/work/xui`，项目文档归入其`docs/`。下一轮先核对并整理父目录中的XUI相关散落目录；已见`/work/xui-docs-midterm`、`/work/xui-zcode`，须核实际Git工作树/未提交成果/引用再移动或合并。其他目录不能凭名字认领；不触碰其他项目、c002/锁/旧PM17 refs/分支/bundle，不扩大为HOME工作树清理。
- 用户要求“说人话”，汇报先说实际能做什么、还缺什么、下一步；技术证据保留链接，不堆缩写。
- 本轮自动交接后，继任完成上述明确目录任务并fresh继续主线，不继承本轮交接停止新调度。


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
