# 02 — PM Lane and Module Ownership

> **历史规划证据，不是 current canonical。** 本文件保留原始规划与细节追溯，不定义 current Role、PM
> ownership、启动、Git、合并或并发规范。当前权威入口与覆盖关系只认
> [`docs/source/README.md`](../README.md)、[`docs/user/USER_REQUIREMENTS.md`](../../user/USER_REQUIREMENTS.md)
> 和 [`docs/core/PRODUCT.md`](../../core/PRODUCT.md)。下方历史正文保持原样，仅作证据。

This file is the quantitative assignment map used by the Global Agent.

## Cross-lane dependency DAG

```text
PM00 Platform/Contracts
├── PM01 Node Access/Bootstrap
├── PM02 Xray Model/Compiler
│   └── PM03 Deployment/Slots
│       ├── PM04 Traffic/Autonomy
│       ├── PM05 Relay/Certificates
│       └── PM06 System Ops/DD
└── PM07 UX can scaffold against mocks, but final integration waits for all service contracts
```

Rules:

- A module appears in exactly one lane.
- A PM integration target has one writer.
- Cross-PM calls use the published interface; the provider PM owns that interface.
- The consumer PM owns adaptation to the provider interface.
- Any contract change is registered through the Global Agent before Worker directives change.
- PM07 may build UI shells early, but API/schema-dependent acceptance waits for provider contracts.


# PM00 — Platform, Contracts & Control Runtime

**Outcome:** Controller bootstrap, persistence, HTTP/event transport, task engine, node IPC contracts and node local state.

