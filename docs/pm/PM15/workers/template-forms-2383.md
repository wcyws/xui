# 从保存来源建立模板并在所选目标保存草稿

直属 PM15-2375，#2383 → #2375/#2373。实际办理从模板清单新建、切换来源/类型/成员、保存与清单重开，到“使用此模板”、选择/切换目标、手改及明确保存，最后打开所选目标草稿。Xray 本地添加入站的标签/端口与目标草稿共用同类依据，一并办理。前两段 #2380/#2382 已合入。

用现有 TemplatesPage、TemplateView/REST → TemplateService 当前独立 snapshot/version → 原实例化事务和目标 draft。核 C29 配置模板及 Xray 编辑、C08 模板服务、C10 草稿。PRODUCT 中心运行与交付裁决、ARCHITECTURE 的 #1988/#1990/#1993/#1997/#2119 和原 Worker 合同直接控制快照、覆盖及路由语义。来源由人选，名称来自已选成员 tag 或节点别名，预填可编辑，更新保留已存名称并使用可验证的已选对象。切换刷新自动建议，人工输入（含清空）优先；不能把上个对象的映射、过时响应或已变版本源当作模板快照。标签用真实模板/成员或现有命名习惯，并与目标保存及保留的引用核冲突。入站端口按实际依据建议，区分草稿未占用与运行监听；无法确定则给灰例。整机 API 取合适的实际配置，可改；无需读取真实私料。由人决定目标、映射、覆盖、协议及安全设置。保持原未配置目标/覆盖确认、后端拒绝、GET 初始化、显式中心保存和另行下发的语义。

参考 1Panel 官方 283ce138 中文 frontend/src/views/container/template/{index.vue,operator/index.vue}、compose/index.vue、lang/modules/zh.ts。复用 XUI 已移植的清单、对象详情、独立表单和确认；按真实组件和 GPLv3 核复用来源，许可证在 web/src/LICENSE.1panel。用户原话为可推导的值放框内、无法推导给灰例、手改优先。只用自造数据；保全所有旧库/配对、用户 Docker、试用、.6 及现场，不接真实私钥，不建 VM。用户的删除规则适用。

允许 web/src/pages/TemplatesPage.tsx、web/src/features/xray/InboundCreateEditor.tsx、二者本结果专用的辅助成员与相关测试、本合同实证段。禁止跨入共享 CSS、NodesPage、SSH 凭据或改后端。PM 管理原分支上唯一 PR、README、独验和余项。Worker 单写 /work/xui/.worktrees/w15-template-forms-2383，detached 于本合同提交，返回单一 commit、真实生产嵌入浏览器路径和复跑材料。验证桌面及 390，切换 source/target、自动/手改/空态、保存重开及实际目标 SQLite；区分源、目标、模板和运行状态。确保目标变化清原映射，保留原替换确认。仅同一目标任务；到上述可交付、跨 owner、秘密或来源版本含义不清时按 DELIVERY 复议，给出证据。Worker 模型沿本事务跨层判断选 Astra medium，never/全访问；消息箱原工具，直属 PM15-2375。
