# C10-F05 — Validate saved Draft

## 任务与恢复

- Function Issue [#1319](https://github.com/wcyws/xui/issues/1319)，PM [tracking #1253](https://github.com/wcyws/xui/issues/1253)，协调 [#1317](https://github.com/wcyws/xui/issues/1317)。
- 唯一分支 `codex/pm17-c10-f05-validate-draft`；产品基线 `7e5be673666c26f8c57695eaa235d46b4b9c5c3c`，冻结 task 提交 `1dd564e86df045c9c0d6e1c6e88ee92de57b8b22`。PM `01a0b525-a97f-7332-8485-58ccb24d430d`；Worker `01a0b52a-2756-72f3-9d1a-67bd64122ef0`，实际 `gpt-5.6-luna/max`、完全访问/never，App assigned 隔离工作区 f65c，已完成启动核验和实现，自然结束，生命周期终态见 tracking。
- 从 [docs/README](../../../README.md) 唯一启动链进入本 Worker route；current 为本任务文件及真实 Issue/branch/provider，不展开旧历史任务。新轮产品授权在 #1317，旧仅文档状态已经结束。

## 冻结合同

`NewValidationService(tx TxRunner, drafts DraftReader, clients ClientReader)`，方法 `ValidateDraft(ctx context.Context, nodeID string) (ir.ValidationReport, error)`。

同一个 caller-owned WithTx 中读取已保存 Draft.GetTx、PM04 ListBindingsByNodeTx、逐 binding GlobalClient.GetTx；事务成功结束后复用现有 previewSnapshot.buildInput 投影，按 Enabled/显式 InboundIDs/实际协议选择 VLESS UUID 或 HY2 auth。只调用真实 `xraymodel.BuildNodeIR`；不调用 CompileNode。允许把 preview.go 的事务读取块原样搬移成共用 helper，保持 preview 的调用顺序、错误与数据流，不删除业务流程。

成功返回 node.Validation；投影或 builder 配置失败返回 `Valid:false` 和一个真实首个 finding，同时保留原 error/cause。finding 只取 DomainError 已有 code/message/object_id/object_type/path；已有 validation_code 优先，不解析 Error() 文本、不假造对象或序号、不回显凭据。按 provider 的 JSON-ish/UI field 路径保留定位。读取/事务运行失败返回零 report+原 error，不能伪装成配置 finding。局部参数/依赖检查延续本域最小风格，不增加理论性防御或通用映射框架。

BuildNodeIR 失败只提供首个错误，故本片不承诺全部错误聚合；成功为模型校验通过，不代表 CompileNode/Core/API/raw patch 或 Push 已通过。缺真实 Profile 继续真实 resolver 错误，不编造来源/默认值。

## 允许范围与文档责任

- Worker 产品路径：`internal/controller/drafts/**`；文档只限本文件。维护真实接口、Reference、修改链路、最小验证、commit/PR 与状态，直接整理失效文字。无需要展开的历史原文；旧 F06 task 仅按需查接口证据。
- PM 文档：`docs/pm/PM17/README.md`；已由 Supervisor 明确授权 PM 在同一 PR 精确化 catalog F05 与读取调用边及必要双向字段，Worker 不改 catalog。
- 禁止 C02-F19/HTTP/router/app、store schema/migration、PM04/PM05/PM06 实现、shared contracts、Revision/Apply、Agent writer、quota。不初始化/保存 Draft，不推进 applied，无隐藏 Push、缓存或第二身份来源。
- 删除业务流程须说明作用/原因/影响，报 PM 沿 Supervisor 取得用户确认；行为不变的读取块搬移已允许。
- 文档冲突按 Worker→PM→Supervisor 精确上报；普通技术先读 Reference 自主择优，不因旧 catalog 简写要求用户设计。超权限索引/current/历史整理交 PM，不自行扩大路径。
- Worker 不读取、管理或等待 Zcode；普通实现自然发现候选仅告知 PM。

## 当前实现与真实修改链路

- `ValidationService.ValidateDraft` 先执行本域最小 context/node/dependency 检查，再通过共用 `readPreviewSnapshot` 在一个 caller-owned `WithTx` 中按 `Draft.GetTx → ListBindingsByNodeTx → binding 顺序 GlobalClient.GetTx` 冻结输入。
- `previewSnapshot.buildInput` 继续负责 Enabled/显式 InboundIDs 过滤和按真实协议投影 VLESS UUID/Hysteria2 auth；F05 随后只调用真实 `xraymodel.BuildNodeIR` 并返回 `node.Validation`，不 decode RawPatch、不调用 CompileNode、不保存或推进 applied。
- F06 `CompilePreview` 已改为复用同一事务读取 helper；读取顺序、错误传播、事务边界和后续编译行为保持不变。F05 对结构化配置失败仅取首个 DomainError 的 code/message/path；`validation_code` 优先，provider 的 `inbound_id/outbound_id` 薄映射为 finding 的 object_id/object_type；读取/事务失败仍返回零 report+原 error/cause。
- 当前产品修改仅为 `internal/controller/drafts/preview.go`、`validate.go`、`validate_test.go`；PM04/PM05/PM06、shared contract、store schema/migration、HTTP/app/router 均未修改。

## Reference 与验证

PM 已实读 `MHSanaei/3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-255`、`setting.go:446`；Worker 复核了 assigned 环境中的副本 `/tmp/pm17-f05-reference/xray.go:145-255`、`setting.go:446`（副本为平铺文件，不是 task 文本中的子目录）。采用持久配置读取和中心身份按实际协议装配；拒绝 AddTraffic/资格过滤、healing/defaults、版本兼容和最终配置生成副作用。

已通过的最小验证：`go test ./internal/controller/drafts -run '^TestValidateDraft|^TestCompilePreview' -count=1` 与 `go test ./internal/controller/drafts -count=1`。覆盖真实 app migrations/SQLite 保存 typed Draft 与 PM04 身份→ValidateDraft→BuildNodeIR 成功、成功 warning 原样返回、缺 Profile/端口/组合/出站必填失败的首个 finding 及 path/object 映射、缺 Draft 不插入、事务 cause、失败后持久值不变，以及现有 CompilePreview 定向回归。未做全仓测试、覆盖率工程或通用 code-review/额外 Agent。无 workaround 或明确允许的未完成债。

## 交付记录

- Worker 实现提交：`d3cf61de`（`[PM17][C10-F05] validate saved Draft`）；包含本 task 文档、`internal/controller/drafts/preview.go` helper 搬移、`validate.go` 和 `validate_test.go`。
- 唯一产品 PR：[PR #1320](https://github.com/wcyws/xui/pull/1320)，标题 `[PM17][C10-F05] Validate saved Draft without side effects`，`Closes #1319`，tracking `#1253`；PM 已独立验收，产品与本片 catalog/PM 文档在同一 PR 集成。
- 已知边界：成功 report 可保留 BuildNodeIR 的 warning；失败仅返回首个结构化 finding；本服务不代表 CompileNode/Core/API/raw patch/Push 或真实 Profile provider 已通过。

## PM 独立验收与文档集成

PM 在自己的 assigned 工作区固定 `d3cf61de56591ea6b233b206ac618733503f68f7`，运行 `PATH=/usr/local/go/bin:$PATH go test ./internal/controller/drafts -run 'Test(ValidateDraft|CompilePreview)' -count=1 -v`，11 个顶层测试及 4 个配置失败子例全部 PASS；日志 `/tmp/pm17-f05-acceptance.log`。现场审阅全部三份产品文件，事务读取块仅搬移复用，未改变 F06 顺序/错误/行为；无业务删除、额外抽象或范围漂移。gofmt 与 diff-check 通过。环境仅补充现有 Go 工具链 PATH，无安装或系统变更。

Worker final `fd1554aacc00f5a9da34da66b572d2428c687189` 只比固定验收提交多本 task 文档；两者产品树 `a524edcdff387ce6ce1ba954b5a97b383aadb661` 相同。后续 PM 提交仅文档，合并产品树按 tracking/PR 最终证据核实，不在本文件虚构尚未生成的 merge SHA。

Supervisor 已授权 PM 唯一集成三个 catalog 文件。本片仅修改 C10-F05 的 name/input/output/calls/debug_event/responsibility/state_contract；C01-F02/F12/F18/F21 仅补 caller C10-F05，新增四条 F05→provider 边。534 个 Function、点数、ownership 与原 caller C02-F19/C19-F01、callee C11-F04 不变；解析 CSV 对比固定基线并核对合同表、caller/callee 双向集合和新增边通过。无新增 Reference ID。唯一分支/Worker 清理与实际 merge 见 tracking 最终回执，不恢复旧 stack/c002/preservation refs。
