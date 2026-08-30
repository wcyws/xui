# N05-F02 — ParseXrayStatName

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务

- Function ID：`N05-F02`
- 目标：把 Xray traffic stat name 解析为稳定的 scope、direction、id，供未来 `N05-F01 CollectTrafficOnce` 消费。
- GitHub：PM tracking #715；Function Issue #716；branch `pm10/n05-f02-parse-xray-stat-name`；PR [#717](https://github.com/wcyws/xui/pull/717)。
- 基线：`62873375dc8b8fdd88f80b3da3b65ada46b55a08`

## 输入、输出与合同

- 输入：一个 Xray stat counter name。
- 识别：`user>>><id>>>traffic>>><uplink|downlink>`、`inbound>>><id>>>traffic>>><uplink|downlink>`、`outbound>>><id>>>traffic>>><uplink|downlink>`。
- 输出：最小 typed parsed value 与 recognized `bool`；字段只包含 scope、direction、id。
- 未知、畸形、非 traffic 或空 id：debug 记录后返回未识别；不返回 error，不修改外部状态。
- 解析用固定 prefix/suffix，保留 id 内出现的 `>>>`；不按固定 token 数切分。

## 路径与边界

- 允许代码：`internal/node/traffic/**`。
- 允许文档：本文件、`docs/pm/PM10/README.md`。
- 允许 GitHub 元数据：Issue #716、tracking #715、该 Function 的唯一 PR。
- 不处理：N05-F01/F03/F04/F05、QueryStats、scheduler、quota、counter persistence、Agent wiring、其他 PM 路径。
- 不宣称 pure parser 已闭合 traffic 主链。

## Reference

- 官方固定 Reference：`/work/xui/reference_projects/Xray-core`，`XTLS/Xray-core v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。
- 精确文件：`app/dispatcher/default.go`、`app/proxyman/inbound/always.go`、`app/proxyman/outbound/handler.go`。
- 采用：三类 scope、`traffic` 段、uplink/downlink suffix，以及 prefix/suffix 保留 id 的解析。
- 拒绝：Xray API、QueryStats、counter reset/collection 和其他 runtime 行为，均不属于本 Function。

## 完成证据

- 表驱动测试覆盖三类 scope、两个 direction、id 内分隔符，以及代表性的未知/畸形/非 traffic/空 id。
- 运行 focused package tests 与格式检查；保持实现和测试最小。
- PR 关联 #716 与 #715，写明 fixed head、变更、证据、限制和无技术债/实际技术债。
- 向 PM 返回：commit/PR、实际路径、验证命令与结果、Reference 使用、遗留项。

## 文档与冲突

- 启动、关键节点、Ready handoff 时同步本文件与 PM10 README 的 current；保留有效事实，修正过时“当前”。
- 只有相关性满足时才迁移历史并同步 `docs/archive/README.md`；该索引不在 Worker 允许路径内，因此需要时给 PM 精确交接，不越权修改。
- 当前无需展开历史对象。若 current、代码、Reference 或返回合同发生冲突，停止受影响实现，写明精确路径、缺口、选项与影响，按 Worker → PM → Supervisor 上报，不创建假接口。

## Worker lifecycle

- Session：`01a0318e-ebd1-7e81-8fcf-ced6781e72a6`；startup acceptance 已通过，完成后已归档。
- 模型：`gpt-5.6-luna` / `max`。
- 正式启动环境：`root`，`HOME=/root`，`CODEX_HOME=/root/.codex`，filesystem/sandbox 完全访问，approval 不阻塞。
- cwd/worktree：`/root/.codex/worktrees/e21f/xui`；branch `pm10/n05-f02-parse-xray-stat-name`；完成后 clean worktree 与 local/remote branch 已回收。
- baseline：`62873375dc8b8fdd88f80b3da3b65ada46b55a08`；implementation commit：`7a642639950fe6c606aeae7ec7199d79dae70597`；PR head 由 GitHub fresh 查询。

## 当前状态

- 已完成：parser 与表驱动 focused tests 通过 PR [#717](https://github.com/wcyws/xui/pull/717) 合入 `main@32231e1b4690da3c9ec67814e84cfb8e49f1c7d1`；Function Issue #716 已收口。
- 验收：fixed-head `760fc77b7e819af9078490f2e9bd13451a535361` 的 Standards/Spec 均 0 findings；merged-main `go test -count=1 ./internal/node/traffic`、package vet、gofmt 与 diff check 通过。
- 当前实现只提供 pure parser；不代表 N05-F01 或完整 traffic 主链已实现。
