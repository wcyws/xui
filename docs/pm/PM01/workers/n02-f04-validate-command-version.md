# N02-F04 ValidateCommandVersion

`common.ValidateCommandVersion(req command.CommandRequest) error` 是纯验证 leaf；唯一支持值为 `command.SchemaVersionV1 = "command.xui/v1"`。该值返回 nil，其他值含零值返回 DomainError：code `node.ipc_command_version_unsupported`、event `COMMAND_VERSION_UNSUPPORTED`、op `ipc.ValidateCommandVersion`，context 含被拒绝的 schema_version。

CommandRequest 后续完整字段见 [N02-F03](n02-f03-handle-command.md)；验证器只消费 SchemaVersion，不引入协商、range、fallback 或多版本框架。

验证来源：GREEN `30a68bf`，accepted head `43f824d9462e161ffc9ce7fd7f64af1632b0e544`。外部 caller test 覆盖支持值、零值、旧值及未来值；focused、race、vet 和当次全量测试通过。

交付来源：[PR #666](https://github.com/wcyws/xui/pull/666)。