- Integration target: `integration/pm00-platform`
- Single writer: `PM00`
- Depends on PM lanes: none
- Modules: C00, C01, C02, C06, N02, N03
- Functions: 199
- Function points: 523
- PM-owned glue/interface functions: 105
- Worker-implementable frozen functions: 94
- Worker packages: 19

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C00 | Controller App Bootstrap | cmd/controller; internal/controller/app | 8 | 22 | none | C01, C02, C05, C22 |
| C01 | Controller Database & Repositories | internal/controller/store; migrations/controller | 61 | 128 | C00, C02, C03, C04, C06, C08, C09, C10, C19, C20, C21, C22, C23, C26, C27, C28 | none |
| C02 | HTTP API & Event Stream | internal/controller/httpapi | 75 | 225 | C00 | C01, C03, C04, C06, C07, C08, C09, C10, C18, C19, C20, C21, C23, C24, C25, C26, C28 |
| C06 | Task Engine | internal/controller/tasks | 10 | 30 | C02, C03, C07, C21, C22, C28 | C01 |
| N02 | Unix Socket Command Router | internal/node/ipc; internal/contracts/command | 23 | 68 | N01 | N05, N07, N08, N09, N10, N11, N12 |
| N03 | Node SQLite State | internal/node/state; migrations/node | 22 | 50 | N01, N05, N06, N07, N08, N09, N12 | none |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C00-F02 | OpenControllerDB(cfg) | C00 | 3 | C01-F05 | APP_DB_OPEN；失败返回 DB_OPEN_FAILED |
| C00-F03 | RunControllerMigrations(db) | C00 | 3 | C01-F01 | APP_DB_MIGRATION_START/DONE |
| C00-F05 | StartController(ctx) | C00 | 3 | C02-F01, C22-F01 | APP_START；任一组件失败终止启动 |
| C02-F01 | BuildRouter(services) | C02 | 3 | leaf/actor | 启动时打印路由数量 |
| C02-F02 | DecodeJSON(r, dst) | C02 | 3 | leaf/actor | API_BAD_JSON |
| C02-F03 | WriteAPIResult(w, result) | C02 | 3 | leaf/actor | 附 request_id |
| C02-F04 | MapDomainError(err) | C02 | 3 | leaf/actor | 未知错误为 INTERNAL_ERROR |
| C02-F05 | StreamTaskEvents(taskID) | C02 | 3 | C01-F31 | 断开不取消后台任务 |
| C02-F06 | DownloadArtifact(id) | C02 | 3 | C01-F33 | 文件不存在返回 404 |
| C02-F07 | ServeSPA(path) | C02 | 3 | leaf/actor | API 路由不得被 SPA fallback 吞掉 |
| C06-F01 | CreateTask(kind, nodeID, payload) | C06 | 3 | C01-F27 | 返回 task_id |
| C06-F03 | RunTask(ctx, taskID) | C06 | 3 | C01-F28, C01-F29 | queued->running->success/failed |
| C06-F04 | SetPhase(taskID, phase, progress) | C06 | 3 | C01-F29 | phase 使用稳定枚举 |
| C06-F05 | AppendLog(taskID, stream, message) | C06 | 3 | C01-F30 | 单条限制大小，超长分片 |
| C06-F06 | AttachArtifact(taskID, file) | C06 | 3 | C01-F32 | 编译 JSON、备份、日志 |
| C06-F08 | RetryTask(taskID) | C06 | 3 | C01-F28, C06-F01 | 原任务保留 |
| C06-F09 | ListTasks(filter) | C06 | 3 | C01-F34 | 默认倒序 |
| N02-F03 | HandleCommand(conn) | N02 | 3 | N02-F04, N02-F06, N02-F05, N02-F07, N02-F08, N02-F09, N02-F10, N02-F11, N02-F12, N02-F13, N02-F14, N02-F15, N02-F16, N02-F17, N02-F18, N02-F19, N02-F20, N02-F21, N02-F22, N02-F23 | 带 request_id |
| C02-F08 | HandleListNodes(w,r) | C02 | 3 | C03-F05, C02-F02, C02-F03 | API_NODE_LIST |
| C02-F09 | HandleCreateNode(w,r) | C02 | 3 | C03-F01, C02-F02, C02-F03 | API_NODE_CREATE |
| C02-F10 | HandleGetNode(w,r) | C02 | 3 | C03-F04, C02-F02, C02-F03 | API_NODE_GET |
| C02-F11 | HandleUpdateNode(w,r) | C02 | 3 | C03-F02, C02-F02, C02-F03 | API_NODE_UPDATE |
| C02-F12 | HandleDeleteNode(w,r) | C02 | 3 | C03-F03, C02-F02, C02-F03 | API_NODE_DELETE |
| C02-F13 | HandleTestNodeSSH(w,r) | C02 | 3 | C03-F06, C02-F02, C02-F03 | API_NODE_TEST_SSH |
| C02-F14 | HandleProbeNode(w,r) | C02 | 3 | C03-F07, C02-F02, C02-F03 | API_NODE_PROBE |
| C02-F15 | HandleBootstrapNode(w,r) | C02 | 3 | C07-F09, C02-F02, C02-F03 | API_NODE_BOOTSTRAP |
| C02-F16 | HandleCloneNode(w,r) | C02 | 3 | C08-F05, C02-F02, C02-F03, C03-F09 | API_NODE_CLONE |
| C02-F17 | HandleGetDraft(w,r) | C02 | 3 | C10-F01, C02-F02, C02-F03 | API_DRAFT_GET |
| C02-F18 | HandlePatchDraft(w,r) | C02 | 3 | C10-F02, C02-F02, C02-F03 | API_DRAFT_PATCH |
| C02-F19 | HandleValidateDraft(w,r) | C02 | 3 | C10-F05, C02-F02, C02-F03 | API_DRAFT_VALIDATE |
| C02-F20 | HandleCompileDraft(w,r) | C02 | 3 | C10-F06, C02-F02, C02-F03 | API_DRAFT_COMPILE |
| C02-F21 | HandleDiffDraft(w,r) | C02 | 3 | C10-F07, C02-F02, C02-F03 | API_DRAFT_DIFF |
| C02-F22 | HandlePushNode(w,r) | C02 | 3 | C19-F04, C02-F02, C02-F03 | API_NODE_PUSH |
| C02-F23 | HandleListRevisions(w,r) | C02 | 3 | C02-F02, C02-F03, C10-F11 | API_REVISION_LIST |
| C02-F24 | HandleRollbackRevision(w,r) | C02 | 3 | C19-F08, C02-F02, C02-F03 | API_REVISION_ROLLBACK |
| C02-F25 | HandleListClients(w,r) | C02 | 3 | C02-F02, C02-F03, C09-F12 | API_CLIENT_LIST |
| C02-F26 | HandleCreateClient(w,r) | C02 | 3 | C09-F01, C02-F02, C02-F03 | API_CLIENT_CREATE |
| C02-F27 | HandleGetClient(w,r) | C02 | 3 | C02-F02, C02-F03, C09-F11 | API_CLIENT_GET |
| C02-F28 | HandleUpdateClient(w,r) | C02 | 3 | C09-F02, C02-F02, C02-F03 | API_CLIENT_UPDATE |
| C02-F29 | HandleDeleteClient(w,r) | C02 | 3 | C09-F03, C02-F02, C02-F03 | API_CLIENT_DELETE |
| C02-F30 | HandleAssignClient(w,r) | C02 | 3 | C09-F04, C02-F02, C02-F03 | API_CLIENT_ASSIGN |
| C02-F31 | HandlePatchNodeClient(w,r) | C02 | 3 | C09-F05, C02-F02, C02-F03 | API_NODE_CLIENT_PATCH |
| C02-F32 | HandleResetNodeClient(w,r) | C02 | 3 | C23-F08, C02-F02, C02-F03 | API_NODE_CLIENT_RESET |
| C02-F33 | HandleGetSlots(w,r) | C02 | 3 | C18-F07, C02-F02, C02-F03 | API_SLOT_LIST |
| C02-F34 | HandleInstallSlot(w,r) | C02 | 3 | C18-F04, C02-F02, C02-F03 | API_SLOT_INSTALL |
| C02-F35 | HandleStageSlot(w,r) | C02 | 3 | C18-F05, C02-F02, C02-F03 | API_SLOT_STAGE |
| C02-F36 | HandleActivateSlot(w,r) | C02 | 3 | C18-F06, C02-F02, C02-F03 | API_SLOT_ACTIVATE |
| C02-F37 | HandleGetNodeTraffic(w,r) | C02 | 3 | C23-F04, C02-F02, C02-F03 | API_TRAFFIC_GET |
| C02-F38 | HandleResetNodeTraffic(w,r) | C02 | 3 | C23-F06, C02-F02, C02-F03 | API_TRAFFIC_NODE_RESET |
| C02-F39 | HandleResetInboundTraffic(w,r) | C02 | 3 | C23-F07, C02-F02, C02-F03 | API_TRAFFIC_INBOUND_RESET |
| C02-F40 | HandleGetClientTraffic(w,r) | C02 | 3 | C23-F05, C02-F02, C02-F03 | API_TRAFFIC_CLIENT_GET |
| C02-F41 | HandleListRelays(w,r) | C02 | 3 | C02-F02, C02-F03, C20-F11 | API_RELAY_LIST |
| C02-F42 | HandleCreateRelay(w,r) | C02 | 3 | C20-F01, C02-F02, C02-F03 | API_RELAY_CREATE |
| C02-F43 | HandleUpdateRelay(w,r) | C02 | 3 | C20-F07, C02-F02, C02-F03 | API_RELAY_UPDATE |
| C02-F44 | HandleDeleteRelay(w,r) | C02 | 3 | C20-F08, C02-F02, C02-F03 | API_RELAY_DELETE |
| C02-F45 | HandleDeployRelay(w,r) | C02 | 3 | C02-F02, C02-F03, C20-F13 | API_RELAY_DEPLOY |
| C02-F46 | HandleIssueCertificate(w,r) | C02 | 3 | C21-F07, C02-F02, C02-F03 | API_CERT_ISSUE |
| C02-F47 | HandleRenewCertificate(w,r) | C02 | 3 | C21-F08, C02-F02, C02-F03 | API_CERT_RENEW |
| C02-F48 | HandleGetCertificateStatus(w,r) | C02 | 3 | C21-F09, C02-F02, C02-F03 | API_CERT_STATUS |
| C02-F49 | HandleSystemUpgrade(w,r) | C02 | 3 | C25-F03, C02-F02, C02-F03 | API_SYSTEM_UPGRADE |
| C02-F50 | HandleKernelList(w,r) | C02 | 3 | C25-F04, C02-F02, C02-F03 | API_KERNEL_LIST |
| C02-F51 | HandleKernelInstall(w,r) | C02 | 3 | C25-F05, C02-F02, C02-F03 | API_KERNEL_INSTALL |
| C02-F52 | HandleNodeReboot(w,r) | C02 | 3 | C25-F07, C02-F02, C02-F03 | API_NODE_REBOOT |
| C02-F53 | HandleRunCommand(w,r) | C02 | 3 | C25-F11, C02-F02, C02-F03 | API_COMMAND_RUN |
| C02-F54 | HandleStartDD(w,r) | C02 | 3 | C26-F01, C02-F02, C02-F03 | API_DD_START |
| C02-F55 | HandleExportSubscription(w,r) | C02 | 3 | C02-F02, C02-F03, C24-F09 | API_EXPORT_SUBSCRIPTION |
| C02-F56 | HandleGetTask(w,r) | C02 | 3 | C02-F02, C02-F03, C06-F10 | API_TASK_GET |
| C02-F57 | HandleTaskEvents(w,r) | C02 | 3 | C02-F05, C02-F02, C02-F03 | API_TASK_EVENTS |
| C02-F58 | HandleDashboardSummary(w,r) | C02 | 3 | C28-F01, C02-F02, C02-F03 | API_DASHBOARD |
| C02-F59 | HandleCreateTemplate(w,r) | C02 | 3 | C08-F01, C02-F02, C02-F03 | API_TEMPLATE_CREATE |
| C02-F60 | HandleUpdateTemplate(w,r) | C02 | 3 | C08-F02, C02-F02, C02-F03 | API_TEMPLATE_UPDATE |
| C02-F61 | HandleDeleteTemplate(w,r) | C02 | 3 | C08-F03, C02-F02, C02-F03 | API_TEMPLATE_DELETE |
| C02-F62 | HandleInstantiateTemplate(w,r) | C02 | 3 | C08-F04, C02-F02, C02-F03 | API_TEMPLATE_INSTANTIATE |
| N02-F07 | HandleAgentHealth(req) | N02 | 3 | leaf/actor | CMD_AGENT_HEALTH |
| N02-F08 | HandleSnapshot(req) | N02 | 3 | N10-F07 | CMD_SNAPSHOT |
| N02-F09 | HandleDeployApply(req) | N02 | 3 | N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08 | CMD_DEPLOY_APPLY |
| N02-F10 | HandleSlotList(req) | N02 | 3 | N07-F01 | CMD_SLOT_LIST |
| N02-F11 | HandleSlotActivate(req) | N02 | 3 | N07-F04 | CMD_SLOT_ACTIVATE |
| N02-F12 | HandleTrafficReset(req) | N02 | 3 | N05-F08 | CMD_TRAFFIC_RESET |
| N02-F13 | HandleCertificateIssue(req) | N02 | 3 | N09-F03 | CMD_CERT_ISSUE |
| N02-F14 | HandleCertificateRenew(req) | N02 | 3 | N09-F04 | CMD_CERT_RENEW |
| N02-F15 | HandleKernelList(req) | N02 | 3 | N11-F03 | CMD_KERNEL_LIST |
| N02-F16 | HandleKernelInstall(req) | N02 | 3 | N11-F04 | CMD_KERNEL_INSTALL |
| N02-F17 | HandleSystemUpgrade(req) | N02 | 3 | N11-F02 | CMD_SYSTEM_UPGRADE |
| N02-F18 | HandleSystemReboot(req) | N02 | 3 | N11-F08 | CMD_SYSTEM_REBOOT |
| N02-F19 | HandleCustomCommand(req) | N02 | 3 | N11-F09 | CMD_CUSTOM_COMMAND |
| N02-F20 | HandleStateExport(req) | N02 | 3 | N12-F04 | CMD_STATE_EXPORT |
| N02-F21 | HandleStateImport(req) | N02 | 3 | N12-F05 | CMD_STATE_IMPORT |
| N02-F22 | HandleEventList(req) | N02 | 3 | N12-F02 | CMD_EVENT_LIST |
| N02-F23 | HandleEventAck(req) | N02 | 3 | N12-F03 | CMD_EVENT_ACK |
| C06-F10 | GetTask(taskID) | C06 | 3 | C01-F28 | TASK_GET |
| C02-F63 | HandleListTemplates(w,r) | C02 | 3 | C08-F10, C02-F02, C02-F03 | API_TEMPLATE_LIST |
| C02-F64 | HandleGetTemplate(w,r) | C02 | 3 | C08-F11, C02-F02, C02-F03 | API_TEMPLATE_GET |
| C02-F65 | HandleListCloudflareProviders(w,r) | C02 | 3 | C21-F12, C02-F02, C02-F03 | API_CF_PROVIDER_LIST |
| C02-F66 | HandleCreateCloudflareProvider(w,r) | C02 | 3 | C21-F01, C02-F02, C02-F03 | API_CF_PROVIDER_CREATE |
| C02-F67 | HandleListHostnames(w,r) | C02 | 3 | C21-F13, C02-F02, C02-F03 | API_HOSTNAME_LIST |
| C02-F68 | HandleCreateHostname(w,r) | C02 | 3 | C21-F02, C02-F02, C02-F03 | API_HOSTNAME_CREATE |
| C02-F69 | HandleListCertificateProfiles(w,r) | C02 | 3 | C21-F14, C02-F02, C02-F03 | API_CERT_PROFILE_LIST |
| C02-F70 | HandleCreateCertificateProfile(w,r) | C02 | 3 | C21-F05, C02-F02, C02-F03 | API_CERT_PROFILE_CREATE |
| C02-F71 | HandleListCredentials(w,r) | C02 | 3 | C04-F09, C02-F02, C02-F03 | API_CREDENTIAL_LIST |
| C02-F72 | HandleCreateCredential(w,r) | C02 | 3 | C04-F01, C02-F02, C02-F03 | API_CREDENTIAL_CREATE |
| C02-F73 | HandleGetCredential(w,r) | C02 | 3 | C04-F08, C02-F02, C02-F03 | API_CREDENTIAL_GET |
| C02-F74 | HandleUpdateCredential(w,r) | C02 | 3 | C04-F02, C02-F02, C02-F03 | API_CREDENTIAL_UPDATE |
| C02-F75 | HandleDeleteCredential(w,r) | C02 | 3 | C04-F03, C02-F02, C02-F03 | API_CREDENTIAL_DELETE |
| C00-F08 | WireCredentialInvalidation(credentialEvents, sshPool) | C00 | 3 | C05-F03 | APP_WIRE_CREDENTIAL_INVALIDATION |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM00-001 | C00 | 10 | C00-F01, C00-F04, C00-F06, C00-F07 | cmd/controller; internal/controller/app | contract gate only |
| WP-PM00-002 | C01 | 14 | C01-F01, C01-F02, C01-F03, C01-F04 | internal/controller/store; migrations/controller | contract gate only |
| WP-PM00-003 | C01 | 12 | C01-F05, C01-F06, C01-F07, C01-F08, C01-F09, C01-F10 | internal/controller/store; migrations/controller | WP-PM00-002 |
| WP-PM00-004 | C01 | 12 | C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16 | internal/controller/store; migrations/controller | WP-PM00-003 |
| WP-PM00-005 | C01 | 12 | C01-F17, C01-F18, C01-F19, C01-F20, C01-F21, C01-F22 | internal/controller/store; migrations/controller | WP-PM00-004 |
| WP-PM00-006 | C01 | 12 | C01-F23, C01-F24, C01-F25, C01-F26, C01-F27, C01-F28 | internal/controller/store; migrations/controller | WP-PM00-005 |
| WP-PM00-007 | C01 | 12 | C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 | internal/controller/store; migrations/controller | WP-PM00-006 |
| WP-PM00-008 | C01 | 12 | C01-F35, C01-F36, C01-F37, C01-F38, C01-F39, C01-F40 | internal/controller/store; migrations/controller | WP-PM00-007 |
| WP-PM00-009 | C01 | 12 | C01-F41, C01-F42, C01-F43, C01-F44, C01-F45, C01-F46 | internal/controller/store; migrations/controller | WP-PM00-008 |
| WP-PM00-010 | C01 | 12 | C01-F47, C01-F48, C01-F49, C01-F50, C01-F51, C01-F52 | internal/controller/store; migrations/controller | WP-PM00-009 |
| WP-PM00-011 | C01 | 12 | C01-F53, C01-F54, C01-F55, C01-F56, C01-F57, C01-F58 | internal/controller/store; migrations/controller | WP-PM00-010 |
| WP-PM00-012 | C01 | 6 | C01-F59, C01-F60, C01-F61 | internal/controller/store; migrations/controller | WP-PM00-011 |
| WP-PM00-013 | C06 | 6 | C06-F02, C06-F07 | internal/controller/tasks | contract gate only |
| WP-PM00-014 | N02 | 14 | N02-F01, N02-F02, N02-F04, N02-F05, N02-F06 | internal/node/ipc; internal/contracts/command | contract gate only |
| WP-PM00-015 | N03 | 12 | N03-F01, N03-F02, N03-F03, N03-F04, N03-F05, N03-F06 | internal/node/state; migrations/node | contract gate only |
| WP-PM00-016 | N03 | 10 | N03-F07, N03-F08, N03-F09, N03-F10, N03-F11 | internal/node/state; migrations/node | WP-PM00-015 |
| WP-PM00-017 | N03 | 14 | N03-F12, N03-F13, N03-F14, N03-F15 | internal/node/state; migrations/node | WP-PM00-016 |
| WP-PM00-018 | N03 | 12 | N03-F16, N03-F17, N03-F18, N03-F19, N03-F20, N03-F21 | internal/node/state; migrations/node | WP-PM00-017 |
| WP-PM00-019 | N03 | 2 | N03-F22 | internal/node/state; migrations/node | WP-PM00-018 |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM01 — Node Access, Inventory & Bootstrap

