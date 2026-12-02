# 从已保存模板到另一台节点的草稿
公共管理 #2342 / #2341，独立结果 [#2359](https://github.com/wcyws/xui/issues/2359)，C29-F09。PM16-2342 冻结、独验、集成和合并，一条实现分支 codex/pm16-template-workspace-2359。唯一 W16-2359 在 /work/xui/.worktrees/w16-template-workspace-2359 的 detached 合同提交实现，产品基线 2ef1995a。正式请求、实际配置及回执在原 role-mailbox，Worker 初配 Sol 6.2 max，此段有既有领域服务和明确业务界限。

管理员从一级「配置模板」到能按名称定位的已保存模板清单。参照 [1Panel 编排模板](https://github.com/1Panel-dev/1Panel/blob/e7ef35740ccd5ea026e091ee15168a2ba35ab923/frontend/src/views/container/template/index.vue) 的查找、点名称打开详情和独立操作，以及同版 container/compose 下从模板创建的交互；用 XUI 中文、原生数据和现有公共界面。清单到已选定义，再到指定目标办理一件事。识别类型、模板当前保存版本、来源节点与成员（整机只需节点）和保存来源时的草稿版本；不得从当前源草稿重造保存快照。目标选择后只显示本类型所需的真实参数与依赖，提交前能看清目标及影响。显式实例化即保存到中心目标草稿；从原结果重开该目标、核到实际新增成员。其他操作按需进入：原三种类型的创建、更新、删除，整节点的空目标与完整替换、确认与取消、已有依赖引用、错误、反馈和关联用户入口全部保留。

沿 TemplatesWorkspace、ApiClient 原模板 CRUD / instantiateTemplate、getDraftView、原 /nodes/:id/xray；直接 provider 见 internal/controller/templates 与 httpapi/templates。语义见 PRODUCT 的中心保存与节点应用、PM15 workers/inbound-templates、outbound-templates、node-templates、node-template-replace 对应合同。源草稿、既有实例、用户绑定、已应用修订与部署不随目标保存变化。遇版本或来源混用、部署/绑定变化、共享路由冲突或上下文负担及时交 PM 定界。允许 web/src/pages/TemplatesPage.tsx 和直接对应测试、直接涉及的现有路由/API/组件/公共样式成员；领域文档限本文件和本题实图。普通技术自行择优；领域行为变化先给 PM 具体 spec 与冲突。原页和深链、现有兼容业务保持。

在独立 loopback 新库、两台各自可辨认的测试节点从真实 UI 完成桌面和 390px 行为，保存可公开画面与可复跑材料，核来源、目标、成员、版本及无隐式下发。独立数据与程序放本人工作树 .local；公开图放 docs/pm/PM16/workers/assets/template-workspace/ 下分 Worker/PM。首次真实集成时报告结果或反证。固定提交与证据交 PM 后结束，PM 用另组输入独验并收口。用户整站最终需绿联空项目单 YAML 启动并从另一台设备管理；NAS/旧机是 PM00-2357 的现场。余页留 #2342 同岗后段，无批准债。
