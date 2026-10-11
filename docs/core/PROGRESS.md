# XUI 项目进度

最近核对：2026-10-11（北京时间）。产品基线为 `1ee225b41e50a41315ed980e507136b5ff9ebd7a`；[产品 PR #2010](https://github.com/wcyws/xui/pull/2010) 已合并，核对时本地 HEAD 与 GitHub main 相同。

**核心保存、编译、Push、节点应用链已有真实运行证明；完整 P0 尚未闭合。** 当前可复算的是下列限定能力覆盖和近期交付数量，没有逐项验收全部 P0，也没有剩余工作估时，因此不提供 P0 总完成率或剩余工时比例。原加权评分缺少可重复依据，继续撤去。

完整目标取 [PRODUCT 的 P0 范围](PRODUCT.md#p0-功能)，证明边界取各原任务，最新能力与缺口取 [STATUS](STATUS.md#尚未闭合的主链)。

## 可复算的限定能力覆盖

| 统计项 | 已交付数量 / 分母 | 来源与证明边界 |
|---|---|---|
| P0 入站本地创建、同节点及跨节点复制 | 2 / 2 种：VLESS、Hysteria2；种类覆盖 100% | 分母为 PRODUCT 的两种 P0 入站；[创建](../pm/PM16/workers/inbound-create-form.md)、[本地复制](../pm/PM16/workers/inbound-copy-form.md)、[跨节点配置及 Binding 复制](../pm/PM15/workers/cross-node-inbound-copy.md)已有保存、重开及 Compile 证明。不是全部字段或网络效果的完成率 |
| P0 出站本地创建、同节点及跨节点复制 | 6 / 7 类；种类覆盖 85.7% | 分母为 PRODUCT 的七类出站。Freedom、Hysteria2、WireGuard、SOCKS5、HTTP、Blackhole 已交，[创建](../pm/PM16/workers/outbound-create-form.md)、[本地复制](../pm/PM16/workers/outbound-copy-form.md)、[跨节点复制](../pm/PM15/workers/cross-node-outbound-copy.md)接原保存/Compile。内部 VLESS 未纳入这些操作；WireGuard 表单不证明 WARP 注册/运行已闭合 |
| 保存配置模板 | 3 种载体：单入站、单出站、整份 Node 配置 | [两 P0 入站](../pm/PM15/workers/inbound-templates.md)、[六类出站](../pm/PM15/workers/outbound-templates.md)、[整份 Node](../pm/PM15/workers/node-templates.md)已接 CRUD/版本/显式实例化；[已有配置替换](../pm/PM15/workers/node-template-replace.md)限全 Binding 空。不是完整模板行为完成率 |
| 静态导出 | 3 种格式：raw 链接、Base64 订阅、单连接 Xray JSON；另有多 Client ZIP | [共享来源及 raw](../pm/PM15/workers/static-links.md)、[整体订阅文件](../pm/PM15/workers/subscription-file-import.md)、[native JSON](../pm/PM15/workers/xray-client-json.md)、[ZIP](../pm/PM15/workers/all-clients-export.md)已有真实消费证明；两 P0 入站按受支持参数子集生成，[VLESS RAW/WS/gRPC/XHTTP](../pm/PM15/workers/vless-transport-links.md)保持各自限制。ZIP 是打包方式，不另算客户端格式 |
| 未闭合的主要后续领域 | 6 类：Relay、证书签发/续签、WARP、运维写操作、完整备份恢复、DD/重装 | 来自 [STATUS 后续领域](STATUS.md#尚未闭合的主链)。部分内部能力已存在，不能把六类都视为从零开始，也不能据数量估剩余工时 |

以上分母取当前产品列举的协议种类，数量取已合并任务的明确操作范围；源码中的创建选择、模板载体和导出格式已核对。各行统计对象不同，不相加、不加权为项目总百分比。

## 自上次进度基线后的交付

原进度基线为 PR #1966 / `f739333de26310e776dd8af2f67f178efc4ddadb`（北京时间 2026-10-09 07:59:56 合并）。截至本次基线，新增 **16 项产品交付**：

| 能力组 | 产品交付数 | 已合并 PR |
|---|---:|---|
| 静态链接、传输扩展、订阅文件、native JSON、ZIP | 5 | #1979、#1981、#1983、#1985、#1987 |
| 单出站/单入站/整份 Node 模板、Node Clone、显式模板替换 | 5 | #1989、#1991、#1994、#1996、#1998 |
| 普通出站删除、Node 编辑、凭据认证失效、凭据编辑/删除、未使用 Node 删除 | 6 | #2000、#2002、#2004、#2006、#2008、#2010 |

计数方法：查询该时间窗的 merged PR，逐项区分产品交付与文档整理；独立 catalog 同步 #1992 及五项全局文档 PR 不计入16项。这里统计新增交付结果，不表示增加了16个百分点，也不据交付速度预测剩余日期。

## 能力依据与主要剩余项

- 核心主链：[STATUS 的能力证据](STATUS.md#已有能力与证明边界)记录真实 Node onboarding/Bootstrap、网页保存/Compile/Push、节点单配置应用与有限运行确认、贡献入账/资格同步及显式 A/B reset。保存、编译、命令接受和实际运行保持各自含义，有限窗口外 unknown 保持真实未知。
- 管理与配置复用：Node/凭据编辑、无引用凭据删除、未使用 Node 受限删除、六普通出站删除、三种模板载体、有界 Node Clone 和静态导出已经合并。真实 Profile 来源、完整协议转换、内部 VLESS 完整编辑/Copy、带 Binding 模板覆盖、直接历史部署和其余 Node/Agent 管理入口仍缺；依 [PM16](../pm/PM16/README.md)、[PM15](../pm/PM15/README.md)及对应 owning PM 合同判断。
- 流量与状态：自动周期、持久同步/执行展示、完整 snapshot latest/history/applied 和 rich Task 日志/stream 尚未闭合。本次查询时，[#2011 节点最近完整观察与正常详情](https://github.com/wcyws/xui/issues/2011)处于任务推进中，未计已交付；该任务不涵盖完整历史图表或 rich Task。
- 扩展与运维：上述六类主链仍未闭合，来源为 [PM11](../pm/PM11/README.md)、[PM12](../pm/PM12/README.md)、[PM13](../pm/PM13/README.md)、[PM14](../pm/PM14/README.md)及 STATUS；证书安装/读取、只读系统/内核入口、SQLite 备份 Artifact 等局部成果不等于整链完成。

本次核对 current 产品范围、已合并能力、实际选择项及已有 PM 亲验记录，没有重新运行或验收全部产品合同。运行证据的具体输入、环境及限制仍取各原任务。

## 使用与维护

回答当前进度前核本页日期/基线及其后实际交付；有变化就更新同一页和必要来源，未重新核对时明确使用的最近事实日期。不得从历史交接或记忆继承旧分子作为当前进度，也不在每次汇报中重复已失效的百分比。

旧覆盖表及明细已退出文档树；需要核历史计算时定向查 Git 历史，不再保留一份可被误用的当前入口。active catalog 的 Function 数及 points 只是合同规模，不证明实现覆盖；Function、PR 数及上述种类覆盖均不能代替用户流程完成率。