**Outcome:** Node records, root credentials, SSH/SFTP, one-click bootstrap, node package installation and agent lifecycle.

- Integration target: `integration/pm01-node-access`
- Single writer: `PM01`
- Depends on PM lanes: PM00
- Modules: C03, C04, C05, C07, N00, N01
- Functions: 50
- Function points: 157
- PM-owned glue/interface functions: 36
- Worker-implementable frozen functions: 14
- Worker packages: 6

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C03 | Node Inventory | internal/controller/nodes | 10 | 30 | C02, C28 | C01, C04, C05, C06, C10, C22 |
| C04 | SSH Credentials | internal/controller/credentials | 9 | 27 | C02, C03, C05 | C01 |
| C05 | SSH/SFTP Transport | internal/controller/sshtransport | 10 | 31 | C00, C03, C07, C18, C19, C21, C22, C23, C25, C26, C27 | C04 |
| C07 | Node Bootstrap | internal/controller/bootstrap | 9 | 31 | C02, C26 | C05, C06 |
| N00 | Node Layout & Installer | cmd/xnode; internal/node/install | 6 | 18 | none | none |
| N01 | xnode-agent Lifecycle | cmd/xnode-agent; internal/node/agent | 6 | 20 | none | N02, N03, N05, N06, N09, N12 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C03-F01 | CreateNode(input) | C03 | 3 | C01-F06 | NODE_CREATED |
| C03-F02 | UpdateNode(nodeID, patch) | C03 | 3 | C01-F07, C01-F08, C05-F03 | 连接字段变更后清空连接缓存 |
| C03-F03 | DeleteNode(nodeID) | C03 | 3 | C01-F09 | 有关联 Draft/Revision 时要求 UI 明确选择级联 |
| C03-F04 | GetNode(nodeID) | C03 | 3 | C01-F07, C01-F36 | 不实时 SSH |
| C03-F05 | ListNodes(filter) | C03 | 3 | C01-F10 | 状态来自最近 Snapshot |
| C03-F06 | TestNodeSSH(nodeID) | C03 | 3 | C04-F04, C05-F01, C05-F04 | 显示 DNS、TCP、认证、命令阶段 |
| C03-F07 | ProbeNodeNow(nodeID) | C03 | 3 | C06-F01 | 不修改配置 |
| C03-F08 | RefreshNodeSnapshot(nodeID) | C03 | 3 | C05-F04, C22-F03, C22-F04 | NODE_SNAPSHOT_UPDATED |
| C03-F09 | CloneNodeRecord(sourceID, overrides) | C03 | 3 | C01-F07, C01-F06 | 配置复制由 Template/Draft 模块完成 |
| C03-F10 | SetNodeTrafficPolicy(nodeID, policy) | C03 | 3 | C10-F02 | 不直接修改远端 |
| C04-F01 | CreateCredential(input) | C04 | 3 | C04-F06, C01-F57 | UI 返回 masked 字段 |
| C04-F02 | UpdateCredential(id, patch) | C04 | 3 | C04-F06, C01-F58, C01-F59 | 通知 SSH Pool 丢弃相关连接 |
| C04-F03 | DeleteCredential(id) | C04 | 3 | C01-F61 | 被引用返回 CREDENTIAL_IN_USE |
| C04-F04 | ResolveAuth(id) | C04 | 3 | C04-F07, C01-F58 | 不写日志明文 |
| C05-F02 | GetConnection(nodeID) | C05 | 3 | C04-F04, C05-F01 | 记录 connect_count |
| C05-F04 | Run(ctx, nodeID, command, stdin) | C05 | 3 | C05-F02 | 记录 command_name，不记录 secret 参数 |
| C05-F05 | RunStream(ctx, nodeID, command, sink) | C05 | 4 | C05-F02 | Task 页面实时显示 |
| C05-F06 | Upload(ctx, nodeID, local, remote) | C05 | 3 | C05-F02 | 显示 bytes 和速度 |
| C05-F07 | Download(ctx, nodeID, remote, local) | C05 | 3 | C05-F02 | 支持状态/备份文件 |
| C05-F08 | WriteRemoteAtomic(nodeID, path, data, mode) | C05 | 3 | C05-F02 | 仅用于 bootstrap 小文件；配置部署走 bundle |
| C05-F09 | RemoteStat(nodeID, path) | C05 | 3 | C05-F02 | 不存在不算 SSH 失败 |
| C05-F10 | Ping(nodeID) | C05 | 3 | C05-F02 | 与网络代理测速区分 |
| C07-F02 | ProbeBootstrapEnvironment(nodeID) | C07 | 3 | C05-F04 | 只阻止明确不支持 OS/arch |
| C07-F03 | UploadNodeBinaries(plan) | C07 | 3 | C05-F06 | P0 默认 Controller 上传 xnode，Xray 可官方下载 |
| C07-F04 | InstallNodeLayout(plan) | C07 | 3 | C05-F05 | BOOTSTRAP_LAYOUT |
| C07-F05 | InstallNodeSystemd(plan) | C07 | 3 | C05-F05 | systemctl daemon-reload |
| C07-F06 | InitializeNodeState(plan) | C07 | 3 | C05-F05 | 写 node_id 与 state.db |
| C07-F07 | InstallInitialSlots(plan) | C07 | 3 | C05-F05 | BOOTSTRAP_SLOTS |
| C07-F08 | VerifyBootstrap(nodeID) | C07 | 3 | C05-F04 | 成功后 Node 标记 managed |
| C07-F09 | RunOneClickBootstrap(nodeID, options) | C07 | 8 | C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C06-F01 | 任一步失败保留日志，允许重试 |
| N01-F01 | RunAgent(ctx, cfg) | N01 | 5 | N01-F02, N03-F01, N03-F02, N02-F01, N01-F03 | AGENT_START |
| N01-F03 | StartSchedulers(ctx) | N01 | 3 | N05-F01, N06-F01, N09-F04, N12-F06 | 每个 job 独立 recover |
| N01-F04 | AgentHealth() | N01 | 3 | N03-F01 | core-neutral health；P0 Xray probe；供 snapshot |
| N01-F06 | ShutdownAgent(ctx) | N01 | 3 | N05-F01 | AGENT_STOP |
| C04-F08 | GetCredential(id) | C04 | 3 | C01-F58, C04-F05 | CREDENTIAL_GET |
| C04-F09 | ListCredentials() | C04 | 3 | C01-F60 | CREDENTIAL_LIST |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM01-001 | C04 | 9 | C04-F05, C04-F06, C04-F07 | internal/controller/credentials | contract gate only |
| WP-PM01-002 | C05 | 6 | C05-F01, C05-F03 | internal/controller/sshtransport | contract gate only |
| WP-PM01-003 | C07 | 2 | C07-F01 | internal/controller/bootstrap | contract gate only |
| WP-PM01-004 | N00 | 12 | N00-F01, N00-F02, N00-F03, N00-F04 | cmd/xnode; internal/node/install | contract gate only |
| WP-PM01-005 | N00 | 6 | N00-F05, N00-F06 | cmd/xnode; internal/node/install | WP-PM01-004 |
| WP-PM01-006 | N01 | 6 | N01-F02, N01-F05 | cmd/xnode-agent; internal/node/agent | contract gate only |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM02 — Xray Domain Model, Configuration & Compiler

