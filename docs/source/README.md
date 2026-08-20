# Source — 原始规划事实库

[`planning_v2.0/`](planning_v2.0/) 是用户最初上传的完整规划，保持原样用于函数契约、调用图和历史需求
追溯。它包含旧角色和旧 PM 划分，不是当前执行入口，也不能覆盖 current catalog、代码或用户最新裁决。

## 入链与返回路径

默认入口从 [`../README.md`](../README.md) 说明 source 的非默认定位；Reviewer 由
[`../routes/REVIEWER.md`](../routes/REVIEWER.md) 按具体问题进入，PM 由
[`../routes/PM_INDEX.md`](../routes/PM_INDEX.md) 找到所属工作包后再按模块或 Function ID 定向查询。

读取 source 后必须返回 current 事实链核对：

- 当前 ownership：[`../catalog/active_function_ownership.csv`](../catalog/active_function_ownership.csv)
- 当前调用边：[`../catalog/active_call_edges.csv`](../catalog/active_call_edges.csv)
- 当前产品边界：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 当前状态：[`../core/STATUS.md`](../core/STATUS.md)
- 外部实现参考规则：[`../core/REFERENCES.md`](../core/REFERENCES.md)
- 历史/Reviewer 精确索引：[`../archive/README.md`](../archive/README.md)

需要原始函数细节时可直接按 Function ID 查询
[`planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`](planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md)；发现 source
与 current catalog、代码或 fresh Git/GitHub 不一致时，保留 source 原貌并修正 current 解释，不反写原始规划。
