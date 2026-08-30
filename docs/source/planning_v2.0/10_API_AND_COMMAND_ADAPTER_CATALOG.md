# 10 — HTTP API and Node Command Adapter Catalog

> 历史 API/command 细节，仅用于查来源；当前接口以 active catalog 和代码为准。

# 1. HTTP routes

Rules:

- `C02` handlers only decode/validate transport input, invoke the listed service function and encode stable output/error.
- They never access repositories directly.

| Method | Route | Handler function | Service target |
|---|---|---|---|
| GET | /api/v1/nodes | C02-F08 | C03-F05 |
| POST | /api/v1/nodes | C02-F09 | C03-F01 |
| GET | /api/v1/nodes/{id} | C02-F10 | C03-F04 |
| PATCH | /api/v1/nodes/{id} | C02-F11 | C03-F02 |
| DELETE | /api/v1/nodes/{id} | C02-F12 | C03-F03 |
| POST | /api/v1/nodes/{id}/test-ssh | C02-F13 | C03-F06 |
| POST | /api/v1/nodes/{id}/probe | C02-F14 | C03-F07 |
| POST | /api/v1/nodes/{id}/bootstrap | C02-F15 | C07-F09 |
| POST | /api/v1/nodes/{id}/clone | C02-F16 | C08-F05 |
| GET | /api/v1/nodes/{id}/draft | C02-F17 | C10-F01 |
| PATCH | /api/v1/nodes/{id}/draft | C02-F18 | C10-F02 |
| POST | /api/v1/nodes/{id}/draft/validate | C02-F19 | C10-F05 |
| POST | /api/v1/nodes/{id}/draft/compile | C02-F20 | C10-F06 |
| GET | /api/v1/nodes/{id}/draft/diff | C02-F21 | C10-F07 |
| POST | /api/v1/nodes/{id}/push | C02-F22 | C19-F04 |
| GET | /api/v1/nodes/{id}/revisions | C02-F23 | C10-F11 |
| POST | /api/v1/nodes/{id}/revisions/{revision}/rollback | C02-F24 | C19-F08 |
| GET | /api/v1/clients | C02-F25 | C09-F12 |
| POST | /api/v1/clients | C02-F26 | C09-F01 |
| GET | /api/v1/clients/{id} | C02-F27 | C09-F11 |
| PATCH | /api/v1/clients/{id} | C02-F28 | C09-F02 |
| DELETE | /api/v1/clients/{id} | C02-F29 | C09-F03 |
| POST | /api/v1/clients/{id}/assign | C02-F30 | C09-F04 |
| PATCH | /api/v1/nodes/{node}/clients/{client} | C02-F31 | C09-F05 |
| POST | /api/v1/nodes/{node}/clients/{client}/reset | C02-F32 | C23-F08 |
| GET | /api/v1/nodes/{id}/slots | C02-F33 | C18-F07 |
| POST | /api/v1/nodes/{id}/slots/{slot}/install | C02-F34 | C18-F04 |
| POST | /api/v1/nodes/{id}/slots/{slot}/stage | C02-F35 | C18-F05 |
| POST | /api/v1/nodes/{id}/slots/{slot}/activate | C02-F36 | C18-F06 |
| GET | /api/v1/nodes/{id}/traffic | C02-F37 | C23-F04 |
| POST | /api/v1/nodes/{id}/traffic/reset | C02-F38 | C23-F06 |
| POST | /api/v1/nodes/{id}/inbounds/{inbound}/traffic/reset | C02-F39 | C23-F07 |
| GET | /api/v1/clients/{id}/traffic | C02-F40 | C23-F05 |
| GET | /api/v1/relays | C02-F41 | C20-F11 |
| POST | /api/v1/relays | C02-F42 | C20-F01 |
| PATCH | /api/v1/relays/{id} | C02-F43 | C20-F07 |
| DELETE | /api/v1/relays/{id} | C02-F44 | C20-F08 |
| POST | /api/v1/relays/{id}/deploy | C02-F45 | C20-F13 |
| POST | /api/v1/nodes/{id}/certificates/issue | C02-F46 | C21-F07 |
| POST | /api/v1/nodes/{id}/certificates/renew | C02-F47 | C21-F08 |
| GET | /api/v1/nodes/{id}/certificates | C02-F48 | C21-F09 |
| GET | /api/v1/cloudflare/providers | C02-F65 | C21-F12 |
| POST | /api/v1/cloudflare/providers | C02-F66 | C21-F01 |
| GET | /api/v1/hostnames | C02-F67 | C21-F13 |
| POST | /api/v1/hostnames | C02-F68 | C21-F02 |
| GET | /api/v1/certificate-profiles | C02-F69 | C21-F14 |
| POST | /api/v1/certificate-profiles | C02-F70 | C21-F05 |
| POST | /api/v1/nodes/{id}/system/upgrade | C02-F49 | C25-F03 |
| GET | /api/v1/nodes/{id}/system/kernels | C02-F50 | C25-F04 |
| POST | /api/v1/nodes/{id}/system/kernel/install | C02-F51 | C25-F05 |
| POST | /api/v1/nodes/{id}/system/reboot | C02-F52 | C25-F07 |
| POST | /api/v1/nodes/{id}/commands | C02-F53 | C25-F11 |
| POST | /api/v1/nodes/{id}/dd | C02-F54 | C26-F01 |
| POST | /api/v1/subscriptions/export | C02-F55 | C24-F09 |
| GET | /api/v1/tasks/{id} | C02-F56 | C06-F10 |
| GET | /api/v1/tasks/{id}/events | C02-F57 | C02-F05 |
| GET | /api/v1/dashboard | C02-F58 | C28-F01 |
| GET | /api/v1/templates | C02-F63 | C08-F10 |
| POST | /api/v1/templates | C02-F59 | C08-F01 |
| GET | /api/v1/templates/{id} | C02-F64 | C08-F11 |
| PATCH | /api/v1/templates/{id} | C02-F60 | C08-F02 |
| DELETE | /api/v1/templates/{id} | C02-F61 | C08-F03 |
| POST | /api/v1/templates/{id}/instantiate | C02-F62 | C08-F04 |
| GET | /api/v1/credentials | C02-F71 | C04-F09 |
| POST | /api/v1/credentials | C02-F72 | C04-F01 |
| GET | /api/v1/credentials/{id} | C02-F73 | C04-F08 |
| PATCH | /api/v1/credentials/{id} | C02-F74 | C04-F02 |
| DELETE | /api/v1/credentials/{id} | C02-F75 | C04-F03 |

