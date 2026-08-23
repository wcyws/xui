# 2026-08-23 Core 复用与适配边界用户原始表达

本文件保留 N01-F02 Agent 配置裁决过程中，用户对官方 Core 复用、Xray/sing-box 边界和后续接入能力的
原始表达。current 合同以 `docs/core/PRODUCT.md`、`docs/user/USER_REQUIREMENTS.md` 与 source spec 为准；
实现前仍须 fresh 核对代码和 owning PM current。

> 选 1,  另外singbox同样处理,  当前是否留了2 core的扩展, 以便于将来快速推进? 先回答我, 这是spec问题, 要谨慎

> 先问清楚编译是什么意思, 不是直接复用官方的core吗? 我们只做外围?

> 同意建议, 记得同步修改所有文档/spec, 派PM处理, 务必留好接口, 后续可以快速接入

## 已确认含义

- “选 1”指 `core.api_address` 由 Agent 配置显式必填，不设默认端口。
- XUI 直接复用官方发布的 Xray/sing-box Core 二进制；XUI 所称 Compiler 是把 XUI 的规范化配置模型渲染
  为目标 Core 配置文件，不编译、fork 或改造 Core 源码。
- P0 只实现 Xray；sing-box 仅保留真实、最小的 Core Adapter 接入边界，未实现前不得宣称支持。
- 当前已经落地的共享合同不得继续泄漏 Xray 专有命名；由各 owning PM 按最小修正分别收口，不重复计为
  新 Function。
