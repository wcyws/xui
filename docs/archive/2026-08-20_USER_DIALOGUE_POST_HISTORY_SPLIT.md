# 2026-08-20 历史分层后用户表达

> **低优先级原始证据，不是 current 或启动必读。** 当时的未决项、Role、状态和交接结论可能已被后续
> 用户裁决取代；现行规则只认 current canonical 和 fresh 事实。

本文件保存历史分层完成后的用户原始表达与当轮权威交接裁决。current 有效含义见
[`../user/USER_REQUIREMENTS.md`](../user/USER_REQUIREMENTS.md)；默认启动只读索引，不通读本文件。

## Controller runnable startup 裁决

用户交接明确以下决定为 authoritative：

1. HTTP 和 HTTPS 独立选择；允许只启用一个或同时启用，至少启用一个。默认启用 HTTP、禁用 HTTPS；
   HTTP 默认端口 80，HTTPS 默认端口 443。
2. 加密密钥必须可跨容器 rebuild 迁移，支持持久化文件和/或环境变量输入同一密钥。密钥缺失或无效不得
   静默替换。文件/环境变量名称、优先级、编码、长度校验仍需 canonical contract，不得由实现猜测。
3. 生产 SPA 采用编译时嵌入 executable，不依赖运行时单独部署 `web/dist`。
4. HTTPS 证书/私钥来源仍未裁决；不得生成或信任 fake certificate，必须先冻结显式生产合同。
5. Controller HTTP/API/网页启动不以 polling/telemetry 就绪为硬依赖；未就绪状态必须如实呈现，不得 fake。

## Supervisor 与文档要求

用户原文：

> 请牢记职责, 不要漂移, 任何文档相关问题反馈给user

用户追问：

> 文档索引/路由这些都没做进去吗?  现在是什么状态

用户进一步要求：

> 先把我之前说了一堆的要求同步到所有role,  所有文档工作先做好, 明白吗

有效含义：Supervisor 必须保持轻量职责；所有 Role 先通过统一入口读取 current 要求和两份索引；发现
文档缺失、冲突或歧义时沿 Role 链上报，由 Supervisor 直接反馈用户。此前要求和最新裁决完成 canonical
文档同步前，不启动新的产品实现或 Zcode 工作。
