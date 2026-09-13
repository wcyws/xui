# BUNDLE-CONTRACT + N08-F02：单配置迁移

状态：实现完成且 PM 已验收；交付 [PR #1172](https://github.com/wcyws/xui/pull/1172)，合并及会话/分支/worktree 回收的实际事实由 #1171 与 tracking #7/#41 承接。PM07 为本次唯一 integrating owner；永久 Bundle owner PM07、Node target owner PM08 不变。

- Issue [#1171](https://github.com/wcyws/xui/issues/1171)，PM07 tracking #7，PM08 consumer tracking #41。
- source parent `97d9e9c527c3be1f10d87f3fdfd9739de3c41eef`；本次冻结合同 checkout `65878e9229bf8c21542225f00ab1d29ca587b7d0`；唯一实现分支 `codex/pm07-bundle-single-config-1171`。
- PM Session `01a09884-aa1d-7fe0-b199-03f9fe61f99f`，capi，gpt-6-astra/medium，完全访问/never，assigned `/home/capi/.codex/worktrees/97de/xui`。
- 正式 Worker `01a09886-cefe-7e41-a45f-a7ea37614fd3`：gpt-5.6-luna/max，capi 自身 HOME/CODEX_HOME/认证、完全访问/never；assigned `/home/capi/.codex/worktrees/4c5f/xui`，启动基线 `65878e9229bf8c21542225f00ab1d29ca587b7d0`。PM 已通过实际 Session/权限/Git 启动验收。

## 冻结输入、输出和语义

保留现有 `Bundle` opaque 容器、`{"manifest":...,"components":[...]}`、NewBundle/AddComponent/Manifest/Components/CoreConfig/TrafficPolicy 及同 kind 替换语义，不改 Core/policy 内容或媒体类型。contracts 只依赖 stdlib。

- 新唯一 schema：`SchemaVersionV2 = "bundle.xui/v2"`；删除 V1 常量和兼容承诺。Manifest JSON：`schemaVersion`、`nodeId`、`revisionId`（中心本次配置身份）、`core_type`、`core_version`、`components`。Go 增 `RevisionID string`，删除 Slot 类型/常量/String、Manifest.Slot/SwitchAfterApply。
- N08-F02 仅接受 v2，继续拒绝空/错误 schema、空 Node、非 exact 本地 Node；只读 `MetaReader.GetMeta("node.id")`，保持调用次数、cause、诊断名、原非 Slot 错误分类和无 DB lifecycle 副作用。删除 Slot 校验、专属错误及诊断 slot 字段，诊断增加 `revision_id`。本片不添加配置身份、Core 语义或 policy 额外校验。
- v1（含旧 stage-only）在 target 校验以原 schema unsupported 分类拒绝，绝不解释为立即生效。Inspect/Unmarshal/Extract 继续是既有容器/文件叶子能力，schema 拒绝属于 target，不能把独立 Extract 当作 Apply。
- ApplyResult JSON：`nodeId`、`revisionId`、`runningRevisionId`、`core_type`、`runtimeState`、`status`、`stages`。Go 对应 NodeID/RevisionID/RunningRevisionID/CoreType/RuntimeState/Status/Stages；删除 Slot。运行标识未知或服务不可用时为空。
- `RuntimeState` 字符串：`applied`（请求配置确实运行）、`unchanged`（失败后旧配置始终运行）、`restored`（失败后恢复旧配置）、`unavailable`（无服务）、`unknown`（中心观察的回执/运行结果未知；不表示节点成功或恢复事实）。常量 RuntimeStateApplied/Unchanged/Restored/Unavailable/Unknown。这是回报 vocabulary，本片不实现运行状态判定或伪造成功。
- 阶段保留 validate/extract/apply-policy/record，删除 stage-slot/switch；增 `StageCheckConfig="check-config"`、`StageApplyConfig="apply-config"`、`StageReconcileLimits="reconcile-limits"`、`StageRestore="restore"`。Status 与 StageResult 结构保留，修正 skipped 的旧切槽注释。
- succeeded 仅在实际运行配置确认且匹配策略/已知限制确认后可报告；policy 落库不等于 enforcement。unchanged/restored/unavailable 均可如实表达失败及运行标识，unknown 不宣称成功。此处只冻结结果结构与语义，不增加结果状态机或校验框架。

## 允许修改的代码路径（逐文件）

- `internal/contracts/bundle/bundle.go`
- `internal/contracts/bundle/bundle_test.go`
- `internal/contracts/bundle/doc.go`
- `internal/node/deploy/bundle_target.go`
- `internal/node/deploy/bundle_target_test.go`
- `internal/node/deploy/inspect_bundle_test.go`
- `internal/node/deploy/inspect_bundle.go`：仅陈旧注释
- `internal/node/deploy/extract_bundle_test.go`、`internal/node/deploy/apply_policy_test.go`：仅实际需要的新 Bundle fixture
- `internal/node/install/bootstrap_test.go`、`cmd/xnode/cli_test.go`：仅 Bundle fixture，不改业务

Worker 唯一允许文档路径为本任务文件；PM 自行维护 README、tracking、PM08 target 合同与 catalog。Worker 不改 Supervisor 六文件补丁及全局 canonical。范围外真实消费者先交 PM，再由 PM 向 Supervisor 提交精确路径和理由，不静默扩张。

## 删除批准及非目标

用户已明确同意删除旧 Bundle Slot/暂存切换阶段/A-B校验及同步直接消费者，不保留旧 Bundle 协议兼容层。不得重复询问。节点状态库、slot.list、SlotRepo/GetSlots、PM09 读链、失败恢复保留，不删除其业务。无新增 Function ID/调用边/框架；不实现完整 Apply、中心编排、Core adapter 或 PM10 enforcement；Zcode 未启用。

## 最小验证与闭环

1. 新无 Slot manifest round-trip → Inspect → 真实 MetaRepository target → Extract 固定 `core/config.json`、`policy/traffic-policy.json`，Core/policy JSON 语义保真。
2. 错误 schema（明确包括 v1 stage-only）、错误 Node 继续拒绝；target 只读与 cause 证明保留。
3. ApplyResult round-trip 表达新配置成功、旧配置仍运行、恢复旧配置、不可用及 unknown；wire 无旧字段，阶段为新 vocabulary。
4. 现有 policy 落库不改 counter 的验证保持。
5. `go test ./internal/contracts/bundle ./internal/node/deploy`；`go test -run '^$' ./internal/node/install ./cmd/xnode`；gofmt 与 git diff --check。Go 缺失在当前用户环境自行安装，记录实际版本，不改 go.mod/go.sum，不扩张全量测试。

## Worker 实际执行记录（2026-09-13）

- `internal/contracts/bundle/bundle.go`：切换唯一 `SchemaVersionV2`，Manifest 改为 `revisionId` 单配置身份并移除 Bundle Slot/切换字段；ApplyResult 增加请求/运行 revision、Core 类型和 RuntimeState，替换旧 stage-slot/switch 为 check-config/apply-config/reconcile-limits/restore，保留 validate/extract/apply-policy/record。
- `internal/node/deploy/bundle_target.go`：target 仅接受 v2；删除 Bundle Slot 校验及其错误分类，保留 schema、Node、MetaReader/cause、exact Node 匹配和只读数据库行为；诊断移除 slot 并增加 `revision_id`。
- `internal/contracts/bundle/bundle_test.go`、`internal/node/deploy/bundle_target_test.go`、`internal/node/deploy/inspect_bundle_test.go`、`internal/node/install/bootstrap_test.go`、`cmd/xnode/cli_test.go`：同步 v2/revision wire 与直接消费者 fixture，覆盖 v1 stage-only/schema、target 读链、RuntimeState 五种结果和旧 wire 字段缺失；真实 Init→Reopen→Inspect→target→Extract 链核对两个固定文件及 opaque 内容；`internal/contracts/bundle/doc.go`、`internal/node/deploy/inspect_bundle.go` 仅同步合同注释。
- `ExtractBundle` 业务未修改；现有固定输出仍为 `core/config.json` 与 `policy/traffic-policy.json`。节点状态库、slot.list、SlotRepo/GetSlots 和失败恢复未触碰；不实现完整 Apply、中心编排、Core adapter 或 enforcement 状态机。
- 当前 capi 环境安装并使用 `/home/capi/.local/go1.27.1/bin/go`，版本 `go1.27.1 linux/amd64`；未修改 `go.mod`/`go.sum`。
- 已通过：`go test ./internal/contracts/bundle ./internal/node/deploy`、`go test -run '^$' ./internal/node/install ./cmd/xnode`、gofmt、`git diff --check`。PM08 后继依赖为消费本片 v2/revision/runtime 合同；PM 负责其 owner 文档、catalog、唯一 PR、验收/合并和生命周期收口。

## 文档和生命周期

唯一启动链 `docs/README.md` → current 用户要求 → 用户对话索引 → archive 索引 → Worker 本任务文件；再核验 fresh Role/Git/GitHub/代码。无需展开历史原文；阶段 Review 可按需读，旧“待裁决/只做文档”已被 #1171 与派遣覆盖。

Worker 分阶段更新本任务的实际修改、最小验证、已知边界与 PR 证据；不只追加失效状态。PM 负责 Worker 无权改的领域 current/索引/历史迁移及全局补丁集成。跨 owner 文档冲突沿 Worker→PM→Supervisor 上报，禁止猜测产品语义。

Worker 完成后提交至唯一实现分支并向 PM 返回 commit、diff 路径、验证、直接消费者和剩余依赖；由 PM 验收、返修、创建/合并唯一 PR、Issue/tracking 收口、Worker 归档和干净 worktree/branch 回收。不得自归档 PM。未授权 workaround/实现债：无。

## PM 验收（2026-09-13）

接受 Worker 产品提交 `9742ddefbc88318aba72bc16e87170274b0c9e3b`，逐项核对 diff、允许路径、实际调用和数据流；补正真实 Extract 链及 unknown/失败阶段样例后通过。PM 在自身 assigned worktree 使用 Go 1.27.1 独立运行两条冻结命令全部通过，gofmt/diff check 通过。Core/policy 保真、target cause/只读、现有 policy/counter 证明保持；未修改状态库/读链/恢复或 Extract/policy 业务。

Worker 已提交并在干净 assigned worktree detach 释放唯一分支。PM 已集成 PM07/PM08 current、旧 Core-neutral 证据与 N08-F02 catalog；Function/边/永久 ownership 未变化，Supervisor 六文件补丁与原始应用内容逐字节一致。PR/合并与归档回收事实在 #1171、#7/#41 同轮记录。
