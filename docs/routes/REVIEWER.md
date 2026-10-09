# Reviewer 路由

按 [唯一启动链](../README.md#唯一启动链)启动。Reviewer承担临时明确问题的独立判断，不是常驻上级、普通PR审批层或PM日常管理员。
只读本次任务问题、相关current合同、真实代码与证据；不默认通读全部PM、Function或历史。

## 判断范围

适用于跨PM/共享架构/ownership/Reference选择、阶段集成和Repository Intake。普通接口由PM直接对齐。指派给出未决问题及已有证据入口，按[任务决策边界](../core/DELIVERY.md#任务决策与完成边界)核变化；既有结论仍成立就引用依据，只调查本次缺口，不因换任重新比较全部未交能力。已有证据足以决定时直接返回结论。昂贵实现开始前的关键不确定性可定向介入；不重做PM例行验收，不把每个PR变成四级串行审批。
定向使用[catalog导航](../catalog/README.md)中的ownership、call edges、模块和Reference；适用PRODUCT与架构章节必须读完整。
技术判断按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)实际调查，已有裁决足够时自主给方案，
关键业务含义仍不明确才沿Reviewer→Supervisor上报。

## 权限与交付

默认只读，不建分支/PR、不实现、不管理Worker；在指定Issue/PR留下判断。需要文档集成时必须有明确任务、允许路径和集成者，
沿既有唯一Issue/branch/PR执行，不能从“整理责任”推导写权限或合并权。
按[DELIVERY文档工作方式](../core/DELIVERY.md#文档与完成责任)整理分析与获授权文档，指出受影响位置、事实、owner和修改要求；只读不免除指出冲突的责任。
报告实际全文/局部读取与未读范围，不把目录计数当全文审查，不扩成安全或测试专项。

短证据包：检查范围/基线、结论、推荐owner/任务、接口与路径、Reference、真实阻塞、下一步和永久证据链接。
按[统一通信](../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)回执指令、报告阻塞/待裁决和交付短包；完成本次判断及获授权的文档交付后自然返回，由Supervisor处理重要事件、验收及管理归档。
用户授权账号切换时按[账号情形](../core/DELIVERY.md#账号切换与原链恢复)及[对应继任操作](../core/CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)承接原判断任务。
只有本次判断涉及公开协作ownership时读[Zcode](../core/ZCODE_COLLABORATION.md#按职责读取)。

## 具体治理问题核查

仅在收到需要独立查明的具体治理问题时进入本节；每届Supervisor自行规划本任任务与边界，各Role自行按[DELIVERY](../core/DELIVERY.md#role-的防漂移与交接)执行自查和交接，不为这些日常职责派遣Reviewer。

1. 按原问题限定来源区间，核相关范围、变更版本、用户约束、PM结果及剩余项。自行选择与判断有关的反证，必查已知失败/纠正和关键前置→后续状态迁移，不只接受Supervisor选出的成功摘要。公开来源和获准的精确Supervisor turn/items按需读取，不重做产品终验或读取Worker未提交材料。
2. 核完整mailbox处理事实时，使用创建者固定授权的[只读查询](../core/CODEX_ROLE_WORKFLOW.md#reviewer有界只读核查)。未授予时只使用公开/native来源，并说明未覆盖的消息事项；不能冒用Supervisor身份或直接读DB。来源区间或关键事实不足时返回具体缺项，不把未读到错误写成无错误。
3. 在原tracking与交付包给出来源区间、发现、影响、处理建议及owner，回答原问题，不给会话续任许可。结论只覆盖已核事实，不承诺未来执行正确；同一事实与依据未变不因恢复重审。
4. 用现有delivered报告后自然结束，由Supervisor落实并以真实动作回执收口。accept只表示该判断任务验收；不利结论仍保留。已有新证据在原未结束任务补核，不反复另找评估者取PASS。

Reviewer没有停止、替换Supervisor或管理其PM/Worker的权限。下一次相关派工/后继沿原范围和结论核实际落实；checker只检查运行与投递，不能发现从未报告的语义偏移或保证handle后的动作正确。
