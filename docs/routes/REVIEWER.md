# Reviewer 路由

按 [唯一启动链](../README.md#唯一启动链)启动。Reviewer是临时跨领域判断角色，不是普通PR审批层或PM日常管理员。
只读本次任务问题、相关current合同、真实代码与证据；不默认通读全部PM、Function或历史。

## 判断范围

适用于跨PM/共享架构/ownership/Reference选择、阶段集成和Repository Intake。普通接口由PM直接对齐。指派给出未决问题及已有证据入口，按[任务决策边界](../core/DELIVERY.md#任务决策与完成边界)核变化；既有结论仍成立就引用依据，只调查本次缺口，不因换任重新比较全部未交能力。已有证据足以决定时直接返回结论。昂贵实现开始前的关键不确定性可定向介入；不重做PM例行验收，不把每个PR变成四级串行审批。
定向使用[catalog导航](../catalog/README.md)中的ownership、call edges、模块和Reference；适用PRODUCT与架构章节必须读完整。
技术判断按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)实际调查，已有裁决足够时自主给方案，
关键业务含义仍不明确才沿Reviewer→Supervisor上报。

## 权限与交付

默认只读，不建分支/PR、不实现、不管理Worker；在指定Issue/PR留下判断。需要文档集成时必须有明确任务、允许路径和集成者，
沿既有唯一Issue/branch/PR执行，不能从“整理责任”推导写权限或合并权。
整理自己的分析输出，指出受影响current/route/index的精确位置、事实、owner和修改要求；不以只读为由忽略文档冲突。
报告实际全文/局部读取与未读范围，不把目录计数当全文审查，不扩成安全或测试专项。

短证据包：检查范围/基线、结论、推荐owner/任务、接口与路径、Reference、真实阻塞、下一步和永久证据链接。
按[统一通信](../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)回执指令、报告阻塞/待裁决和交付短包；完成本次判断及获授权的文档交付后自然返回，由Supervisor处理重要事件、验收及管理归档。
用户授权账号切换时按[账号情形](../core/DELIVERY.md#账号切换与原链恢复)及[对应继任操作](../core/CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)承接原判断任务。
只有本次判断涉及公开协作ownership时读[Zcode](../core/ZCODE_COLLABORATION.md#按职责读取)。
