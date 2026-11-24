# 全中心简体中文界面与节点工作区

用户要求「还有整个UI都需要重做，我要的是简体中文」。本项由 [#2256](https://github.com/wcyws/xui/issues/2256) 唯一 integrating PM00-2256 集成，[Worker #2257](https://github.com/wcyws/xui/issues/2257) 直属该 PM，单写本工作树 web 前端源码、入口与受影响组件测试，不改 API 行为或部署脚本。PM 单写部署、文档、产品分支与 PR，负责从发布物亲验。Worker 使用 `/work/xui/.worktrees/w00-zh-ui-2257` 的 detached 基线，产品源 7d56105b，含本合同。所有 Git 和 wrapper 设置 gc.auto=0、maintenance.auto=false，fetch 使用 --no-auto-maintenance。

## 用户操作与本任结果

默认简体中文。将现有总览、节点、Xray 配置、客户端、模板、导出、部署、任务、统计、证书、系统这 11 个真实入口按业务分组，清楚显示当前页及节点上下文。重新组织导航、页面层级、数据与操作区及窄屏交互。首次进入总览和节点页能找到自建凭据、添加节点、SSH 信任与连接，后续初始化、调整配置、保存与应用各沿已有页面与后端。保留所有原有操作和真实持久化、Task、错误语义。各页面和嵌套面板的表单、按钮、表头、确认、校验、空/加载/成功/失败、状态、无障碍名称均采用自然中文。保留协议、数据字段真实值、用户内容、日志原文及技术专名。禁止全局 DOM 翻译覆盖用户数据。导出等已有能力的限度按真实状态展示。计划覆盖 C29 前端界面，引用 PRODUCT 的中心保存与节点应用、SSH/Node 与 DELIVERY 当前约束。

实读 3x-ui 固定 2730e4d 的 frontend/src/layouts/AppSidebar.tsx 与 internal/web/translation/zh-CN.json，以及 1Panel 固定 e7ef357 的 frontend/src/layout/components/Sidebar/index.vue，理解并采用适用实现、术语、当前路由及小屏行为，注明文件/commit/许可证/适配。现有 React 路由、表单事件、状态源、接口客户端继续复用。其他领域 #2250 的源、工作树、在用资源归原 owner。工作不依赖 #2250。

本任到提交可构建的完整界面、说明逐页/关键状态覆盖、提供真实浏览器截图与必要测试及向 PM 报告时结束。首个可运行导航与核心页面及时给 PM 可集成版本，其余继续；共享路径冲突、需改 API 行为、返修过大或上下文承压时按 DELIVERY 沿 PM 接续。私有校验根在本人 assigned/.local/，不提交凭据和测试数据。不得管理 PM tracking/分支/PR 或再委派。PM 使用生产发行物在干净浏览器逐页复核中文、窄屏和实际节点业务链。能力证据与生命周期留原 Issue 和 role-mailbox。
