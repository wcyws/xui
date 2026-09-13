# N02-F03 HandleCommand：单请求连接

`(*CommandRegistry).HandleCommand(net.Conn) error` 拥有一个已接受连接：读一条 LF 终止 JSON→decode/required fields→ValidateCommandVersion→LookupCommand→RecoverCommandPanic→handler→一次最终 NDJSON response→close。

请求字段为 schema_version=`command.xui/v1`、非空 opaque request_id、exact command registry key、任意 JSON payload。handler 接收去掉末尾 LF 的完整请求 JSON，不仅是 payload。合法命令以注册表和当前领域合同为准。

成功 response 为 `{type:"response",request_id,ok:true,data}`；handler nil success 对应 JSON null，其他成功 bytes 必须为一个合法 JSON value。失败为 `{type:"response",request_id,ok:false,error:{code,message,context}}`；忽略伴随 error 的 handler bytes。DomainError 只暴露 code/message/context，普通错误使用 internal/generic message；不暴露 cause、stack、panic value 或 op。

无效请求使用 `node.ipc_command_request_invalid`，未知命令使用 `node.ipc_command_not_found`；version/panic 身份由各自 provider 保持。可解码 request_id 原样回显，无法恢复 ID 时为空。函数不接受连接、不循环、不流式写日志。

验证来源：实现 `6a683de8e7d6c80bc35226ff70d8e463803150e5`，真实 Agent-health handler boundary 修正 `a6c8f88c3f3346cb3c0e59c95330c8d7ed1266b7`。focused HandleCommand、race、vet 通过；当次全量测试仅既存 root-sensitive listener permission probe 失败，已在基线 `0bccb4b3502bf0a32bd320b715ae74114b7b3141` 复现，不能把该结果写成全量通过。

交付来源：[PR #708](https://github.com/wcyws/xui/pull/708)。
