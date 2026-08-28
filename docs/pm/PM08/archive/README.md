# PM08 历史与完成证据索引

本目录只索引 PM08 已完成、被替代或短期不再消费的历史。PM08 当前职责、Active Worker、阻塞、依赖和
下一步只读 [`../README.md`](../README.md)；Git/GitHub/Role 状态仍需 fresh 核验。函数细节优先保存在对应
Worker current，避免在 PM README 和 archive 重复全文。

## Slot Repository foundation

- N03-F06 `SlotRepo.GetPair()`：Reviewer PR #790、Function Issue #791、产品 PR #792，accepted product head
  `fac62c975f0e223abf6999f83568f97121508579`，merge commit
  `7c2c12e2aeda1652e1a206be45c5967003f4d5cb`；version 4 schema/A-B seed/single-active invariant、单次 SQLite
  snapshot、RED→GREEN、PM fixed-head finding/repair、终验和完整 lifecycle 见
  [`../workers/n03-f06-slot-repo-get-pair.md`](../workers/n03-f06-slot-repo-get-pair.md)。当时记录的 N03-F02
  production composition blocker 后续已由 #794/#795/#796 解除；该历史结论不得恢复为 current blocker。

## A/B Slot service

- N07-F01 `GetSlots()`：Function Issue #798、产品 PR #799，accepted product implementation head
  `255e14bfa3d3c3d5093cdf3c693489fdda257467`，final reviewed PR head
  `f9172d1fe765fa7cff336ca0953bdc4ba21fa559`，merge commit
  `c8ce9be2bc90fa417d1f38be637a9763ecbb7d95`；public seam 原样转发、真实 production composition、PM fixed-head
  Standards/Spec review、同 Worker 文档返修、验证与 lifecycle 证据见
  [`../workers/n07-f01-get-slots.md`](../workers/n07-f01-get-slots.md)。该完成只表示 provider service 可用；
  N02-F10 后续已由 #802/#803 接入，N10-F03 仍未实现。

## Deployment IPC

- N02-F10 `HandleSlotList(req)`：Function Issue #802、产品 PR #803，accepted product implementation head
  `2dffda145ad5541c6d666869ff8048332dffc65e`，final reviewed PR head
  `449e58211f07686673ac28ecb15c6a8f35df0319`，merge commit
  `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`；handler decode/N07-F01 call/existing SlotPair serialization、真实
  N02-F03 registry/HandleCommand success/error wire、PM fixed-head review、同 Worker 文档返修与完整 lifecycle
  证据见 [`../workers/n02-f10-handle-slot-list.md`](../workers/n02-f10-handle-slot-list.md)。该完成不表示
  accept/serve loop 或 Agent startup composition 已可用；N10-F03、N02-F09/N02-F11 仍未实现。

## Bundle Apply foundation

- N08-F01 `InspectBundle(path)`：产品 PR #73；最终验收与 lifecycle 见
  [`../workers/n08-f01-inspect-bundle.md`](../workers/n08-f01-inspect-bundle.md)。
- N08-F02 `ValidateBundleTarget(manifest)`：产品 PR #64；合同、identity provider 解除和验证见
  [`../workers/n08-f02-validate-bundle-target.md`](../workers/n08-f02-validate-bundle-target.md)。
- N08-F03 `ExtractBundle(path, staging)`：Function Issue #786、产品 PR #787，accepted product head
  `8016156d9fc3bcde67236fd81a398a5085b09a24`，merge commit
  `cb9525e25864906bac113732e6bceee64795de91`；固定 Kind staging 路径、失败全清理、N02-F09-shaped caller、
  TDD、PM fixed-head 双轴 review 与完整 lifecycle 证据见
  [`../workers/n08-f03-extract-bundle.md`](../workers/n08-f03-extract-bundle.md)。
- N08-F04 `ApplyPolicyDocument(policy)` 原 mode-only delivery：Function Issue #778、产品 PR #779，merge commit
  `106b315aec1abda09ea28c20306b3b8f21bb692d`；它建立 strict decode/validate、N03-F23 singleton replacement
  与 usage/counter preservation seam。PM10 #820/#821 后 typed contract 扩展为完整三类 identity maps，原 fixture
  已过时且不能编译，因此该记录只作 correction 历史基线，不证明 full document apply 完成。
- N08-F04 full typed apply correction：复用并关闭 Function Issue #778，产品 PR #824；Worker implementation
  `a7ff864d592ecad05ad4119ecaab119695c61f2a`，final reviewed head
  `1c830a26b377252137034412efb2a1127d9c088c`，PM accepted/final PR head
  `cc123e6c895b037fcd93b489ec629370f09b2885`，merge commit
  `4b77fb4eeb4e9eef4aa52e30d2d06b95141d03fd`。完整四字段原样传递、strict failure zero-store、真实 repository
  成功/失败不改 counters、失败保留旧 policy、PM review/验证及 Worker lifecycle 见
  [`../workers/n08-f04-apply-policy-document.md`](../workers/n08-f04-apply-policy-document.md)。

## Xray runtime foundation

- N04-F01 `TestConfig(binary, configPath)`：产品 PR #43；证据见
  [`../workers/N04-F01-test-config.md`](../workers/N04-F01-test-config.md)。
- N04-F03 `StopActive()`：Function Issue #695、产品 PR #696；证据见
  [`../workers/n04-f03-stop-active.md`](../workers/n04-f03-stop-active.md)。
- N04-F04 `RestartActive()`：Function Issue #698、产品 PR #699；证据见
  [`../workers/n04-f04-restart-active.md`](../workers/n04-f04-restart-active.md)。
- N04-F05 `GetRuntimeStatus()`：Function Issue #692、产品 PR #693；closeout PR #694；证据见
  [`../workers/n04-f05-get-runtime-status.md`](../workers/n04-f05-get-runtime-status.md)。
- N04-F06 `QueryStats(pattern, reset)`：Function Issue #734、产品 PR #739；证据见
  [`../workers/n04-f06-query-stats.md`](../workers/n04-f06-query-stats.md)。
- N04-F10 pure formatter：Function Issue #711、产品 PR #712；证据见
  [`../workers/n04-f10-get-xray-boot-id.md`](../workers/n04-f10-get-xray-boot-id.md)。
- N04-F10 production provider correction：Function Issue #753、产品 PR #754，merge commit
  `297dc0704fbd317bd296410557c83879b80968ac`；证据见
  [`../workers/n04-f10-production-provider.md`](../workers/n04-f10-production-provider.md)。
- N04-F11 `ReadRecentLogs(lines)`：Function Issue #701、产品 PR #702；证据见
  [`../workers/n04-f11-read-recent-logs.md`](../workers/n04-f11-read-recent-logs.md)。

## 读取条件

仅在恢复上述 Function、核对 exact commit/验证/lifecycle，或 current 与 fresh 事实冲突时读取对应 Worker
current。旧 README 的长流水状态已由本索引取代；需要逐字追溯时使用 Git 历史，不把旧动态结论恢复为 current。
