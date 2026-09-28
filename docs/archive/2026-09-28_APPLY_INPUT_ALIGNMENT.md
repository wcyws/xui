# Apply 有效配置与限制执行输入衔接

本轮[用户原文](2026-09-28_USER_F05_APPLY_TAKEOVER.md)已无损保存。协调文档归 [#1605](https://github.com/wcyws/xui/issues/1605)，动态安排归 [STATUS](../core/STATUS.md)，产品规则仍只认 PRODUCT。

## 实际接手

Supervisor `01a0e81b-dff0-78b3-b98a-c9b6612a7c00`，首 turn `01a0e81b-e059-79d2-9824-1376b7a68147`；App Server/turn_context 实核 Astra/high、danger-full-access/never、自有用户环境与 sudo root、assigned `/work/xui`。fetch 后 HEAD=origin/main `998331ddd3fcc8c8feb7a14a6ca249bdf86fec03`，tracked clean。完整启动链、指定历史记录和按动作 canonical 共 11 个实际 blob 已写 `.local/supervisor-f05-handoff-20260928/successor-ready.json`，前任实际核读后自然交权。

前任 `01a0e7f9-0334-70f3-82f5-f6968681f9a1` 最新 turn `01a0e7f9-0398-7451-a3bf-ba3eefdf734c` 自然 completed/error=null，最后 final 明确交还共享写入权、无活动工作。随后才 takeover 原 SUPERVISOR，保留收件/指令和 PM 原 IDs；精确归档前任并在同一 App Server archived 列表读回。[#1602 接手证据](https://github.com/wcyws/xui/issues/1602#issuecomment-5870464564)已发布并关闭。34 个直属历史 PM/Reviewer 均 accepted；更早额度失败 Supervisor 保持可见，未重启或归档。旧 goal 字段保留历史，不替代 current。

#1598 CLOSED/#1601 MERGED `b0d93bcb` 与 #1603 MERGED `998331dd` 已 live 核。F05 fixed `dcb4f854`→final `6c92e63a` 仅 PM10 README 变化，只有 final/merge tree `3cc0d914` 一致。PM 自然完成/精确归档与高层接受保持，不重跑产品终验。原始来源/F05 可调用能力均不重复派遣。

## 衔接判断

基线 `998331dd` 的完整 N07-F04/N08-F06/N04-F02 合同要求按最新限制构造有效用户后启动。F05 `applyFullAllowed` 对拒绝 VLESS 调 F06 Remove；官方 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `proxy/vless/validator.go` 47–58 对不存在用户返回 not found。混合 Hysteria 分支从原始完整 JSON 过滤 Hysteria、重启后再移除 VLESS。输入与顺序必须对齐，不能吞错或用 PID 代替 ready。

[Reviewer #1604](https://github.com/wcyws/xui/issues/1604) 负责这一个跨 PM 判断：基于 PRODUCT 中心应用/两层限制和 ARCHITECTURE 单配置/owner、真实 provider-consumer 与 Reference，给最短产品片、owner/输入输出/顺序/路径和必要证明。只读正式 thread `01a0e820-c5b4-70d1-9f40-6d9e38e8698a`，首 turn `01a0e820-c68d-7ff2-bcf9-c8ee88717301`，实际 Sol/max、完全访问/never、assigned 共享根、列表可见。它不实现、不做普通 PR 审批、不管理 Worker。

Reviewer [结论](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)无需新增产品裁决：先交 PM08 同次有效配置准备，再按实际依赖选择窄运行读取与 F05 输入消费调整。第一片只处理原始完整 JSON + 真实 F01 Plan → 双协议有效候选 JSON；同时过滤 VLESS/Hysteria、空 clients 明确 `[]`，原始来源/允许认证和其他配置保持，错配零产物。Hysteria 官方 adapter 在 clients 非 nil 时覆盖 users，不能用 null 让旧 users 恢复。它不启动 Core、不写任何策略/状态或报告。

本任只采用首片 [PM08 N07-F04 #1607](https://github.com/wcyws/xui/issues/1607)，后续读取/F05 方案作为下游候选，不追加到本片验收。PM08 先实际 Reference/provider-consumer，再冻结精确新文件与最小验证；PM 独占 Worker 和产品固定验收/合并。领域 README 的 F05 过期状态由 PM08 修正，catalog 逐字段建议交 Supervisor。Reviewer delivery284 已高层 accepted；最新 turn 自然 completed/error=null/final，精确归档并 archived 列表读回，#1604 CLOSED。文档 a3b8855a 已由其回执283实际取得并核四 blob；后续最终版不唤醒已结束 Reviewer。

新正式 PM08-1607 已创建并实际启动：thread `01a0e829-ab3f-7f01-bf8e-91aff9642517`、首 turn `01a0e829-ac0f-7b62-bdaf-713b45cf6a9b`，App Server/turn_context 双核 Sol/max、danger-full-access/never、assigned node-traffic 树，列表可见。该树创建唯一 `codex/pm08-n07-f04-effective-config-1607` 分支并快进到 Supervisor 已发布纯文档 `c39d99e7`；PM 实际取版回执及后续产品冻结由当前原链登记，启动本身不是产品完成。

完整 Apply/Agent/IPC/周期/F12 保持后继；F05 Complete 只证明本片执行，来源 helper 和 F05 尚无 production caller，受控 systemctl harness 不表示生产 systemd/Agent ready。

## 资源与公开协作

用户显式移交的未归档 node-traffic 活动树已现场核 clean detached `998331dd`、无活动 Role 依赖，保留供下一新 PM；不因名称重建或改名。共享根以唯一文档分支工作，不为取得 main 名覆盖旧归档 managed 树。共享 `.local`、c002/锁、PM17 六 refs/旧 stack/bundle、role-probe 和四 zcode heads 保全；#1498 独立资源差异不阻塞产品。

自然调度已 fresh 核公开四 Zcode 标签为空，四个无 PR heads 均为明确保全引用。Reserve #287/#288/#289/#292 无新 Reference manifest ID、稳定 UI DTO、PM16 brief 或 PM15 formatter 触发；quota/Apply 主线必需依赖不可投，不为队列找活或等待。
