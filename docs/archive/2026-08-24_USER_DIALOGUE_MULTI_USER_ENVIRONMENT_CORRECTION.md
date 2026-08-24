# 2026-08-24 多用户开发环境纠正

本文件保留用户对多 Linux 用户共同开发、root 权限与各自用户环境边界的纠正。当前执行规则以
`docs/README.md`、`docs/core/DELIVERY.md` 和 `docs/user/USER_REQUIREMENTS.md` 为准。

> 交接提示词有问题, 我是让你自然语言描述, 多位linux用户共同开发项目, 以root权限开发, 但是各自开发过程中使用自己用户环境. 你怎么就升级成账号锁了. 只要能保证生效, 不要扩大化. 文档同步处理

执行含义：多个 Linux 用户均可参与开发并具备 root 级权限，但每个用户继续使用自己的 HOME、Codex
配置、认证和 token；不得把该要求解释为整个 Role 链必须绑定或沿用某个 Linux 账号。
