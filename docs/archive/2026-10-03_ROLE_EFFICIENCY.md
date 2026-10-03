# Role运行效率复核与优化

用户直接授权的框架维护任务[#1807](https://github.com/wcyws/xui/issues/1807)。执行规则仍唯一见[DELIVERY](../core/DELIVERY.md)，会话操作见[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)，Git收口见[GITHUB](../core/GITHUB.md)。本页只保存用户原文、观测和验证边界，不是第二套启动规范。

## 用户原文

```text
请监控一下从昨晚到今天的supervisor工作情况,  我昨晚让你优化了项目框架和各role职责/模型, 你现在看看是否符合预期, 还有哪些需要调整
```

```text
你按照优化思路继续优化, 尽量优化到位
```

对“合并后向当前Supervisor发送一次精确版本指令，由其沿原链通知PM并核回执”的确认，用户答复：

```text
允许，沿原链同步并核对回执
```

## 固定范围与观察

2026-10-03 09:15北京时间快照，main为fa5a57da。核实际GitHub、唯一消息箱、相关Supervisor/Reviewer会话及归档列表；未复跑产品验收或读取其他Worker未提交diff，不称全仓审核。

- [#1782](https://github.com/wcyws/xui/pull/1782)、[#1790](https://github.com/wcyws/xui/pull/1790)、[#1794](https://github.com/wcyws/xui/pull/1794)、[#1798](https://github.com/wcyws/xui/pull/1798)、[#1802](https://github.com/wcyws/xui/pull/1802)已合并，分别形成Node Apply、中心Push、网页Push、Draft与Client/Binding真实能力。相关PM/Worker生命周期有持久证据。
- 两任已结束Supervisor分别有39、38条commentary，其中多条只是没有新事件仍在等待；现任也重现。600秒inotify与status/回执过滤已经存在；宿主仍要求续等及进度输出，仓库不能覆盖该约束。工具阻塞不等于整个会话零token或完全静默，不以加长等待、替换系统提示或改模型声称解决。
- 四轮Reviewer约27、30、36、43分钟，存在真实跨域判断，同时多轮比较相近候选。不能把全部耗时算浪费；按fresh变化复用依据，避免每次换任从头选题。
- 四个产品PR后分别有#1792/#1796/#1800/#1804全局文档PR；[#1805](https://github.com/wcyws/xui/issues/1805)已开始把相关全局事实授权进产品PR，本轮将该做法与既有GITHUB规则闭合。
- PM07合并至delivered约46分钟，需原thread精确interrupt/resume；后续PM16两轮与PM04约4、6、11分钟自然收口。前者不能因active/error=null判健康，后者也不证明所有任务无停滞。
- 创建结果抽查：Supervisor Astra/medium；已交PM和Reviewer Sol/max；Worker Sol/high、xhigh、max；当前PM10 Astra/medium。未见超出授权矩阵，不据一次停滞改变模型。未取得完整token账单或模型A/B，不量化节省比例。

原始取证入口：项目`.local/supervisor-20261003/role-framework-review.md`、各轮Reviewer结果/创建/自然终态文件、消息箱及App归档记录；本轮检查材料在`.local/role-optimization-20261003/`。持久验证结果和发布事实归#1807。

## 修改与验证边界

本轮仅改Role canonical、操作、Git规则、两个route和本页索引；PM03 README只替换已合并#1304仍待集成/停派的陈旧指令，未将其余2026-09-14产品观察冒报fresh。

PM08/PM10 README旧Push/Apply描述在#1805的在途授权范围，继续由PM10单写；不与产品分支并写，不重启accepted角色。本维护任务不接管SUPERVISOR，不中断/重建在途PM/Worker，不改业务代码、工具实现、用户全局配置或模型矩阵。验收保留完整合同、fresh排重、独立关键路径、文档同步和真实生命周期。

验证：现有23项消息箱测试通过；8份变更文档的310个本地链接/锚点及diff-check通过；模型/权限/Session规则段与基线逐字一致，产品/工具源码无变更。独立Standards和Spec双轴复核发现并修复一处Supervisor route旧恢复条件冲突，补审bdf6f045后均无剩余可操作问题。

独立需求复核还推演了七项情景：换任但依据未变复用比较、新provider/owner冲突定向判断、有证据的收口停滞原链恢复、纯超时继续等待、必要全局事实同产品PR、不因产品完成固定换任、宿主进度不触发额外操作，均能按当前规则给出相容动作。这是隔离判断，不是实际生产长期表现或模型A/B；运行宿主的静默限制仍存在。精确发布、在途实际取版与资源收口结果见#1807。