**Outcome:** Global clients, node drafts, normalized IR, modern Xray protocol/transport/security models, advanced stream fields and compiler.

- Integration target: `integration/pm02-xray-config`
- Single writer: `PM02`
- Depends on PM lanes: PM00
- Modules: C09, C10, C11, C12, C13, C14, C15, C16, C17
- Functions: 89
- Function points: 253
- PM-owned glue/interface functions: 46
- Worker-implementable frozen functions: 43
- Worker packages: 12

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C09 | Global Client & Node Binding | internal/controller/clients | 12 | 36 | C02, C08, C20, C23, C24 | C01, C10 |
| C10 | Node Draft & Revision | internal/controller/drafts | 11 | 35 | C02, C03, C08, C09, C19, C20, C21, C23, C27 | C01, C11, C17 |
| C11 | Xray Neutral Model / IR | internal/xraymodel/ir | 7 | 19 | C10 | C12, C13 |
| C12 | Inbound Configuration | internal/xraymodel/inbound | 10 | 27 | C08, C11, C20, C21 | none |
| C13 | Outbound Configuration | internal/xraymodel/outbound | 12 | 28 | C08, C11, C20 | none |
| C14 | Transport Configuration | internal/xraymodel/transport | 9 | 23 | C17 | none |
| C15 | Security Configuration | internal/xraymodel/security | 8 | 20 | C17 | none |
| C16 | Advanced Stream: Sockopt / Happy Eyeballs / FinalMask / Mux | internal/xraymodel/advanced | 10 | 23 | C17 | none |
| C17 | Xray Compiler | internal/xraymodel/compiler | 10 | 42 | C10, C19 | C14, C15, C16 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C09-F01 | CreateClient(input) | C09 | 3 | C01-F11 | 身份唯一性检查 |
| C09-F02 | UpdateClient(clientID, patch) | C09 | 3 | C01-F12, C01-F13 | 影响节点需在 UI 标记待 Push |
| C09-F03 | DeleteClient(clientID) | C09 | 3 | C01-F14 | 显示受影响节点 |
| C09-F04 | AssignClientToNode(clientID, nodeID, inboundIDs, policy) | C09 | 3 | C01-F16, C10-F02 | 同节点唯一 |
| C09-F05 | UpdateNodeClientPolicy(nodeID, clientID, patch) | C09 | 3 | C01-F17, C01-F16, C10-F02 | 不影响其他节点 |
| C09-F06 | UnassignClientFromNode(nodeID, clientID) | C09 | 3 | C01-F20, C10-F02 | Push 后远端移除 |
| C09-F07 | ListClientNodes(clientID) | C09 | 3 | C01-F19 | 另给 sum_total 仅展示 |
| C09-F08 | ListNodeClients(nodeID) | C09 | 3 | C01-F18 | 合并中心配置和最新节点状态 |
| C09-F10 | SetClientEnabled(nodeID, clientID, enabled) | C09 | 3 | C09-F05 | VLESS 可热应用，HY2 可重载 |
| C10-F01 | GetOrCreateDraft(nodeID) | C10 | 3 | C01-F21 | 新节点生成默认 Draft |
| C10-F02 | PatchDraft(nodeID, patch) | C10 | 3 | C01-F21, C01-F22 | 递增 draft_version |
| C10-F03 | ReplaceDraft(nodeID, document) | C10 | 3 | C01-F22 | 先做 schema 基础验证 |
| C10-F04 | CloneDraft(sourceID, targetID) | C10 | 3 | C10-F01, C10-F03 | 不复制应用状态 |
| C10-F05 | ValidateDraft(nodeID) | C10 | 2 | C11-F04 | 错误定位到 JSON path/UI field |
| C10-F06 | CompilePreview(nodeID, targetSlot) | C10 | 5 | C11-F04, C17-F01, C17-F10 | 不连接节点 |
| C10-F07 | DiffAgainstApplied(nodeID) | C10 | 3 | C01-F24 | 供 Push 确认 |
| C10-F08 | CreateRevision(nodeID, compiled) | C10 | 4 | C01-F23 | 生成 revision_id |
| C10-F09 | ResetDraftToRevision(nodeID, revisionID) | C10 | 3 | C01-F24, C01-F22 | 不直接 Push |
| C10-F10 | SetRawConfigPatch(nodeID, patch) | C10 | 3 | C10-F02 | 应用顺序在编译后；UI 明确显示 |
| C11-F04 | BuildNodeIR(input) | C11 | 5 | C11-F01, C11-F02, C11-F03, C12-F09, C12-F10, C13-F05, C13-F06, C13-F07, C13-F08, C13-F09, C13-F10, C13-F11, C11-F05 | 不写最终 Xray 字段别名 |
| C12-F09 | BuildVLESSInboundIR(inbound, clients) | C12 | 2 | C12-F08 | VLESS Encryption 与 flow 单独处理 |
| C12-F10 | BuildHysteria2InboundIR(inbound, clients) | C12 | 2 | C12-F08 | 安全必须满足 HY2 组合 |
| C13-F05 | BuildFreedomOutboundIR(outbound) | C13 | 2 | C13-F12 | 常用字段表单化，高级字段可 Raw |
| C13-F06 | BuildVLESSOutboundIR(outbound) | C13 | 2 | C13-F12 | 要求加密组合满足 Relay 规则 |
| C13-F07 | BuildHysteria2OutboundIR(outbound) | C13 | 2 | C13-F12 | UDP 参数在 quicParams |
| C13-F08 | BuildWireGuardOutboundIR(outbound) | C13 | 2 | C13-F12 | 支持 interface 与 reserved bytes |
| C13-F09 | BuildSocksOutboundIR(outbound) | C13 | 2 | C13-F12 | UDP 支持由目标配置决定 |
| C13-F10 | BuildHTTPOutboundIR(outbound) | C13 | 2 | C13-F12 | 明确仅 TCP |
| C13-F11 | BuildBlackholeOutboundIR(outbound) | C13 | 2 | C13-F12 | 用于手工绑定 |
| C14-F04 | RenderRawSettings(config) | C14 | 2 | C14-F03 | 不混入 sockopt |
| C14-F05 | RenderXHTTPSettings(config, side) | C14 | 4 | C14-F03 | 区分 inbound/outbound-only 字段 |
| C14-F06 | RenderWebSocketSettings(config) | C14 | 2 | C14-F03 | headers 往返不丢失 |
| C14-F07 | RenderGRPCSettings(config) | C14 | 2 | C14-F03 | 保留版本支持的高级字段 |
| C14-F08 | RenderHysteriaSettings(config, side) | C14 | 2 | C14-F03 | Inbound users 可覆盖共享 auth |
| C15-F03 | RenderTLSSettings(config, side) | C15 | 2 | C15-F02 | 证书路径与客户端 allowInsecure 分开 |
| C15-F04 | RenderRealitySettings(config, side) | C15 | 2 | C15-F02 | 服务端/客户端字段各自过滤 |
| C16-F03 | RenderSockopt(config) | C16 | 2 | C16-F01, C16-F02 | 保留 customSockopt |
| C16-F06 | RenderFinalMask(config) | C16 | 4 | C16-F05 | 空数组省略 |
| C16-F08 | RenderXMUX(config) | C16 | 2 | C16-F07 | UI-only enableXmux 移除 |
| C17-F01 | CompileNode(ir, targetVersion) | C17 | 5 | C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F10 | 输出 warnings、field provenance |
| C17-F02 | CompileInbounds(ir) | C17 | 4 | C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C15-F03, C15-F04, C15-F08, C16-F03, C16-F06, C16-F08, C16-F09 | 错误包含 inbound_id |
| C17-F03 | CompileOutbounds(ir) | C17 | 4 | C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C15-F03, C15-F04, C15-F08, C16-F03, C16-F06, C16-F08, C16-F09 | 保证唯一 tag |
| C17-F09 | BuildDeploymentBundle(revision, compiled) | C17 | 8 | C17-F08 | Bundle 不承载 SSH 凭据 |
| C09-F11 | GetClient(clientID) | C09 | 3 | C01-F12 | CLIENT_GET |
| C09-F12 | ListClients(filter) | C09 | 3 | C01-F15 | CLIENT_LIST |
| C10-F11 | ListRevisions(nodeID) | C10 | 3 | C01-F25 | REVISION_LIST |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM02-001 | C09 | 3 | C09-F09 | internal/controller/clients | contract gate only |
| WP-PM02-002 | C11 | 14 | C11-F01, C11-F02, C11-F03, C11-F05, C11-F06, C11-F07 | internal/xraymodel/ir | contract gate only |
| WP-PM02-003 | C12 | 12 | C12-F01, C12-F02, C12-F03, C12-F04 | internal/xraymodel/inbound | contract gate only |
| WP-PM02-004 | C12 | 11 | C12-F05, C12-F06, C12-F07, C12-F08 | internal/xraymodel/inbound | WP-PM02-003 |
| WP-PM02-005 | C13 | 14 | C13-F01, C13-F02, C13-F03, C13-F04, C13-F12 | internal/xraymodel/outbound | contract gate only |
| WP-PM02-006 | C14 | 11 | C14-F01, C14-F02, C14-F03, C14-F09 | internal/xraymodel/transport | contract gate only |
| WP-PM02-007 | C15 | 14 | C15-F01, C15-F02, C15-F05, C15-F06, C15-F07 | internal/xraymodel/security | contract gate only |
| WP-PM02-008 | C15 | 2 | C15-F08 | internal/xraymodel/security | WP-PM02-007 |
| WP-PM02-009 | C16 | 12 | C16-F01, C16-F02, C16-F04, C16-F05, C16-F07, C16-F09 | internal/xraymodel/advanced | contract gate only |
| WP-PM02-010 | C16 | 3 | C16-F10 | internal/xraymodel/advanced | WP-PM02-009 |
| WP-PM02-011 | C17 | 12 | C17-F04, C17-F05, C17-F06 | internal/xraymodel/compiler | contract gate only |
| WP-PM02-012 | C17 | 9 | C17-F07, C17-F08, C17-F10 | internal/xraymodel/compiler | WP-PM02-011 |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM03 — Core Versions, Deployment & Dual Slots

