# Supervisor 执行提醒

正式职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与交接按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前要求

- [参考项目与提问顺序](USER_REQUIREMENTS.md#参考项目与提问顺序)：先实际查 ref 源码/模板，再结合 XUI 择优执行；参考冲突、无适用参考或查后仍无法决定才问用户。不得仅因合同没写细就提前询问。
- 用户批准的旧 Bundle 与旧 A/B 状态/查询迁移已交付。失败恢复、整个数据库、物理旧文件删除不在批准内；其他业务删除按说明/确认规则处理。
- 中心保存并显式 Push，节点唯一运行配置；节点额度独立、用户额度跨节点。离线继续服务和已下发限制，恢复补账并同步，接受可能超额；产品细节只认 PRODUCT。
- Supervisor 保持轻量：管理 Reviewer/PM、用户裁决和全局冲突，核对高层闭环。PM 管理 Worker、独立验收、返修、合并并收口。每个 Role 维护自身文档、任务与相关索引，派遣明确路径、环境、模型、验证和交接责任。
- 只用 fresh Role/Git/GitHub/catalog/代码事实调度，不按旧 STATUS 或历史报告恢复任务；Zcode 未启用。

## 当前进展与交接

Supervisor `01a099dd-2ed9-7d70-96f2-fb0df46a1730`（capi，assigned `c002/xui`）已在 `b0d33f63` 完成 fresh 接管。#1218/#1220 已合并，#1217/#1219 已关闭；前任 `01a09948` 已收到回执并归档，851f 与工作区保全包保留。最后 PM native wait 再确认 completed 与最终短证据，无继承待返回 PM/Worker。

C11-F07 RFC7396 helper 已由 PM05 交付：#1226 MERGED、#1225 CLOSED，PM 独立验收与合并树一致，Worker 自然返回并归档回收，最终证据在 #22。已派新正式 PM06 `01a09a0a-0245-70c1-b317-604bc26ee636`（0bd4，Astra medium、完全访问/never、active）推进 C17-F07：消费唯一 helper，并检查 patch 后必需 API/统计/稳定身份；完整编译器仍未完成。用户已批准高级 patch 不直接增删用户/改认证信息，中心模型管理稳定身份关系；要求实际参考 ref 模板/生成/覆盖源码。已通知 PM06 沿 #1227 / #1228 解除等待，普通选择自主处理，真实冲突才上报。正式 Role/产品 lifecycle 由 owning Role 完成，不把普通一轮收口当停点。参考规则优化 #1224 已合并、#1223 已关闭，平台状态异常已解决。前轮证据按[正式编译交接](../core/SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)精确读取。

本 Supervisor 已因多轮规则/PM/平台状态积累的混用风险冻结新增 Function，按 #1229 等当前 PM06 正常自然返回后持久化并自动交接；不催促/中断 PM 或 Worker，不在 PM 返回前启动继任。

已交付：持久身份→实际入站 JSON/精确映射→真实 VLESS 移除，以及显式地址→真实本地管理 API 片段。完整 C17-F01/raw-patch 后映射与 API 规则核对、C23-F09 同次产物/资格、revision/Bundle/Apply 和 Agent composition 仍缺，运行确认 writer 仍缺可信 revision 来源。测试不代表完整资格/配额/Apply、HY2 enforcement、真实 systemd 部署或存量连接全断。详情见 [STATUS](../core/STATUS.md)。

`/work/xui` 与三份指定备份已核对存在；旧 `afd7` intake 已缺失，`3bfa` intake 后再查已缺失，来源未核实，本任务未删除或重建。禁止用历史保存要求冒充当前目录存在。所有保全边界、已授权删除范围和后继规则见 STATUS、USER_REQUIREMENTS 与交接。
