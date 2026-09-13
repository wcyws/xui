# N07-F01 旧 provider 验证来源

当前 `GetRunningConfig` 接口及证据见 [单运行状态迁移 #1182](running-state-1182.md)。旧 GetSlots API 已被替代，本页不提供执行指令。

- Issue #798 / PR #799，merge `c8ce9be2bc90fa417d1f38be637a9763ecbb7d95`；实现 `255e14bfa3d3c3d5093cdf3c693489fdda257467`，最终 reviewed head `f9172d1fe765fa7cff336ca0953bdc4ba21fa559`。Issue关闭，任务/工作区/分支已回收。
- 旧 service 直接转发一次 repository 读取，精确保留返回值及 error identity，不接管 DB 生命周期。真实 OpenStateDB→MigrateStateDB→repository→service 验证了读操作不改变行数或 migration 记录。
- 当时 focused/race/vet、gofmt/diff-check 和 PM 独立验收通过。两处文档时态修复不改变产品行为；完整证据可由上述 commit/PR 追溯。
- 新单配置 service 延续直接转发与 caller-owned DB 边界；旧 A/B DTO、种子断言及下游尚未实现的历史状态不再适用。
