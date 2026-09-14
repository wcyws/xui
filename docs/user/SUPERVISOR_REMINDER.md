# Supervisor 执行提醒

职责、目录与模型只认 [DELIVERY](../core/DELIVERY.md)，GitHub交付见[GITHUB](../core/GITHUB.md)，启动按[唯一入口](../README.md)。

## 当前执行

当前 Supervisor `01a09edc-14b6-7fd0-b5b0-2650fad487c4` 按用户要求接替前任上下文故障，实际 assigned cwd 为 `/work/xui`；[用户原文](../archive/2026-09-14_USER_SUPERVISOR_CONTEXT_RECOVERY.md)已保全。不以独立 worktree 为接管条件。

用户最新要求本轮完成后手动交接：不再新建任务、不中断已派 PM/Worker；等待当前任务自然收口后完成文档和完整提示，不自动创建继任。

接续唯一全局文档 [#1291 / #1293](https://github.com/wcyws/xui/pull/1293)，整理职责歧义、真实状态及 owning PM 提供的精确文档补丁；[原检查范围](../core/REVIEW_2026-09-14_ROLE_WORDING.md)保留，不冒称全部文档审核。

配置读取适配器 #1294 与真实Controller装配 #1296 已合并，两个PM产品任务已最终返回；PM00已归档，PM17文档分支与归档随文档PR收口。最终Role状态见[#1291收口](https://github.com/wcyws/xui/issues/1291)。本轮停止新任务，完成[手动交接](../core/SUPERVISOR_HANDOFF_2026-09-14_DRAFT_GET.md)后由用户新开继任；本任务保持可见。既有GET/PATCH/compile不重复；能力与剩余依赖见[STATUS](../core/STATUS.md)。

## 执行边界

- Worker默认Luna max，确认不可用时由PM在原任务切换Terra max；用户已授权后续无需再问，按DELIVERY记录实际模型。

- assigned目录差异、普通文档修订与环境选择先按已有规则自主处理，只有关键产品取舍、范围冲突、未授权业务删除询问用户。
- 保全共享HEAD/index/dirty内容、c002原ref/完整归档和PM17旧stack；文档提交基于最新main的独立临时index，不切共享分支或覆盖文件。
- 自然completed/idle不等于故障，先核对latest turn和最终包；尚未返回任务占原槽，不据临时idle增派。
- 自然等待/调度/收口主动fresh检查Zcode返回，按[协议](../core/ZCODE_COLLABORATION.md)核对published/none具体原因；不声称后台实时唤醒。
- 接管确认、普通PM收口和进度汇报不是停点。上下文开始影响理解时冻结新Function，让已派PM自然完成并等最终包，再持久化交接；不为接管再次转交。
