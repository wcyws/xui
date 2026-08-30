# XPanel v2.0 旧规划细节库

本目录不是启动入口、current Spec 或 Role 规则。旧角色、PM、Worker、Wave 和 bootstrap 文档已删除；这里只
保留仍可能帮助理解产品来源或函数细节的材料。使用前必须回到 current canonical、active catalog 和代码核对。

## 保留内容

- `00_REQUIREMENTS_TRACE_MATRIX.md`：旧产品需求到模块的历史映射，已剥离旧 Role 治理。
- `XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md`：最初产品规格，仅用于追溯来源。
- `03_FUNCTION_CONTRACT_CATALOG.md`：旧规划函数细节；按 Function ID 精确查询。
- `10_API_AND_COMMAND_ADAPTER_CATALOG.md`：旧 API/command adapter 细节。

旧调用图、重复 CSV/JSON、控制状态、Role、PM、Worker 和执行编排已经删除；保留的两个 catalog 也已剥离
旧角色与 ownership 列，只用于按 Function、route 或 command 查历史产品细节。当前 ownership 和调用边只认
`docs/catalog/active_*`；当前产品只认 `docs/core/PRODUCT.md`；当前 Role 和交付规则只认
`docs/core/DELIVERY.md` 与 `docs/routes/`。
