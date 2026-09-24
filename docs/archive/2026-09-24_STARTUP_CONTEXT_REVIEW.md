# XUI 通用启动文档精简证据

用户要求本任亲自减少Supervisor/PM等Role启动上下文，删除过时/错误/重复内容，保留重要边界，不整理业务细节。
[原文](2026-09-24_USER_SUPERVISOR_WORKFLOW_TAKEOVER.md)；交付 [#1407](https://github.com/wcyws/xui/issues/1407)/[#1408](https://github.com/wcyws/xui/pull/1408)。
本报告是按需验证证据，不加入启动必读。

## 实际范围

本任直接整理15份原有通用文件，现行规则正文核对全文；历史索引核对相关条目，不展开全部历史原文：docs入口；USER_REQUIREMENTS/USER_DIALOGUE/SUPERVISOR_REMINDER；archive索引；
三个Role route；DELIVERY/GITHUB/CODEX_ROLE_WORKFLOW/ARCHITECTURE/STATUS/ZCODE_COLLABORATION；项目交付skill。
测量组合不包含本轮新增原文记录和本报告，精确文件集合见下方测量说明。
另14份Worker task只读并替换通用启动句，其余内容逐字保持，不能据此声称全文业务审查。
PRODUCT及必要Reference/旧文档治理原文用于核对来源，未重新审查或改写业务合同。未派文档子agent，未运行产品测试。

删除重复的Role/最小原则/同步/交接正文和旧接管“当前”指令；USER_DIALOGUE缩为查找入口，archive保留唯一历史清单。
阶段规划和纵向分工原文完整移至[阶段附页](../core/DELIVERY_STAGES.md)，不再随Role规则每次加载。
项目skill只导航，不再带另一套启动清单。工具操作、Zcode发布字段、产品spec按动作/主题读取，相关完整合同仍为执行前必需。

## 上下文测量

以精简前 `38475363` 为固定基线，使用 tiktoken `o200k_base` 统计Markdown正文；这是统一编码估算，
不是当前模型实际计费或整个会话占用。均不含系统/开发者提示、外部记忆注入、工具输出包装、任务合同、PM领域README及业务源码。
旧列按本轮接管使用的通用全文组合展开，新列按新的必读路径取全文或指定章节，条件操作另计。

| Role | 旧通用读取组合 | 新通用必读（约） | 降幅（约） |
|---|---:|---:|---:|
| Supervisor | 46,118 | 7,500 | 84% |
| PM | 45,863 | 7,300 | 84% |
| Reviewer | 30,516 | 5,600 | 82% |
| Worker | 29,416 | 5,200 | 82% |

旧共用组合为README、USER_REQUIREMENTS、USER_DIALOGUE、archive索引、DELIVERY、GITHUB；
Supervisor另含route/reminder/整个STATUS/Zcode/操作手册，PM另含PM_INDEX/整个STATUS/Zcode/操作手册，Reviewer另含自身route。
新共用组合只有README/USER_REQUIREMENTS/DELIVERY；Supervisor加route/reminder及STATUS指定三节，PM加route及STATUS协调节，Reviewer加自身route。
Worker还必须读自己的完整冻结任务，PM还必须取得本领域完整适用合同，不能用表内数字作上下文硬上限。
开始Git操作另读约1.4k token的GITHUB；创建/恢复Role按操作手册相关章节（全篇约3k）读取；自然Zcode工作按对应职责取章节。
15份测量文件（上述旧组合的并集再含ARCHITECTURE、项目skill）连同新增阶段附页，正文合计约54.0k→36.4k；
差值主要为真去重，未读业务状态和阶段原文仍完整存在，故不能把启动降幅说成所有文档删除比例。

## 信息保留核对

| 决策情境 | 必达的有效来源与核对结果 |
|---|---|
| 谁可以管理Worker、终验/合并产品 | DELIVERY责任矩阵必读；PM独占，Supervisor不越级；自身文档合并例外在GITHUB |
| 模型、权限、用户环境和并发 | DELIVERY保留当前矩阵、显式实际turn核验、完全访问/never、自有环境、5槽/2PM/每PM1Worker |
| 原任务idle、创建回执不明、额度中断 | DELIVERY生命周期与GITHUB恢复规则；不重复创建、不以idle判失败、额度“继续”恢复原链 |
| shared cwd、detached Worker和保全资源 | DELIVERY+STATUS指定保全章节；分配者与写权限分离，归档不等于清理共享根 |
| 持续推进、上下文污染与交接 | Supervisor route必读；冻结新增派遣、等已派PM最终返回、默认自动/明确手动例外、继任归档 |
| 删除业务代码、Reference及最小验证 | USER_REQUIREMENTS必读；确认规则与已批准精确范围仍在，实际Reference先于普通技术提问 |
| 在途角色取得文档和领域ownership | DELIVERY必读并指向GITHUB动作；及时发布、fetch/read/集成及精确回执，不只通知 |
| current冲突、产品合同或历史依据缺失 | README权威顺序与补读规则；适用完整合同必须取得，archive只在需追溯时查 |
| Zcode已启用、谁发布/验收、禁止任务 | REQUIREMENTS/各route→协议按职责入口；协议正文完整保留，不把旧停用记忆作当前规则 |

以上为本任逐场景阅读核对，不是另一个模型的独立执行测试，也不保证未来不会发生执行遗漏。

## 结构与保持验证

- 扫描仓库Markdown本地链接/锚点，忽略代码示例中的泛型调用和外部URL；没有失效本地目标或新增坏锚点。最终数量见Issue收口回执。
- 14份task与基线比较，仅批准的启动字符串变化；PRODUCT字节不变，STATUS业务能力/缺口/既有保全正文不变。
- 阶段规划正文原样移动；ARCHITECTURE业务/依赖正文保持，仅加读取提示和删除重复通用风格段。App Server代码示例与已有用户原文块字节保持。
- 项目skill通过skill-creator的quick_validate；git diff --check通过。没有产品、catalog、migration、依赖或业务测试变更。
- 旧任务中的“当时实际读了哪些文件”、历史原文和实际模型证据保留，不把事实记录改写成新的启动规则；新的执行路径只认README。

本机临时测量/检查脚本与替换清单在本任务 `.local/supervisor-20260924/`；不是项目硬gate或新必读资料。
XUI专用旧memo校正已按记忆维护机制提交小型更新备注，指向仓库canonical并要求移除过时模型/并发/Zcode/手动交接指令；
没有直接改写全局记忆库或其他项目。记忆服务是否已应用该备注不是本报告可证明的事实，外部自动注入成本也不计入本表。
