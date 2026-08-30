# Worker 任务：BUNDLE-CORE-NEUTRAL-CORRECTION

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM07
- Function IDs：无；这是已落地共享 Bundle contract 的 bounded correction，不计完整 Function
- Tracking Issue：[#7](https://github.com/wcyws/xui/issues/7)
- Correction Issue：[#689](https://github.com/wcyws/xui/issues/689)
- Branch：`codex/pm07-bundle-core-neutral`
- Baseline：`1cdd356fa81be3f312bf04d0d424e513de789370`
- Worker Session：`01a02eaf-eabc-7f03-8632-5dc9e063b769`

## 启动验收（2026-08-23 fresh）

- Formal task/session ID：`01a02eaf-eabc-7f03-8632-5dc9e063b769`（由 PM07 回填并经当前环境核对）
- 实际模型/reasoning：`gpt-5.6-luna / max`
- 权限/approval：`:danger-full-access`；approval policy `never`
- Linux 用户/HOME：`capi` / `/home/capi`（UID `1002`）
- cwd/worktree：`/home/capi/.codex/worktrees/3781/xui`
- 分支：`codex/pm07-bundle-core-neutral`（已从 detached worktree attach，未在其他 worktree 使用）
- fresh baseline：`1cdd356fa81be3f312bf04d0d424e513de789370`；任务文件原记的 `ff1b3a41499fee6140c57abb822965aa15484c3a` 为 `origin/main` 当前父提交，不作为本 Worker baseline
- fresh Git/GitHub：`origin/main=ff1b3a41499fee6140c57abb822965aa15484c3a`；Issue #689 与 tracking #7 均 OPEN；目标分支尚无远端 PR

## 目标与接口

把 `internal/contracts/bundle` 中泄漏 Xray 专名的共享 API 修正为 core-neutral：

- `Manifest` 增加 `CoreType`、`CoreVersion`，wire 字段明确为 `core_type`、`core_version`；
- 以 `KindCoreConfig`、`MediaTypeCoreConfig`、`Bundle.CoreConfig()` 取代
  `KindXrayConfig`、`MediaTypeXrayConfig`、`Bundle.XrayJSON()`，不保留兼容 alias；
- P0 示例只接受/产出 `core_type=xray` 并携带明确版本；未来 sing-box adapter 可复用 envelope，但本任务不实现它。

Provider 是未来 `C17-F09 BuildDeploymentBundle` / `C19-F01 PrepareDeployment`，当前尚未实现。已落地
production consumer 是 PM08 的 `N08-F01 InspectBundle` 与 `N08-F02 ValidateBundleTarget`；fresh 检查显示
production 只消费 `Manifest()`，Xray 专名直接调用集中在 Bundle 与 node/deploy 测试。

## 必须保持

- 顶层 wire shape `{"manifest": ..., "components": [...]}`；
- `SchemaVersionV1 = "bundle.xui/v1"`；
- component payload 使用 opaque `json.RawMessage`；
- `TrafficPolicy()` 与独立 TrafficPolicyDocument 语义；
- `AddComponent` 的 nil/Kind/JSON 校验和同 Kind 替换；
- 现有 Marshal/Unmarshal、ApplyResult/StageResult 行为与确定性编码。

## 允许路径

代码：

- `internal/contracts/bundle/**`
- 经 fresh 编译证明必要的 `internal/node/deploy/*_test.go` 直接 consumer 测试修正

文档：

- 本文件
- `docs/pm/PM07/README.md`

禁止修改全局 PRODUCT/spec/STATUS/user docs、其他 PM current、active catalog 或 production consumer。
若 production consumer 确需行为变化，先精确报告 PM07，等待 PM07 判定 Deviation。

## 验证与交付

按公共 Bundle API seam 做最小 RED -> GREEN：round-trip 必须证明 `core_type=xray`、明确
`core_version` 与通用 Core config 可恢复；同 Kind 替换与既有错误行为继续通过。随后运行：

- `go test ./internal/contracts/bundle ./internal/node/deploy`
- `go test ./...`
- `git diff --check`

提交并推送唯一分支，打开一个关联 `Closes #689` 与 `Refs #7` 的产品 PR。PR 描述记录路径、精确 API/wire
行为、测试和边界。把本文件与 PM07 README 更新为可恢复的 Ready handoff，写明 exact head、验证结果、
实际 modified paths、残留项。

## 完成与收口（2026-08-23）

- PR：[#690](https://github.com/wcyws/xui/pull/690)，`Closes #689`、`Refs #7`；accepted head `62547232836711ad4e35100f72aeb1865861ba84`，merge SHA `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e`。
- GitHub：PR #690 MERGED，Issue #689 CLOSED，tracking #7 保持 OPEN；产品 remote/local branch 均已回收。
- API/wire：`Manifest.CoreType`/`CoreVersion` 使用 `core_type`/`core_version`；`KindCoreConfig`=`core-config`、`MediaTypeCoreConfig`=`application/vnd.xui.core-config.v1+json`、`Bundle.CoreConfig()`；旧 Xray-named symbols 无 compatibility alias。
- 保持：`SchemaVersionV1`、`{"manifest": ..., "components": [...]}`、opaque `json.RawMessage`、TrafficPolicy、`AddComponent` 校验/同-kind 替换、Marshal/Unmarshal、ApplyResult/StageResult。
- 验收：最终 fixed-head Standards/Spec 均 0 findings；`go test ./internal/contracts/bundle ./internal/node/deploy`、`go test -count=1 ./...`、`git diff --check` 均通过。
- 实际 modified paths：`internal/contracts/bundle/bundle.go`、`internal/contracts/bundle/bundle_test.go`、`internal/contracts/bundle/doc.go`、`internal/node/deploy/bundle_target_test.go`、`internal/node/deploy/inspect_bundle_test.go`、`docs/pm/PM07/README.md`、本文件。
- 残留/冲突：无 production consumer 行为变更、无产品合同冲突；provider、deployment orchestration、Node runtime、service control、stats、user mutation、sing-box adapter 与第三 Core 抽象均未实现。
- 文档治理：`docs/pm/PM07/workers/bundle-contract.md` 保留为历史任务证据；其中 Xray-named seam 已由 #689、PR #690 与 PM07 README 当前 API 取代。该 forbidden 旧 Worker 文件不修改，也不需要 archive/index move。
- Lifecycle：Worker Session `01a02eaf-eabc-7f03-8632-5dc9e063b769` 已归档，clean Worker worktree `/home/capi/.codex/worktrees/3781/xui` 已回收；PM07 无 Active Worker。

## 不在本任务处理

compiler、deployment orchestration、Node runtime、service control、stats、user mutation、sing-box adapter、
第三 Core registry/巨大 interface、schema version 升级、新 Function 计数。

## 启动、文档与冲突规则

唯一启动链：`docs/README.md` -> `docs/user/USER_REQUIREMENTS.md` -> `docs/user/USER_DIALOGUE.md` 索引 ->
`docs/archive/README.md`（只展开 `2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md` 和本任务直接相关
历史）-> `docs/routes/PM_INDEX.md` 的 Worker route/本任务文件 -> fresh Session/Git/GitHub/code facts。

Worker 对本任务代码、task current、证据、阶段性整理和允许路径内的相关性归档负责；如需跨允许路径迁移
历史或同步索引，只给 PM07 精确位置与建议，不越权修改。发现 current/spec/code 冲突、关键业务歧义或路径
扩张时停止受影响实现并报告 PM07；PM07 是唯一上报路径，不直接要求用户决策。不得读取、恢复或管理
Zcode。