# 2. Node command registry

Rules:

- All commands travel SSH → `xnode` CLI → Unix Socket → N02 router.
- Target module semantics follow the current provider implementation and active catalog.
- No TCP/HTTP listener is added on the node.
- Long operations stream JSON events through `N02-F05 StreamCommandLogs`.

| Command | Handler function | Target | Mode | Purpose |
|---|---|---|---|---|
| agent.health | N02-F07 | N01-F04 | read-only | Agent health |
| snapshot | N02-F08 | N10-F07 | read-only | Full node snapshot JSON |
| deploy.apply | N02-F09 | N08-F01..F08 | stateful | Apply bundle |
| slot.list | N02-F10 | N07-F01 | read-only | Slot pair |
| slot.activate | N02-F11 | N07-F04 | destructive-local | Manual A/B switch |
| traffic.reset | N02-F12 | N05-F08 | stateful | Explicit counter reset |
| cert.issue | N02-F13 | N09-F03 | stateful | Issue certificate |
| cert.renew | N02-F14 | N09-F04 | stateful | Renew due certificate |
| system.kernel-list | N02-F15 | N11-F03 | read-only | Kernel list |
| system.kernel-install | N02-F16 | N11-F04 | stateful | Kernel install |
| system.upgrade | N02-F17 | N11-F02 | stateful | System upgrade |
| system.reboot | N02-F18 | N11-F08 | destructive-local | Reboot |
| system.command | N02-F19 | N11-F09 | stateful | Custom command |
| state.export | N02-F20 | N12-F04 | read-only | Export node state |
| state.import | N02-F21 | N12-F05 | stateful | Restore node state |
| events.list | N02-F22 | N12-F02 | read-only | Read events |
| events.ack | N02-F23 | N12-F03 | stateful | Ack events |

# 3. Common HTTP handler sequence

```text
C02 handler
  → C02-F02 DecodeJSON
  → provider Service function
  → C02-F03 WriteAPIResult
on error:
  → C02-F04 MapDomainError
```

# 4. Common node command sequence

```text
N02-F03 HandleCommand
  → N02-F04 ValidateCommandVersion
  → registered N02 Handle* command
  → provider Node function(s)
  → N02-F05 StreamCommandLogs when applicable
  → structured CommandResponse
panic:
  → N02-F06 RecoverCommandPanic
```

# 5. Adapter acceptance

- every route/command has exactly one handler;
- every handler has exactly one primary service target;
- any secondary direct calls appear in the Function Catalog;
- no handler owns business state;
- route/command errors map to stable provider error codes;
- provider/consumer tests confirm request/response schema.
