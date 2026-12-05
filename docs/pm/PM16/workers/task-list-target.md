# 从任务清单识别目标与状态并回访

[Worker #2392](https://github.com/wcyws/xui/issues/2392) 直属 PM16-2374，C29-F17。原 #2386 以 5b49e420 合入。PM 在该产品双宽实测已看到 /tasks 的 node.onboard、长 node_id 及 390px 要横滚才见状态/打开；旧证在 /work/xui/.local/pm16-2374/credentials-next/pm-final/ui-{1440,390}/page-tasks.png，仅使用公开安全截图。用户在意具名对象、当前业务状态和下一步。主管 sup6917-task-list 将 PM 本任有界延长到此单页修正合入。此页直接承接同一真任务与公共模板的两宽失败，权限、深链和原件保全已核；若需要扩大范围或历史目标语义冲突提前重核。

从正常嵌入中心主导航进入「任务记录」。用 1Panel 283ce138 的 node-drawer 清单、TableOperationActions 和本项目的行/卡、主次动作：桌面及 390 首屏内无需水平滚动可读真实任务的中文类型、目标节点名称/地址、当前状态和打开入口。列表保留可用的进度/时间，细节按需展开；明确目标和当前/历史身份来源。只有可从真实已保存安全节点来源匹配原 node_id 才给名址。缺失/已移除不能猜目标；无目标的中心任务不冒节点。列表节点读取失败或部分缺失时保持任务独立可读。点击实际行进入精确 task_id，事件、日志、详情原标识、可收藏和历史列表外深链保持，关闭/返回仍能找回对应清单。保持原权限、结果和其他消费者的标签含义；仅按真实业务语义表达，不把“已受理”当已完成。

允许 web/src/pages/TasksPage.tsx、web/src/components/taskLabels.ts、web/src/styles.css 中本页规则、web/src/pages/TasksPage.test.tsx、web/tests/TasksPage.component.test.mjs。PM 维护本合同、PM16 README 与 tracking。直接 provider 为 useTaskRecords、useTaskEvents、当前 ApiClient 的 Node 安全读取；查看 TasksPageView、LiveTaskDetails、既有 useSystemNodes 及相关调用后选择最短实现。参考实际快照源码/官方图在 /work/xui/.local/pm16-2374/ref，保许可。DO NOT 接触现场或已收回的 .7、原库/配对/用户环境，独立 virtual 身份和 SQLite，只有 local loopback。工作区由 PM 在 .worktrees 分配，单一 detached 提交。无新增 Worker 分支或助手；PM 为唯一集成人。原 W 已 accepted/archived。

按 docs/README 启动，本文件为 Worker route；读 PRODUCT 产品定义、ARCHITECTURE 的 Task 与 /nodes、PM16 原 Tasks 领域合同 c29-f17-tasks-page、DELIVERY 适用章节与 CODEX_ROLE_WORKFLOW 回执/报告。创建后首报取版和区间；首个真链给 checkpoint。提交可运行成果和最小复跑材料到 /work/xui/.local/pm16-2374/task-list/worker，独立新库为在册节点产生真实原 Task、保留已移除节点/未知目标历史与无节点种类，说明预设夹具来源。1440/390 从实际页面核首屏、精确 task_id 和原记录、原事件/日志、返回清单与持久历史，保留截图与原始结果。PM 用另一新库和构建独验，最终合入并交主管/PM00。到实现/材料可交清就 delivered；跨页/权限/长期上下文承压沿 PM 处理。

## PM 独立验收与复走

Worker #2392 取得 f28152ae，交付 6fc73895。PM 在本分支实际集成后发现既有探测卡、线路任务按原 ID 读取的「任务事件」区域缺失，独立浏览器报超时。集成提交 8fd0e0e2f2aa6ec566fab6249a162c52ea08f850 恢复该区域，并将旧记录的 success 在清单显示为「成功」。独验二进制的 Go 构建元数据指向该提交，工作树 clean。产品 PR [#2393](https://github.com/wcyws/xui/pull/2393) 接在 [#2386](https://github.com/wcyws/xui/pull/2386) 之后，含 PM15 表单合入 e0640e2b。

1. 从嵌入中心主导航打开「任务记录」。1440 桌面表格、390 手机卡片均在首屏看到「接入节点」、当前名称和 SSH 地址、失败状态和「查看详情」。手机独验首行按钮 x=307、宽 56，原版按钮所在列从 x=1254 起。当前名址按安全清单中的原 node_id 匹配。
2. 点该行「查看详情」，与接入 POST 202 的原任务 ID 核对，展开「详细日志」逐条读取；关闭回到清单的原按钮。详情保留任务和节点原 ID、原始数据与事件；可新窗口打开或直接收藏。另两库验证了浏览器后退及同库重启后从收藏打开已超出最近 20 条的原任务。
3. 删除登记后，清单显示「当前清单无匹配节点」，详情保留原节点 ID 和历史日志。未知目标同样按原 ID 读取。无节点的中心任务显示「未关联节点」。读取节点清单失败时仍可按原 Task 打开详情，刷新可重读。按任务与日志全行核对前后相同。

独验仅用回环中心与虚拟身份。PM 自造库通过实际接入创建两条原任务并正常移除其一；独立预置的未知目标和中心历史只用于读取。PM 在同一最终构建另起两库复跑 Worker 的每宽七次读回，含生产用户流量重置形成的无节点任务。PM 首次按物理删除检查节点行的错误假设、首次候选事件入口回归及两者的修正记录均保留。两份直接组件测试、Task 事件合同和生产构建通过。

PM 证据根为本机 /work/xui/.local/pm16-2374/task-list/pm。自造夹具复走命令为 `python3 run.py /绝对路径/web/xpanel-controller 新目录名`（在证据根运行）；final/tasks-1440.png、final/tasks-390.png、final/bounds-*.json、final.log 为独验证据；supplement-1440、supplement-390 的 result.json 和 SQLite 对照为补充。生成的库与测试密钥限原受控目录。发行取 PR 实际合入的 main SHA，见 #2374 与发行 #2389 的交付回执。
