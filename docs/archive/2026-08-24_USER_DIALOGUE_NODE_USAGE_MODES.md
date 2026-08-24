# 2026-08-24 Node usage 计量模式纠正

## 用户原始表达

> 请你说人话, 我先说我的观点, 有些VPS结点按照MAX(in&out), 有些按照SUM, 还有些只计算outbound, 你想让我决定什么?

> 默认按照IN+OUT计算. 流量计算方式应该是可以在中心UI进行配置的, 必填, 这其实又是一个无效兜底

## current 含义

- node usage 计量模式不是全局二选一，而是每台 VPS/Node 各自选择。
- 必须支持三种模式：`MAX(inbound, outbound)`、`SUM(inbound, outbound)`、仅 `outbound`。
- 中心 UI 的计量方式为必填配置，初始默认 `SUM(inbound, outbound)`；下发给节点的 policy 必须显式携带该值。
- 节点缺失或收到非法计量模式属于配置错误，直接报告失败，不增加运行时 fallback。
