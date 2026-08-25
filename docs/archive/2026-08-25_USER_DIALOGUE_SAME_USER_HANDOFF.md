# 2026-08-25 同用户 Supervisor 交接纠正

本文件保留本轮用户原始表达；current 规则见 `docs/README.md`、`docs/user/USER_REQUIREMENTS.md`、
`docs/core/DELIVERY.md` 与 `docs/core/STATUS.md`。

> 无token, 请你妥善收尾

> 或者自己做, 仅限本次

> 异常中断, 请立即交接. 忽略你自己收尾

> 你又启动错用户了, 文档没说清楚吗

> 如果没说清楚, 请最小补丁

> 先处理好文档再交接

有效纠正：同一 Role/任务链默认在创建者当前 Linux 用户及其项目环境内恢复、替换和 handoff；token、
credits 或 usage limit 不可用不授权跨用户 fallback。只有用户明确指定变更 Linux 用户时才可迁移。本轮先
完成上述最小文档补丁，再正式交接；“自己做”的一次性授权已被后续“立即交接”覆盖。
