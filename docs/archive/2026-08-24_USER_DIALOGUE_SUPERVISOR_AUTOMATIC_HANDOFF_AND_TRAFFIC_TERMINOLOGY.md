# 2026-08-24 Supervisor 自动交接与流量术语纠正

## 用户原始表达

```text
当前产品有计费功能吗  我的核心spec和记录说过吗?
新任务是否需要交接, 不要我每次提醒
我说的交接是, 是否需要supervisor交接. 你不要误会
所以你总是让我提醒你交接, 文档已经说了很多次了, 貌似不起效果?
```

本专题与同日节点流量模式专题连续发生；用户此前原文为：

```text
默认按照IN+OUT计算. 流量计算方式应该是可以在中心UI进行配置的, 必填, 这其实又是一个无效兜底
```

## 当前有效含义

- XUI 没有商业计费功能；余额、订单、价格、套餐、支付、经销商等仍是明确非目标。
- `MAX(inbound, outbound)`、`SUM(inbound, outbound)`、仅 `outbound` 是节点流量用量的统计/计量模式，
  不是账单或商业计费模式。项目文档、Issue、PR 和 Role 通信不得用“计费功能”扩大产品范围。
- 用户所说的“交接”是 Supervisor 是否应主动换届，不是新 PM/Reviewer/Worker 的普通任务交接清单。
- Supervisor 不得把判断和提醒责任转移给用户。会话发生上下文压缩，或用户指出一次需求理解/关键术语
  漂移时，视为已触发 Supervisor 交接：冻结新 Function 调度，等待已派 Role 返回，fresh 持久化 current，
  创建继任 Supervisor；确认 fresh 接管后归档旧 Supervisor。