**Outcome:** Xray versions, bundle push, node apply, local Xray API/process, A/B slots and manual switching.

- Integration target: `integration/pm03-deployment`
- Single writer: `PM03`
- Depends on PM lanes: PM00, PM01, PM02
- Modules: C18, C19, N04, N07, N08
- Functions: 43
- Function points: 158
- PM-owned glue/interface functions: 26
- Worker-implementable frozen functions: 17
- Worker packages: 8

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C18 | Core Version & Slot Planning | internal/controller/coreversions | 8 | 29 | C02 | C05, C19 |
| C19 | Deployment / Push | internal/controller/deployment | 8 | 36 | C02, C18, C20 | C01, C05, C10, C17 |
| N04 | Xray Process & Local API | internal/node/xray | 11 | 38 | N05, N06, N07, N09, N10 | none |
| N07 | Core Slot Manager | internal/node/slots | 8 | 27 | N02, N08, N10 | N03, N04 |
| N08 | Deployment Apply | internal/node/deploy | 8 | 28 | N02 | N03, N07 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C18-F04 | InstallVersion(nodeID, slot, version) | C18 | 3 | C05-F05 | 从官方源下载，不做额外签名/checksum |
| C18-F05 | StageRevisionToSlot(nodeID, slot, revisionID) | C18 | 3 | C19-F04 | Active 覆盖需 UI 明确 |
| C18-F06 | SwitchActiveSlot(nodeID, targetSlot) | C18 | 8 | C05-F05 | 失败恢复原 Active |
| C18-F07 | GetSlotState(nodeID) | C18 | 3 | C05-F04 | 可即时探测 |
| C18-F08 | DeleteUnusedVersion(nodeID, version) | C18 | 3 | C05-F04 | 使用中返回 conflict |
| C19-F01 | PrepareDeployment(nodeID, draftID, slot) | C19 | 3 | C10-F05, C10-F06, C10-F08, C17-F09 | 失败不连接节点 |
| C19-F02 | UploadDeployment(plan) | C19 | 8 | C05-F06 | 显示 bytes/progress |
| C19-F03 | ApplyDeployment(plan) | C19 | 5 | C05-F05 | Agent 返回逐阶段结果 |
| C19-F04 | PushNodeConfig(nodeID, options) | C19 | 8 | C19-F01, C19-F02, C19-F03, C19-F06 | 单节点操作 |
| C19-F05 | PushComponent(nodeID, componentPatch) | C19 | 3 | C10-F02, C19-F04 | 避免远端碎片状态 |
| C19-F06 | FinalizeDeployment(result) | C19 | 3 | C01-F26 | 远端成功但中心写库失败时下次探测可恢复显示 |
| C19-F08 | RollbackToRevision(nodeID, revisionID, slot) | C19 | 3 | C01-F24, C19-F04 | 流量状态不随 Revision 回滚 |
| N04-F02 | StartSlot(slot) | N04 | 3 | N04-F05 | XRAY_START |
| N04-F04 | RestartActive() | N04 | 3 | N04-F05 | HY2 重载使用 |
| N04-F09 | ReplaceHysteriaUsers(config) | N04 | 3 | N04-F01, N04-F04 | 允许短暂中断 |
| N07-F01 | GetSlots() | N07 | 3 | N03-F06 | 保证最多一个 active |
| N07-F02 | InstallCore(slot, version, source) | N07 | 3 | N03-F08 | 不做额外 checksum |
| N07-F03 | StageConfig(slot, revision, config) | N07 | 4 | N04-F01, N03-F08 | 测试失败 slot=failed，不影响 Active |
| N07-F04 | ActivateSlot(target) | N07 | 5 | N04-F03, N04-F02, N04-F05, N03-F09 | 失败重新启原槽 |
| N07-F06 | RollbackActive() | N07 | 3 | N07-F04 | UI 明确操作 |
| N07-F07 | DeleteSlotContent(slot) | N07 | 3 | N03-F07 | Active 禁止 |
| N07-F08 | RepairSlotState() | N07 | 3 | N04-F05, N03-F08 | 仅修复明显状态 |
| N08-F02 | ValidateBundleTarget(manifest) | N08 | 2 | N03-F04 | 功能性校验 |
| N08-F04 | ApplyPolicyDocument(policy) | N08 | 3 | N03-F03 | 不清零 usage |
| N08-F05 | StageBundleToSlot(manifest, config) | N08 | 3 | N07-F03 | Active 仍运行 |
| N08-F06 | SwitchIfRequested(manifest) | N08 | 3 | N07-F04 | 由 UI 参数控制 |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM03-001 | C18 | 9 | C18-F01, C18-F02, C18-F03 | internal/controller/coreversions | contract gate only |
| WP-PM03-002 | C19 | 3 | C19-F07 | internal/controller/deployment | contract gate only |
| WP-PM03-003 | N04 | 12 | N04-F01, N04-F03, N04-F05, N04-F06 | internal/node/xray | contract gate only |
| WP-PM03-004 | N04 | 14 | N04-F07, N04-F08, N04-F10 | internal/node/xray | WP-PM03-003 |
| WP-PM03-005 | N04 | 3 | N04-F11 | internal/node/xray | WP-PM03-004 |
| WP-PM03-006 | N07 | 3 | N07-F05 | internal/node/slots | contract gate only |
| WP-PM03-007 | N08 | 14 | N08-F01, N08-F03, N08-F07 | internal/node/deploy | contract gate only |
| WP-PM03-008 | N08 | 3 | N08-F08 | internal/node/deploy | WP-PM03-007 |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM04 — Telemetry, Traffic, Quota & Node Autonomy

