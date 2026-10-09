# XUI 项目进度

最近核对：2026-10-09。生产基线为 `f739333de26310e776dd8af2f67f178efc4ddadb`；[最新产品 PR #1966](https://github.com/wcyws/xui/pull/1966) 已合并，本地 HEAD 与当时 GitHub main 相同。

**目前没有可复算的 P0 总完成率。** 已合并能力和缺口如下；原加权评分的类别权重、完成度及区间均无可重复评分依据，已撤去。当前不据 Function/PR 数量推算用户流程完成率，也不估计剩余工时比例。

完整目标取 [PRODUCT 的 P0 范围](PRODUCT.md#p0-功能)，证明边界取各原任务；没有逐项验收全部 P0，不给出新百分比。

## 能力依据与主要剩余项

- 平台/部署/流量：[STATUS 的能力证据](STATUS.md#已有能力与证明边界)记录真实 Node onboarding/Bootstrap、网页 Push/有限运行确认、贡献入账/资格同步及显式 A/B reset。自动周期、持久同步状态、完整快照和任务日志展示仍缺；有限窗口外 unknown 保持真实未知。
- 配置：[PM16 当前成果](../pm/PM16/README.md)接通两 P0 入站、六类非 Relay 出站的多组表单、创建和同节点复制，已有真实保存、同库新进程重开和原 Compile 证明。Profile 和部分配置管理入口仍缺；Compile 不能代替实际 Core 运行与 Push。
- 跨节点复制：[入站及 Binding 原子 Copy](../pm/PM15/workers/cross-node-inbound-copy.md)、[六类非 Relay 出站 Copy](../pm/PM15/workers/cross-node-outbound-copy.md)已经合并。完整 Template、Node Clone、静态导出及 VLESS/Relay Copy 仍未交。
- 扩展和运维：[PM11](../pm/PM11/README.md)无完整 Relay 交付；[PM12](../pm/PM12/README.md)有证书安装、读取和 restart 局部，完整签发/续签链仍缺；[PM13](../pm/PM13/README.md)有只读系统/内核入口，写操作未闭合；[PM14](../pm/PM14/README.md)有 SQLite 备份 Artifact 局部，完整备份恢复和 DD/重装链仍缺。

本次核对 current 能力、提交路径及已有 PM 亲验记录，没有重新验收全部合同。最新动态能力和剩余项以 [STATUS](STATUS.md#尚未闭合的主链)及 owning PM 为准。

## 使用与维护

回答当前进度前核本页日期/基线及其后实际交付；有变化就更新同一页和必要来源，未重新核对时明确使用的最近事实日期。不得从历史交接或记忆继承旧分子作为当前进度，也不在每次汇报中重复已失效的百分比。

旧覆盖表及明细已退出文档树；需要核历史计算时定向查 Git 历史，不再保留一份可被误用的当前入口。当前 active catalog 的534 Functions/1571 points只是合同规模，不证明实现覆盖。
