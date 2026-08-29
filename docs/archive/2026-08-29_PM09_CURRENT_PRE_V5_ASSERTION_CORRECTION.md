# PM09 current before N10-F03 v5 consumer assertion correction

本文件保存 PM09 在本次 production migration v5 consumer assertion correction 启动前、短期不再作为
current 的 N10-F03 首次实现与 lifecycle 证据。动态 Git/GitHub/Role 事实必须 fresh 核验。

## 已交付能力与 lifecycle

- N10-F03 `CollectSlotSnapshot()` 已通过 Function Issue #806 与产品 PR #807 首次交付；accepted head
  `b962ed7cf8edaa3c7c903d52e0f59703207be3da`，merge
  `5f9e20300d78d4a73d59dfdf1dd7f0036776f1e7`。
- Worker Session `01a0420a-9c61-7270-8c4c-b045793cfcfa`，`gpt-5.6-luna` / reasoning `max`，assigned
  worktree `/root/.codex/worktrees/7ad9/xui`，starting head
  `557777c2c1eabc9a2a149721eff33af79fb81b60`；首次实现收口时 Session 已归档，clean worktree 与本地/远端
  branch 已回收。
- `internal/node/metrics.SlotSnapshotCollector` 直接消费 N07-F01 `GetSlots()` public seam，恰一次调用并原样
  返回既有 `internal/node/state/slots.SlotPair/error`。PM fixed-head review 与 focused tests、package vet、
  diff check 均通过；无 workaround、functional debt 或 blocker。
- 首次实现当时的 production composition 证据只覆盖 core v1 + slots v4。后续 PM01/PM10 已把 traffic
  v2/v3/v5 纳入 production `MigrateStateDB`；因此旧 `len=2` test assertion 已过时，不能继续作为 current
  production contract。

## 读取边界

只在追溯 N10-F03 首次实现、#806/#807、旧 Worker 或资源回收时读取。当前 v5 correction、Active Worker、
允许路径、验证和下一步只认 `docs/pm/PM09/README.md`、本次 Worker task、fresh Issue/PR 与实际代码。