**Outcome:** Controller probes, node snapshots, Xray statistics, local counters, quota/expiry enforcement and offline event retention.

- Integration target: `integration/pm04-traffic`
- Single writer: `PM04`
- Depends on PM lanes: PM00, PM02, PM03
- Modules: C22, C23, N05, N06, N10, N12
- Functions: 50
- Function points: 147
- PM-owned glue/interface functions: 39
- Worker-implementable frozen functions: 11
- Worker packages: 5

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C22 | Telemetry & Probe | internal/controller/telemetry | 8 | 22 | C00, C03, C26 | C01, C05, C06 |
| C23 | Traffic & Quota Controller View | internal/controller/traffic | 10 | 28 | C02 | C01, C05, C09, C10 |
| N05 | Traffic Collector | internal/node/traffic | 8 | 23 | N01, N02, N10 | N03, N04 |
| N06 | Quota & Expiry Enforcer | internal/node/quota | 11 | 36 | N01 | N03, N04 |
| N10 | System Metrics & Snapshot | internal/node/metrics | 7 | 20 | N02 | N04, N05, N07, N09 |
| N12 | Node Events & State Export | internal/node/events | 6 | 18 | N01, N02, N11 | N03 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C22-F01 | ScheduleNodePolling() | C22 | 3 | C22-F02 | 默认 30 秒 |
| C22-F02 | PollNode(nodeID) | C22 | 3 | C05-F04, C22-F03, C22-F04 | 失败标记 offline，不影响节点 |
| C22-F04 | StoreNodeSnapshot(snapshot) | C22 | 3 | C01-F35 | 状态转换生成 event |
| C22-F06 | GetSystemHistory(nodeID, range) | C22 | 3 | C01-F38 | 历史保留可配置 |
| C22-F07 | GetXrayHistory(nodeID, range) | C22 | 3 | C01-F38 | 用于图表 |
| C22-F08 | TriggerManualProbe(nodeID) | C22 | 3 | C06-F01 | 不等待周期 |
| C23-F01 | SetNodeQuota(nodeID, quota, resetPolicy, mode) | C23 | 3 | C10-F02 | mode 仅两种 |
| C23-F02 | SetInboundQuota(nodeID, inboundID, policy) | C23 | 3 | C10-F02 | 可禁用额度 |
| C23-F03 | SetClientQuota(nodeID, clientID, policy) | C23 | 3 | C10-F02, C09-F05 | 节点独立 |
| C23-F04 | GetNodeTraffic(nodeID) | C23 | 3 | C01-F36 | 数据来自最新 snapshot |
| C23-F05 | GetClientTrafficAcrossNodes(clientID) | C23 | 3 | C01-F36 | 总和不参与任何节点执行 |
| C23-F06 | ResetNodeTraffic(nodeID) | C23 | 3 | C05-F05 | 不默认重置 client |
| C23-F07 | ResetInboundTraffic(nodeID, inboundID) | C23 | 3 | C05-F05 | 作用域明确 |
| C23-F08 | ResetClientTraffic(nodeID, clientID) | C23 | 3 | C05-F05 | 只改单节点 |
| C23-F09 | BuildTrafficPolicyBundle(nodeID) | C23 | 2 | C10-F01 | 配置 Push 不改变 usage |
| C23-F10 | ExplainUnavailable(nodeID, clientID, inboundID) | C23 | 2 | C01-F36 | UI 显示精确阻断层级 |
| N05-F01 | CollectTrafficOnce() | N05 | 5 | N04-F10, N04-F06, N05-F02, N05-F03, N05-F04, N05-F05 | 每 5 秒默认 |
| N05-F04 | ApplyCounterDelta(scope, delta) | N05 | 3 | N03-F12 | 事务 |
| N05-F06 | AggregateClientUsage(clientID) | N05 | 3 | N03-F13 | 身份 email/tag 映射稳定 |
| N05-F07 | SnapshotTraffic() | N05 | 3 | N03-F13 | 含 raw/delta/cycle/reset |
| N05-F08 | ResetScope(scopeType, scopeID) | N05 | 3 | N03-F14 | 不修改 raw baseline |
| N06-F01 | EvaluateAllPolicies(now) | N06 | 5 | N06-F02, N06-F03, N06-F04, N06-F05 | 每次采集后调用 |
| N06-F05 | ApplyEnforcementPlan(plan) | N06 | 4 | N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N03-F16 | 避免每 5 秒重复重载 |
| N06-F06 | DisableVLESSClient(binding) | N06 | 3 | N04-F08 | 多入站逐个处理 |
| N06-F07 | EnableVLESSClient(binding) | N06 | 3 | N04-F07 | 配置仍存在于本地 policy |
| N06-F08 | ApplyHysteriaClientChanges(changes) | N06 | 3 | N04-F09 | 短暂中断允许 |
| N06-F11 | ProcessScheduledResets(now) | N06 | 3 | N03-F14 | 重置后重新启用满足条件对象 |
| N10-F02 | CollectXrayMetrics() | N10 | 3 | N04-F05 | 不依赖公网 |
| N10-F03 | CollectSlotSnapshot() | N10 | 3 | N07-F01 | State DB |
| N10-F04 | CollectTrafficSnapshot() | N10 | 3 | N05-F07 | State DB |
| N10-F05 | CollectCertificateSnapshot() | N10 | 3 | N09-F07 | State DB/文件 |
| N10-F06 | BuildNodeSnapshot() | N10 | 2 | N10-F01, N10-F02, N10-F03, N10-F04, N10-F05 | 每段带 duration/error |
| N10-F07 | PrintSnapshotJSON() | N10 | 3 | N10-F06 | Controller 解析 |
| N12-F01 | AppendEvent(type, payload) | N12 | 3 | N03-F18 | 不要求企业审计 |
| N12-F02 | ListEvents(after, limit) | N12 | 3 | N03-F19 | 按 sequence |
| N12-F03 | AckEvents(sequence) | N12 | 3 | N03-F20 | 不影响功能状态 |
| N12-F04 | ExportRuntimeState() | N12 | 3 | N03-F21 | 包含 traffic/reset/slot/policy |
| N12-F05 | ImportRuntimeState(package) | N12 | 3 | N03-F22 | 避免恢复后误启用已超额用户 |
| N12-F06 | CleanupOldEvents(policy) | N12 | 3 | N03-F19 | 磁盘保护 |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM04-001 | C22 | 4 | C22-F03, C22-F05 | internal/controller/telemetry | contract gate only |
| WP-PM04-002 | N05 | 6 | N05-F02, N05-F03, N05-F05 | internal/node/traffic | contract gate only |
| WP-PM04-003 | N06 | 12 | N06-F02, N06-F03, N06-F04, N06-F09 | internal/node/quota | contract gate only |
| WP-PM04-004 | N06 | 3 | N06-F10 | internal/node/quota | WP-PM04-003 |
| WP-PM04-005 | N10 | 3 | N10-F01 | internal/node/metrics | contract gate only |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM05 — Relay, Domains, Cloudflare & Certificates

**Outcome:** Encrypted relay/landing composition, hostnames, Cloudflare DNS/proxy configuration and autonomous node certificate lifecycle.

