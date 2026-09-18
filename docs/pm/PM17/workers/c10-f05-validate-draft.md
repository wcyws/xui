# C10-F05 — Validate saved Draft

## 任务与恢复

- Function Issue [#1319](https://github.com/wcyws/xui/issues/1319)，PM [tracking #1253](https://github.com/wcyws/xui/issues/1253)，协调 [#1317](https://github.com/wcyws/xui/issues/1317)。
- 唯一分支 `codex/pm17-c10-f05-validate-draft`；基线 `7e5be673666c26f8c57695eaa235d46b4b9c5c3c`。PM `01a0b525-a97f-7332-8485-58ccb24d430d`。Worker 启动待创建核验，产品 PR 待实现。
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

## Reference 与验证

PM 已实读 `MHSanaei/3x-ui` commit `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-255`、`setting.go:446`（副本 `/tmp/pm17-f05-reference`）。采用持久配置读取和中心身份按实际协议装配；拒绝 AddTraffic/资格过滤、healing/defaults、版本兼容和最终配置生成副作用。Worker 自行读实际源码并记录采用证据，不只复制这段结论。

最小验证：真实 app migrations/SQLite 保存 typed Draft 与真实 PM04 身份→ValidateDraft→BuildNodeIR 成功；代表性引用、端口、组合、必填失败及字段定位；缺 Draft 不插入，运行错误 cause 保留；成功/失败读前后持久值不变。运行已有 preview 测试证明搬移复用无行为变化，不扩张覆盖率矩阵。无 workaround 或明确允许的未完成债。
