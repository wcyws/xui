# 2026-08-23 Role 环境纠偏与 Supervisor 交接原始表达

## 用户原始表达

> 文档没说吗 以root身份工作 环境保留自己的？ 文档又出问题了？

> supervisor怎么就不能用capi启动？ Linux用户和项目role有关系？

> 微调文档避免再次误会， 提示词给我， 交接下一位supervisor

## 当前有效含义

- 项目 Role 与 Linux 用户名没有映射关系。
- “root 级权限”要求的是当前 Session 具备完全访问和必要的系统操作能力，不要求用户名或有效 UID 为
  `root`；Session 继续使用当前 Linux 用户自己的 HOME、Codex HOME、配置、认证和 token。
- 本轮只做最小文档澄清并停止新调度，向用户交付下一位 Supervisor 的完整可复制提示词。