- Integration target: `integration/pm05-network-services`
- Single writer: `PM05`
- Depends on PM lanes: PM00, PM01, PM02, PM03
- Modules: C20, C21, N09
- Functions: 34
- Function points: 100
- PM-owned glue/interface functions: 29
- Worker-implementable frozen functions: 5
- Worker packages: 2

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C20 | Encrypted Relay / Landing | internal/controller/relay | 13 | 38 | C02 | C01, C09, C10, C12, C13, C19 |
| C21 | Domain / Cloudflare / Certificate | internal/controller/certificates | 14 | 41 | C02 | C01, C05, C06, C10, C12 |
| N09 | Certificate Autonomy | internal/node/cert | 7 | 21 | N01, N02, N10 | N03, N04 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C20-F01 | CreateRelayLink(input) | C20 | 3 | C20-F02, C20-F03, C20-F04, C20-F05, C20-F06, C20-F09, C20-F10, C01-F45 | 仅一层中转 |
| C20-F03 | GenerateRelayServiceIdentity(mode) | C20 | 3 | C09-F01 | 不与用户客户端混用 |
| C20-F04 | ConfigureLandingInbound(link) | C20 | 3 | C12-F01, C10-F02 | 默认只允许 service client |
| C20-F05 | ConfigureSourceOutbound(link) | C20 | 3 | C13-F01, C10-F02 | 绑定 stream/security |
| C20-F06 | BindSourceInbounds(link, ids) | C20 | 3 | C12-F06 | 生成最小路由 |
| C20-F07 | UpdateRelayLink(id, patch) | C20 | 3 | C10-F02, C01-F47 | 需要分别 Push 两节点 |
| C20-F08 | DeleteRelayLink(id) | C20 | 3 | C10-F02, C01-F49 | 不自动删除普通用户对象 |
| C21-F01 | CreateCloudflareProvider(input) | C21 | 3 | C01-F50 | P0 不做复杂权限审计 |
| C21-F02 | CreateHostname(input) | C21 | 3 | C01-F52 | 支持 A/AAAA |
| C21-F03 | UpsertDNSRecord(hostnameID) | C21 | 3 | C05-F05 | 记录 record id/结果 |
| C21-F04 | SetCloudflareProxy(hostnameID, proxied) | C21 | 3 | C05-F05, C01-F53 | 与证书操作分离 |
| C21-F05 | CreateCertificateProfile(input) | C21 | 3 | C01-F55 | 默认 ACME DNS-01 |
| C21-F06 | PushCertificatePolicy(nodeID, profileID) | C21 | 3 | C05-F06, C05-F05 | token 留在节点供自治续签 |
| C21-F07 | IssueCertificateNow(nodeID, profileID) | C21 | 3 | C06-F01, C05-F05 | 结果回写状态 |
| C21-F08 | RenewCertificateNow(nodeID, profileID) | C21 | 3 | C05-F05 | 允许 Xray reload/restart |
| C21-F09 | GetCertificateStatus(nodeID) | C21 | 3 | C05-F04 | 来自 snapshot |
| C21-F10 | BindHostnameToInbound(nodeID, inboundID, hostnameID) | C21 | 3 | C10-F02 | CF XHTTP/TLS 向导使用 |
| C21-F11 | BuildCFXHTTPPreset(input) | C21 | 2 | C12-F01 | 协议/transport/security 分层保存 |
| N09-F03 | IssueCertificate(profileID) | N09 | 3 | N09-F01, N09-F05, N09-F06 | 日志隐藏 token |
| N09-F04 | RenewDueCertificates(now) | N09 | 3 | N09-F03 | 默认每日 timer |
| N09-F05 | InstallCertificateFiles(result) | N09 | 3 | N03-F05 | 权限正确 |
| N09-F06 | ReloadXrayAfterRenew() | N09 | 3 | N04-F04 | 失败保留原证书文件 |
| N09-F07 | GetCertificateSnapshot() | N09 | 3 | N03-F04 | Controller 拉取 |
| C20-F11 | ListRelayLinks(filter) | C20 | 3 | C01-F48 | RELAY_LIST |
| C20-F12 | GetRelayLink(relayID) | C20 | 3 | C01-F46 | RELAY_GET |
| C20-F13 | DeployRelayLink(relayID) | C20 | 5 | C20-F12, C20-F10, C19-F04 | RELAY_DEPLOY |
| C21-F12 | ListCloudflareProviders() | C21 | 3 | C01-F51 | CF_PROVIDER_LIST |
| C21-F13 | ListHostnames(filter) | C21 | 3 | C01-F54 | HOSTNAME_LIST |
| C21-F14 | ListCertificateProfiles(filter) | C21 | 3 | C01-F56 | CERT_PROFILE_LIST |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM05-001 | C20 | 6 | C20-F02, C20-F09, C20-F10 | internal/controller/relay | contract gate only |
| WP-PM05-002 | N09 | 6 | N09-F01, N09-F02 | internal/node/cert | contract gate only |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM06 — System Operations, Backup & DD/Reinstall

**Outcome:** Kernel/system update, tuning, custom commands, controller/node backup and destructive DD/reinstall with restore.

- Integration target: `integration/pm06-system-ops`
- Single writer: `PM06`
- Depends on PM lanes: PM00, PM01, PM03, PM04
- Modules: C25, C26, C27, N11
- Functions: 35
- Function points: 150
- PM-owned glue/interface functions: 33
- Worker-implementable frozen functions: 2
- Worker packages: 2

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C25 | System Operations & Kernel Update | internal/controller/systemops | 11 | 33 | C02 | C05 |
| C26 | DD / Reinstall | internal/controller/dd | 9 | 67 | C02 | C01, C05, C07, C22, C27 |
| C27 | Backup / Import / Export | internal/controller/backup | 6 | 23 | C26 | C01, C05, C10 |
| N11 | Node System Operations | internal/node/systemops | 9 | 27 | N02 | N12 |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C25-F01 | GetSystemInfo(nodeID) | C25 | 3 | C05-F04 | 来自 snapshot 或即时任务 |
| C25-F02 | RunAptUpdate(nodeID) | C25 | 3 | C05-F05 | 实时输出 |
| C25-F03 | RunSystemUpgrade(nodeID, options) | C25 | 3 | C05-F05 | 完成后提示是否重启 |
| C25-F04 | ListAvailableKernels(nodeID) | C25 | 3 | C05-F04 | Debian 12/13 |
| C25-F05 | InstallKernel(nodeID, package) | C25 | 3 | C05-F05 | 不自动 DD |
| C25-F06 | SetDefaultKernel(nodeID, kernel) | C25 | 3 | C05-F05 | 实现由 Node adapter |
| C25-F07 | RebootNode(nodeID) | C25 | 3 | C05-F05 | 期间状态 offline 属正常 |
| C25-F08 | ApplyNetworkTuning(nodeID, preset) | C25 | 3 | C05-F05 | 模块化脚本 |
| C25-F09 | RemoveProviderBloat(nodeID, selections) | C25 | 3 | C05-F05 | 不自动猜测全部服务 |
| C25-F10 | RunCommandTemplate(nodeID, templateID, params) | C25 | 3 | C05-F05 | 显示最终命令（secret 除外） |
| C25-F11 | RunCustomCommand(nodeID, command) | C25 | 3 | C05-F05 | UI 显示 stdout/stderr/exit code |
| C26-F01 | CreateDDPlan(nodeID, options) | C26 | 8 | C26-F02 | P0 adapter 参考 bin456789/reinstall |
| C26-F02 | CapturePreDDState(nodeID) | C26 | 8 | C27-F03 | 失败允许 UI 强制继续 |
| C26-F03 | UploadOrInvokeDDScript(plan) | C26 | 8 | C05-F05 | 记录脚本版本和命令 |
| C26-F05 | PollSSHAfterDD(nodeID, expected) | C26 | 8 | C05-F10 | 超时由用户再次继续探测 |
| C26-F06 | RebootstrapAfterDD(nodeID, restore) | C26 | 8 | C07-F09 | 复用 Bootstrap 模块 |
| C26-F07 | RestoreNodeState(nodeID, restore) | C26 | 3 | C27-F04 | 先恢复 state.db，再部署配置 |
| C26-F08 | FinalizeDD(nodeID) | C26 | 8 | C22-F08 | 更新 Controller 状态 |
| C26-F09 | ResumeDDTask(taskID) | C26 | 8 | C01-F28 | 避免浏览器刷新丢失 |
| C27-F01 | BackupController() | C27 | 3 | C01-F03 | 从 UI 下载 |
| C27-F02 | RestoreController(file) | C27 | 8 | C01-F04 | 重启 Controller 后生效 |
| C27-F03 | BackupNode(nodeID) | C27 | 3 | C05-F07, C05-F04 | 包括 state DB、slots metadata、config、cert policy |
| C27-F04 | RestoreNode(nodeID, package) | C27 | 3 | C05-F06, C05-F05 | 不自动切换 Slot，除非选项指定 |
| C27-F05 | ExportNodeDraft(nodeID) | C27 | 3 | C10-F01 | 可用于人工保存 |
| C27-F06 | ImportNodeDraft(nodeID, file) | C27 | 3 | C10-F03 | 不读取节点手工配置 |
| N11-F01 | AptUpdate() | N11 | 3 | N12-F01 | 流式输出 |
| N11-F02 | SystemUpgrade(mode) | N11 | 3 | N12-F01 | 返回 reboot_required |
| N11-F04 | InstallKernel(package) | N11 | 3 | N12-F01 | 不自动重启 |
| N11-F05 | SetDefaultKernel(version) | N11 | 3 | N12-F01 | 输出最终默认 |
| N11-F06 | ApplyTuningPreset(preset) | N11 | 3 | N12-F01 | 模块脚本分文件 |
| N11-F07 | RemoveSelectedServices(list) | N11 | 3 | N12-F01 | 由 UI 明确选择 |
| N11-F08 | Reboot() | N11 | 3 | N12-F01 | 返回后 SSH 断开正常 |
| N11-F09 | RunCustomCommand(command) | N11 | 3 | N12-F01 | 完整 stdout/stderr/exit code |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM06-001 | C26 | 8 | C26-F04 | internal/controller/dd | contract gate only |
| WP-PM06-002 | N11 | 3 | N11-F03 | internal/node/systemops | contract gate only |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.


