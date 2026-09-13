# Supervisor 执行提醒

正式职责、模型和并发只认 [DELIVERY](../core/DELIVERY.md)，启动与交接按 [Supervisor 路由](../routes/SUPERVISOR.md)。

## 当前要求

- 实现细节不清楚时，先仔细审核相关参考源码，结合 XUI 自主选择最合适实现；重大冲突才问用户，不反复上交普通技术选择。
- 用户批准的旧 Bundle 与旧 A/B 状态/查询迁移已交付。失败恢复、整个数据库、物理旧文件删除不在批准内；其他业务删除按说明/确认规则处理。
- 中心保存并显式 Push，节点唯一运行配置；节点额度独立、用户额度跨节点。离线继续服务和已下发限制，恢复补账并同步，接受可能超额；产品细节只认 PRODUCT。
- Supervisor 保持轻量：管理 Reviewer/PM、用户裁决和全局冲突，核对高层闭环。PM 管理 Worker、独立验收、返修、合并并收口。每个 Role 维护自身文档、任务与相关索引，派遣明确路径、环境、模型、验证和交接责任。
- 只用 fresh Role/Git/GitHub/catalog/代码事实调度，不按旧 STATUS 或历史报告恢复任务；Zcode 未启用。

## 当前进展与交接

Supervisor `01a09948-5140-7d81-b776-dc265f309646`（capi，assigned `851f/xui`）因跨 PM/多轮状态混用风险已冻结新增 Function，原派两次 PM06 均已自然完成；没有待返回 PM 或 Active Worker。C17-F02 #1212 与 C17-F06 #1216 已合并，分别通过 PM 独立真实 Core 验证。完整证据、限制及可复制提示见 [正式编译交接](../core/SUPERVISOR_HANDOFF_2026-09-13_COMPILER.md)。

任务通知、wait/list 与最后 PM 归档请求无回执，`01a09968-9414-7fa2-a64a-15f21d6d2724` 的归档结果尚未确认，干净 `6f98` 保留；其正式 rollout task_complete/最终回复及 GitHub 收口均已核对，不恢复产品任务。尚未创建继任，本任务保持可恢复；继任 fresh 核对 PM 归档后回报并归档本 Supervisor，保全 `851f` 并持续推进。

已交付：持久身份→实际入站 JSON/精确映射→真实 VLESS 移除，以及显式地址→真实本地管理 API 片段。完整 C17-F01/raw-patch 后映射与 API 规则核对、C23-F09 同次产物/资格、revision/Bundle/Apply 和 Agent composition 仍缺，运行确认 writer 仍缺可信 revision 来源。测试不代表完整资格/配额/Apply、HY2 enforcement、真实 systemd 部署或存量连接全断。详情见 [STATUS](../core/STATUS.md)。

`/work/xui` 与三份指定备份已核对存在；旧 `afd7` intake 已缺失，`3bfa` intake 后再查已缺失，来源未核实，本任务未删除或重建。禁止用历史保存要求冒充当前目录存在。所有保全边界、已授权删除范围和后继规则见 STATUS、USER_REQUIREMENTS 与交接。
