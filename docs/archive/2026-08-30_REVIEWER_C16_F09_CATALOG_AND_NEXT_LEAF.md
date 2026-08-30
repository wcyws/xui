# 2026-08-30 Reviewer：C16-F09 catalog 与下一 ready leaf

本报告保存一次性 Reviewer 在 `origin/main@a8e845defbe1fc9996ec685c9ef66859ded3df07`
上的阶段结论，文档集成 PR 为 #951。动态 GitHub、Role 和代码状态仍须 fresh 查询。

## Catalog 事实修正

- pinned Xray-core `v26.7.28@5ca6f4b7` 的 `infra/conf/xray.go` 只在
  `OutboundDetourConfig` 定义 `MuxSettings *MuxConfig`；`InboundDetourConfig` 没有该字段。
- 因此删除 C17-F02 `CompileInbounds` → C16-F09 `RenderMux`，保留 C17-F03
  `CompileOutbounds` → C16-F09；同时同步 ownership 中 C16-F09 的 caller 和 C17-F02 的 callee。
- 这是 catalog 事实修正，不修改产品代码或 C16-F09 已交付行为。

## 唯一下一项

选择 PM06 C16-F07 `ValidateXMUX(config)`。

- Provider/consumer：C16-F07 无直接 callee，唯一直接 caller 是 C16-F08 `RenderXMUX`；完成一个 2-point
  纯函数叶子即可直接解除下一 renderer 的唯一依赖，之后仍由 Supervisor fresh 决定是否启动 C16-F08。
- 代码缺口：`internal/xraymodel/advanced` 目前只有 FinalMask 与 Mux/XUDP，没有 XMUX typed model 或 validator；
  pinned Xray 的 XMUX surface 是六字段，且 `maxConnections` 与 `maxConcurrency` 不能同时启用。
- ownership/路径：PM06；产品仅允许 `internal/xraymodel/advanced/**`，任务文档仅允许
  `docs/pm/PM06/workers/C16-F07.md`，PM 收口可更新 `docs/pm/PM06/README.md`。不修改 transport、security、
  compiler、IR、catalog 或其他 PM 路径。
- 直接依赖：无。baseline 固定为上述 `a8e845d`，启动 PM/Worker 前仍须 fresh fetch 并去重。
- 最小 DoD：建立与 pinned Xray 六字段一致的 typed XMUX 输入；`ValidateXMUX` 返回确定性的 validation
  report，按 pinned 语义拒绝正上界同时启用的 `maxConcurrency`/`maxConnections`，保留输入范围字符串且不
  修改输入；用最小表驱动测试证明空值、单侧合法与互斥非法。
- 排除：不实现 C16-F08 renderer、C16-F10 capability/version matrix 或任何 compiler caller；不触碰
  C13-F06、C15-F03、C11-F04、C17-F02/F03/F01、C23-F09、N05-F01，不预派后续链。

## 候选比较与去重

- C16-F01/C16-F02 都是合法叶子，但必须两项都完成才解锁 C16-F03；当前单次选择不如 C16-F07 直接。
- C16-F10 与 C14-F09 没有 catalog direct edge，且其“版本能力 + 调用方集成”在当前 pinned-only 代码中没有
  已存在 consumer；先做会形成未消费 capability 旁支。
- C15-F05/C15-F07 分别需要节点工具/Draft 或证书绑定消费面；C17-F05/F06/F07/F10 属于更后的 compiler
  聚合链，不能比先补齐缺失 renderer 更快闭环当前主链。
- C13-F06 与 C15-F03 有未裁决产品冲突；明确禁止的聚合/下游项保持不启动。其他领域虽有 catalog 根叶，
  但当前高层 blocker 指向 PM05/PM06 → C17 compiler 主链，且没有比 C16-F07 更短的直接解锁关系。
- fresh GitHub title search 对 C16-F07 返回零 Issue/PR，远端 `c16-f07`/`xmux` 实现分支返回零匹配；当前正式
  Session 列表只有 Supervisor 与本 Reviewer 活动，没有 PM/Worker 路径冲突。

真实 blocker：无。未裁决 C13-F06/C15-F03 不是本项 blocker，保持隔离。
