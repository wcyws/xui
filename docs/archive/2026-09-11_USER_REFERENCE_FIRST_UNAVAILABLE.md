# 用户关于事实优先与 Reference-first 的最新纠正

日期：2026-09-11

## 原始表达

> 这种小事不用问我, 肯定是unavailable, 尊重事实, 后续请你注意, 参考项目,比如xboard/1pane有的, 你可以搞清楚再来问我, 不要什么都找我

## 当前有效含义

- 没有配置节点、没有可信快照或无法证明数据新鲜时，Dashboard readiness 必须返回 `unavailable`，不得把
  缺少事实误报为 `ready`。
- 这类可由当前代码、业务事实和成熟 Reference 收敛的小型状态语义由正式 Role 自行查证并推进；只有完成
  Reference 调查后仍存在真实产品取舍时才询问用户。
- Xboard、1Panel 可作为节点在线性、最后观测时间和 Dashboard 真实数据失败语义的定向参考。

现行要求见 `docs/user/USER_REQUIREMENTS.md`，Dashboard 合同见 `docs/core/PRODUCT.md`；本文件只保留原话。
