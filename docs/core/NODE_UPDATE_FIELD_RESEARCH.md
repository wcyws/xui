# C02-F11 Node PATCH 字段命名核查

## 结论

`PATCH /api/v1/nodes/{id}` 推荐使用：

```json
{
  "alias": "edge-hk-01",
  "host": "node.example.com",
  "ssh_port": 2222,
  "credential_id": "cred-01"
}
```

即冻结为 `alias`、`host`、`ssh_port`、`credential_id`。字段缺失表示不修改；按已确认的产品决定，显式 `null` 应作为非法输入拒绝。

理由不是照抄 Xray 或 sing-box，而是：这些名字与本仓库同一 Node 资源的数据库、领域 patch、读取 API 和前端 DTO 已完全一致；`ssh_port` 又能明确区别代理端口、面板 API 端口和 Agent 服务端口，`credential_id` 明确表达对独立凭据资源的引用。

## 上游核查

| 来源 | 实际字段 | 能否直接套用 |
|---|---|---|
| Xray-core | 出站标识是 `tag`；代理目标常用 `address` / `port`；入站监听是 `listen` / `port`。见官方 [OutboundObject](https://xtls.github.io/en/config/outbound.html)、[VLESS outbound](https://xtls.github.io/en/config/outbounds/vless.html) 和 [InboundObject](https://xtls.github.io/en/config/inbound.html)。 | 不能。它们描述代理数据面，不描述 Controller 管理节点的 SSH 地址、SSH 端口或凭据引用。 |
| sing-box | 通用出站标识是 `tag`；代理目标常用 `server` / `server_port`。其 SSH outbound 也使用 `server` / `server_port`，认证字段为内联的 `user`、`password`、`private_key` 等。见官方 [Outbound](https://sing-box.sagernet.org/configuration/outbound/)、[SOCKS outbound](https://sing-box.sagernet.org/configuration/outbound/socks/) 和 [SSH outbound](https://sing-box.sagernet.org/configuration/outbound/ssh/)。 | 不能。sing-box SSH outbound 是流量代理出站，不是控制面节点运维；它也没有独立 `credential_id` 引用。 |
| 3x-ui 多节点 | Node 写入/读取合同使用 `name`、`address`、`port`、`apiToken`；token 写入后只返回 `hasApiToken`。见上游 [Node schema](https://github.com/MHSanaei/3x-ui/blob/main/frontend/src/schemas/node.ts) 与 [Go Node contract](https://github.com/MHSanaei/3x-ui/blob/main/internal/web/service/node_contract.go)。 | 只能证明同类面板偏好明确的资源字段；该 `port` 是远端面板 API 端口，`apiToken` 也不是 SSH credential resource ID。 |
| Marzban | Node/NodeModify 使用 `name`、`address`、`port`、`api_port`。见上游 [Node models](https://github.com/Gozargah/Marzban/blob/master/app/models/node.py) 与 [Node router](https://github.com/Gozargah/Marzban/blob/master/app/routers/node.py)。 | 不能直接套用。`port` / `api_port` 是 Marzban Node 服务与 Xray API 通道，不是 SSH。 |
| Remnawave | Node create/update 使用 `name`、`address`、`port`，另有配置档案等引用。见上游 [create contract](https://github.com/remnawave/backend/blob/main/libs/contract/commands/nodes/create.command.ts)、[update contract](https://github.com/remnawave/backend/blob/main/libs/contract/commands/nodes/update.command.ts) 和 [Node schema](https://github.com/remnawave/backend/blob/main/libs/contract/models/nodes.schema.ts)。 | 不能直接套用。其 node `port` 是 Remnawave 节点连接字段，并非 SSH 端口，也没有与本项目等价的 SSH credential reference。 |

因此，Xray/sing-box 只适合说明代理配置各自的原生命名，不能替 C02-F11 决定控制面字段。尤其不应把 `host` 改成 `address`/`server`，或把 `ssh_port` 改成 `port`/`server_port`，来制造并不存在的兼容性。

## 本仓库既有合同

- [`migrations/controller/nodes/migrations.go`](../../migrations/controller/nodes/migrations.go) 的 Node 持久化列已经是 `alias`、`host`、`ssh_port`、`credential_id`，且 `credential_id` 外键引用 `ssh_credentials(id)`。
- [`internal/controller/nodes/update.go`](../../internal/controller/nodes/update.go) 的 `UpdateNodePatch` 已对应 `Alias`、`Host`、`SSHPort`、`CredentialID`。
- [`internal/controller/httpapi/nodes/handler.go`](../../internal/controller/httpapi/nodes/handler.go) 的列表响应已经稳定输出 `alias`、`host`、`ssh_port`、`credential_id`；同文件的创建请求仍使用 `port`、`credential`，形成当前待裁决的不对称。
- [`web/src/api/restApiClient.ts`](../../web/src/api/restApiClient.ts) 已按 `ssh_port`、`credential_id` 读取生产 Node 列表。

对于同一个 REST resource，PATCH 沿用读取表示比沿用早期 create-only 别名更一致，也避免客户端维护两套字段翻译。因此 C02-F11 不应继续使用 create DTO 的 `port` / `credential`。
