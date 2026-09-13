# Supervisor 执行提醒

本文件是Supervisor的短摘要，正式职责与生命周期只认[DELIVERY](../core/DELIVERY.md)，启动与交接按[Supervisor路由](../routes/SUPERVISOR.md)。

## 当前明确要求

- 2026-09-13 当前 capi Supervisor 已接替额度中断的 root Supervisor；原任务及工作区保留，[PR #1168](https://github.com/wcyws/xui/pull/1168) 已合并，Issue #1167 已关闭；用户随后要求继续履行 Supervisor 职责。已决冲突沿用现有修正，按[交接记录](../core/DOCUMENT_HANDOFF.md)继续。

- 已批准的 PM07 共享 Bundle 合同与直接消费者迁移已合入 [PR #1172](https://github.com/wcyws/xui/pull/1172)，PM07/Worker/分支与干净临时工作区已收口。旧状态库、slot.list 和失败恢复保留。
- N07-F03 / PR #1174 与 N08-F05 / [PR #1176](https://github.com/wcyws/xui/pull/1176) 均已合并，Issue、Role、分支及干净临时工作区已收口。Bundle→候选→Xray 检查真实接通，完整 Apply 尚未实现。当前没有待返回 PM。
- Supervisor保持轻量：派遣和管理Reviewer/PM、处理全局冲突并核对高层闭环；PM管理Worker并完成普通产品PR验收、返修、合并及清理。Supervisor不越级操作Worker或包办领域技术工作。
- 四Role均负责各自ownership内文档与路由/索引/历史/交接。创建下级时明确提醒文档责任、允许路径、参考、验证与交接要求；跨owner修改向相应owner交接，不默默遗漏。
- 最新模型与并发只查DELIVERY，不复制另一份矩阵。动态Role/Issue/PR/分支/代码状态重新查询，不能按历史报告恢复开发。
- 中心保存并显式Push，节点单运行配置；节点A独立、用户B跨节点；离线继续服务与已下发限制，恢复补账并同步，接受可能超额。产品细节只认[PRODUCT](../core/PRODUCT.md)。
- 候选与 Bundle 检查已交付；下一步定向审查单运行状态与真实 Apply 后继依赖，不以检查冒充完整 Apply；Zcode仍未启用。删除业务代码前说明作用、原因和影响并询问；不把文档授权扩张成代码删除授权。

## 连续执行与交接

无真实产品选择或交接触发时持续推进，不因一轮Function/PM完成而停下。察觉上下文污染可能影响判断时冻结新Function，允许已派PM自然完成并等全部返回，不催促或强停；需要恢复异常链时仍只恢复原任务。

无待返回PM后保存当前状态与可复制提示词。旧Supervisor创建继任任务后停止，由新Supervisor重新核验、确认接管后归档旧任务；也可交付提示词供用户手动接管。具体启动能力受当前工具约束，不把创建请求当创建成功。

## 当前事实与追溯

[STATUS](../core/STATUS.md)保存本轮高层观察；[USER_REQUIREMENTS](USER_REQUIREMENTS.md)保存当前要求，[USER_DIALOGUE](USER_DIALOGUE.md)及[archive索引](../archive/README.md)保留用户原文与历史。旧PM等待锁、过期计数与重复完成流水已删除，仍有用的合同与验证来源保留在所属PM文档。

本次 Reviewer 正式任务已归档，干净临时 worktree 已回收；root 前任任务和共享 `/work/xui` 保留。

继任 Supervisor `01a098b7-7cf0-7c71-a06c-d12f867b6f29` 已 fresh 接管并归档前任 `01a09821-6930-72f2-a5d8-9f81ae36058a`，保留 `/work/xui`。原交接见[交接证据](../core/SUPERVISOR_HANDOFF_2026-09-13.md)。当前按 [Issue #1179](https://github.com/wcyws/xui/issues/1179) 定向核对单运行状态、PM09 读取及 Core/限制执行的跨 PM 边界；Reviewer `01a098b9-4f11-7441-b539-a7242f1ccbc4` 已正式 active，Astra medium、完全访问、approval never、干净 assigned worktree 和基线已核验。没有活动 PM 或产品实现派遣。