# PM07 — Reuse, Export, Dashboard & Web UI

**Outcome:** Templates/copying, static LAN export, dashboards and complete node-centric React UI.

- Integration target: `integration/pm07-ux`
- Single writer: `PM07`
- Depends on PM lanes: PM00, PM01, PM02, PM03, PM04, PM05, PM06
- Modules: C08, C24, C28, C29
- Functions: 41
- Function points: 110
- PM-owned glue/interface functions: 40
- Worker-implementable frozen functions: 1
- Worker packages: 1

## Module ownership

| Module | Name | Owned paths | Functions | Points | Producers/callers | Consumers/callees |
|---|---|---|---|---|---|---|
| C08 | Templates & Copy/Reuse | internal/controller/templates | 11 | 32 | C02 | C01, C09, C10, C12, C13 |
| C24 | Static Subscription & Export | internal/controller/export | 9 | 25 | C02 | C09 |
| C28 | Dashboard & Statistics | internal/controller/dashboard | 5 | 15 | C02 | C01, C03, C06 |
| C29 | Controller UI Modules | web/src | 16 | 38 | none | none |

## PM-owned function work

These functions contain public/module interfaces, cross-module calls, orchestration, HTTP/IPC transport, UI composition or other integration responsibility. The PM may implement them directly or use a task-local helper, but may not delegate the connection decision to a Worker.

| Function ID | Logical function | Module | Points | Frozen direct calls | Debug event |
|---|---|---|---|---|---|
| C08-F01 | CreateTemplate(type, source) | C08 | 3 | C10-F01, C01-F40 | 模板内容带 schema_version |
| C08-F02 | UpdateTemplate(id, content) | C08 | 3 | C01-F42 | 不自动修改现有 Draft |
| C08-F03 | DeleteTemplate(id) | C08 | 3 | C01-F44 | 已实例化内容不受影响 |
| C08-F04 | InstantiateTemplate(templateID, nodeID) | C08 | 3 | C10-F02 | ClientRef 保持全局引用 |
| C08-F05 | CloneFullNodeDraft(sourceNodeID, targetNodeID, overrides) | C08 | 3 | C10-F01, C10-F03 | 自动清理源 node_id、IP、证书状态、revision |
| C08-F06 | CopyInbound(sourceNodeID, inboundID, targetNodeID) | C08 | 3 | C12-F01, C10-F02 | 端口/tag 冲突提示用户修改 |
| C08-F07 | CopyOutbound(sourceNodeID, outboundID, targetNodeID) | C08 | 3 | C13-F01, C10-F02 | 管理型 Relay 引用不得盲复制 |
| C08-F08 | CopyClientSet(clientIDs, targetNodeID, policyDefaults) | C08 | 3 | C09-F04 | 不生成新 UUID/Auth |
| C08-F09 | PreviewCopyDiff(source, target) | C08 | 2 | C10-F07 | UI 确认后执行 |
| C24-F01 | BuildClientEndpoints(clientID, selection) | C24 | 2 | C09-F07 | 可选择 Draft 或 last applied，默认 applied |
| C24-F02 | BuildVLESSShareLink(endpoint, client) | C24 | 2 | C24-F01 | 包含 transport/security/encryption/flow |
| C24-F03 | BuildHysteria2ShareLink(endpoint, client) | C24 | 2 | C24-F01 | 保留 ALPN、FinalMask 等可编码字段 |
| C24-F04 | ExportRawLinks(clientID, selection) | C24 | 3 | C24-F01 | 静态下载 |
| C24-F05 | ExportBase64(clientID, selection) | C24 | 3 | C24-F01 | 不启动订阅 server |
| C24-F06 | ExportXrayClientJSON(clientID, selection) | C24 | 3 | C24-F01 | P0 支持 |
| C24-F07 | ExportAllClients(selection) | C24 | 3 | C24-F01 | 仅局域网下载 |
| C24-F08 | PreviewExport(selection) | C24 | 2 | C24-F01 | 不保存长期 URL |
| C28-F01 | GetDashboardSummary() | C28 | 3 | C03-F05, C06-F09 | 不实时 SSH |
| C28-F02 | GetNodeCards() | C28 | 3 | C03-F05 | 最多 5 节点优先完整展示 |
| C28-F03 | GetTrafficOverview(range) | C28 | 3 | C01-F38 | 跨节点只做展示加总 |
| C28-F04 | GetRecentTasks(limit) | C28 | 3 | C06-F09 | 点击进入日志 |
| C29-F01 | DashboardPage() | C29 | 2 | leaf/actor | 加载错误按模块显示 |
| C29-F02 | NodesPage() | C29 | 2 | leaf/actor | 不隐藏离线节点 |
| C29-F03 | NodeOverviewTab(nodeID) | C29 | 2 | leaf/actor | 提供即时刷新 |
| C29-F04 | NodeXrayEditor(nodeID) | C29 | 2 | leaf/actor | 保存 Draft 与 Push 分离 |
| C29-F05 | InboundEditor() | C29 | 2 | leaf/actor | 兼容矩阵动态过滤但不混合命名 |
| C29-F06 | OutboundEditor() | C29 | 2 | leaf/actor | 每入站选择默认出站 |
| C29-F07 | AdvancedStreamEditor() | C29 | 2 | leaf/actor | Raw JSON 可见 |
| C29-F08 | ClientsPage() | C29 | 2 | leaf/actor | 创建一次，多节点复用 |
| C29-F09 | TemplatesPage() | C29 | 2 | leaf/actor | 不做自动模板同步 |
| C29-F10 | DeploymentsPage() | C29 | 2 | leaf/actor | 每个步骤可 debug |
| C29-F11 | StatisticsPage() | C29 | 2 | leaf/actor | 显示计量模式 |
| C29-F12 | CertificatesPage() | C29 | 2 | leaf/actor | 显示节点本地状态 |
| C29-F13 | SystemPage(nodeID) | C29 | 2 | leaf/actor | Web 控制 |
| C29-F14 | DDPage(nodeID) | C29 | 8 | leaf/actor | 仅单节点 |
| C29-F15 | SubscriptionExportDialog() | C29 | 2 | leaf/actor | 无公网 URL |
| C29-F16 | RawConfigDebugPanel() | C29 | 2 | leaf/actor | 主要 Debug 工具 |
| C08-F10 | ListTemplates(filter) | C08 | 3 | C01-F43 | TEMPLATE_LIST |
| C08-F11 | GetTemplate(templateID) | C08 | 3 | C01-F41 | TEMPLATE_GET |
| C24-F09 | ExportStaticSubscription(selection, format) | C24 | 5 | C24-F08, C24-F04, C24-F05, C24-F06 | EXPORT_STATIC |

## Worker packages

The PM supplies exact direct-call instructions from the Function Catalog. A Worker may implement these leaf functions; any catalog-level connection remains PM-owned.

| WP | Module | Points | Function IDs | Allowed paths | Package dependency |
|---|---|---|---|---|---|
| WP-PM07-001 | C28 | 3 | C28-F05 | internal/controller/dashboard | contract gate only |

## PM lane acceptance

- All module interfaces are versioned and registered.
- Every function has a unique owner and status.
- Every Worker candidate was reviewed against the exact Function Catalog.
- Cross-module glue is integrated by the PM.
- Module contract tests and applicable cross-PM consumer/provider tests pass.
- No active unreviewed Worker candidate remains.
