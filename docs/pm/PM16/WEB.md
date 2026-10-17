# XUI web

React + TypeScript + Vite engineering shell for XUI web with an API-client
boundary. Production uses the same-origin REST provider for Dashboard summary, independent per-Node management/proxy cards, recently saved system/Xray and traffic observations, the cross-Node original online-Client identity union with full source/time/coverage details, current central A settings, and explicit Node receive-history ranges on Statistics,
persisted Nodes, available kernels, explicit fixed apt index refresh, exact kernel installation, installed-kernel GRUB default settings, explicit one-command Node reboot with bounded new-boot observation, explicit upgrade/dist-upgrade with actual package observations and sourced kernel hints, ordinary TaskRecord lists, saved-config Push,
exact TaskRecord reads and bounded persistent Task events on `/tasks`, the typed Draft editing/validation/compile workspace,
the persisted global Client list and identity/Binding actions, Node onboarding with explicit SSH trust confirmation and Bootstrap, explicit Node A/Client B policy editors, Node persisted-traffic reads with manual A reset/Task results, and selected static raw/Base64 preview/download with whole-file import independently verified under #1982. Other client
methods remain visibly unavailable. The mock client remains available only for explicit development,
test, or demo injection.

## Stack

- React 18 + TypeScript + Vite (versions pinned in `web/package.json` and the lockfile)
- react-router-dom v6+ for SPA routing
- npm (only package manager guaranteed installed)

## Layout

```
web/
  src/
    api/          # REST DTO types, ApiClient interface, provider implementations
      types.ts        # DTO types consumed by the UI
      errors.ts       # structured ApiError + Result<T>
      ApiClient.ts    # swappable data-access interface + TaskObserver
      mockData.ts     # in-memory fixtures for explicit mock injection
      mockApiClient.ts# explicit mock provider (observable tasks)
      restApiClient.ts      # production same-origin REST client
      unavailableApiClient.ts # honest unavailable implementation for uncovered routes
      context.tsx     # React ApiProvider + useApiClient
      index.ts        # public barrel
    hooks/        # useAsync + domain data hooks (useNodes, useWatchTask, ...)
    components/   # TaskPhases, Logs, ErrorBlock/ErrorList, TaskCard, common
    pages/        # Dashboard, Nodes, Statistics, System, Tasks, Deployments, Xray, placeholders
    App.tsx       # route table
    AppShell.tsx  # layout + nav
    main.tsx      # entry
    styles.css    # minimal styling (no design system yet)
```

## Develop

All commands run from inside `web/`.

```bash
npm install
npm run dev        # start the Vite dev server
npm run build      # type-check (tsc -b) + production build
npm run preview    # preview the production build
```

## API boundary

The UI talks only to an `ApiClient` (see `src/api/ApiClient.ts`). The production
default is the same-origin `restApiClient`. The connected contracts are:

| Client method / consumer | Request | Output |
|---|---|---|
| `getDashboardSummary` / Dashboard | `GET /api/v1/dashboard/summary` | `state`, `generatedAt`, `source.kind`, `source.observedAt` |
| `listNodes` / Nodes, System, Deployments, Xray and Clients selectors | `GET /api/v1/nodes` | Seven persisted Node fields, mapped to camelCase; provider order retained |
| `listCredentials` / `createCredential` / Nodes | `GET/POST /api/v1/credentials`; POST name/type/username/secret | Safe id/name/type/updated_at; secret is original UTF-8, retained only in edit memory until successful save |
| `updateCredential` / existing credential editor (#2005 independently verified) | Original `PATCH /api/v1/credentials/{encoded exact ID}`; changed name/type and optional nonempty username/secret only | Same safe four fields; original UTF-8 replacement bytes, no secret readback; real list and same-key new Controller/browser safe controls verified under #2005 |
| `deleteCredential` / single safe credential final confirmation (#2007) | Original bodyless `DELETE /api/v1/credentials/{encodeURIComponent(exactID)}`; path is the only target, no query | Original same-ID `DeleteReport{id}`; real list and this page's create/NodeEdit/Clone safe selectors reread. Real reference/SQL failures retain original HTTP500 `INTERNAL_ERROR`, generic message and request_id |
| `createNode` / Nodes | `POST /api/v1/nodes`, exact alias/host/port/credential | Original Go-cased seven-field Node; subsequent list remains snake_case |
| `updateNode` / existing Node editor (#2001 independently verified) | `PATCH /api/v1/nodes/{encodeURIComponent(exactID)}`, changed alias/host/ssh_port/credential_id only | Original Go-cased complete seven-field persisted Node, exact target; safe code/request_id failures |
| `deleteNode` / unused Node (#2009 independently verified) | Bodyless, queryless `DELETE /api/v1/nodes/{encodeURIComponent(exactID)}` after one final confirmation | Same-ID single-field report only after the original DB transaction checks all ten dependent sources, including node_observations and node_traffic_history; 409 occupied, 404 missing, safe 500 error |
| `testNodeSSH` / Nodes | Bodyless `POST /api/v1/nodes/{id}/test-ssh` | Original six fields; 409 carries safe SSH trust challenge |
| `confirmHostKey` / Nodes | `POST /api/v1/nodes/{id}/ssh-host-key/confirm`, expected_version/endpoint/algorithm/fingerprint | Safe confirmed trust; version remains an opaque decimal string |
| `bootstrapNode` / Nodes | `POST /api/v1/nodes/{id}/bootstrap`, exact node_release/core | HTTP202 complete queued TaskRecord with original Node association |
| `listAvailableKernels(nodeID)` / System | `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernels` | Ordered `name/version/architecture` rows |
| `installKernel(nodeID, selection)` / System exact row and explicit influence confirmation | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernel/install`, exact nonnull strings name/version/architecture | HTTP202 exact nine-field queued TaskRecord, matching original Node and `node.kernel.install`; opaque payload retains selected tuple, original Tasks shows actual apt exit/dpkg installed observation ([#2022](../PM13/workers/kernel-install.md)) |
| `getKernelDefault(nodeID)` / System installed kernels and actual GRUB menu/default | Bodyless queryless `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernel/default` | `KernelDefaultState`: exact Node, ready/unsupported reason, snapshot/null, installed name/version/architecture/status/release, valid normal full-ID entries and package tuples, current default/next_entry/prev_saved_entry/save_default/observed_at; real missing Node404 and read failures stay errors |
| `setDefaultKernel(nodeID, selection)` / System exact full-ID and influence confirmation | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/system/kernel/default`, exactly required nonnull strings `entry_id` and `snapshot` | HTTP202 original nine-field queued TaskRecord matching Node and `node.kernel.default`; original opaque payload keeps immutable selection, actual stage exits and before/after observations; only effective generated default readback confirms set/100 ([#2024](../PM13/workers/kernel-default.md)) |
| `rebootNode(nodeID)` / System exact Node and disconnection confirmation | Bodyless, queryless `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/system/reboot` | HTTP202 original nine-field queued TaskRecord matching Node and `node.reboot`; original Tasks shows actual nullable exit, command outcome and before/after Linux boot ID plus complete SystemInfo. A different boot with complete information within the same new boot confirms rebooted/100 ([#2026](../PM13/workers/node-reboot.md)) |
| `runSystemUpgrade(nodeID, mode)` / System explicit mode and Node/service influence confirmation | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/system/upgrade`, exactly one required nonnull string `mode` = `upgrade` or `dist-upgrade` | HTTP202 original nine-field queued Task matching Node and `node.system.upgrade`; opaque payload retains actual nullable exit, complete dpkg before/after/changes or unknown, and sourced optional kernel reboot hint ([#2035](../PM13/workers/system-upgrade.md)) |
| `runCustomCommand(nodeID, command)` / System exact Node and complete shell text confirmation | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/commands`, exactly one required nonnull string `command` | HTTP202 original nine-field queued Task matching Node and `node.custom.command`; original Tasks retains actual stdout/stderr, exit or unknown/null, and output completeness. See [the sole command contract](../PM13/workers/custom-command.md). |
| `runAptUpdate(nodeID)` / System explicit “刷新 apt 索引” | Bodyless, queryless `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/system/apt-update` | HTTP202 exact nine-field queued TaskRecord, matching `node_id` and fixed `node.apt.update`; retain original Task link |
| `listTaskRecords` / independent Tasks | `GET /api/v1/tasks?limit=20` | Nine-field `TaskRecord[]`; opaque kind/payload, no rich Task conversion |
| `pushNodeConfig(nodeID)` / Deployments | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/push`, JSON `{}` only | HTTP 202 complete queued `TaskRecord`; retain `data.id` |
| `getTaskRecord(taskID)` / Tasks exact-ID details, Deployments and Nodes manual Refresh | `GET /api/v1/tasks/{encodeURIComponent(taskID)}` | HTTP 200 exact nine-field `TaskRecord` |
| `watchTaskRecordEvents(taskID, after, observer)` / Tasks details | Bodyless `GET /api/v1/tasks/{encoded ID}/events?after={cursor}`; nonzero cursor also in `Last-Event-ID` | Unsubscribe function; observer receives nine-field Task, six-field TaskLog (sequence as lossless decimal string), page/end or read error |
| `listClients()` / Clients initial/explicit Refresh/create-success read | Bodyless `GET /api/v1/clients`, no query | Complete eight-field GlobalClient array, ID ascending, empty `[]`; identification rows show only ID/name/email |
| `createClient(input)` / Clients explicit Create | `POST /api/v1/clients`, six explicit identity fields | Eight-field persisted GlobalClient; existing decoder rules retained |
| `getClientObservation(clientId)` / independent Clients B observation (#2016) | Bodyless `GET /api/v1/clients/{encodeURIComponent(exactID)}/observation`, `no-store`; initial/explicit Refresh only | Exact client_id, center_b(value/unknown_reason/read_at), current Binding nodes including disabled (node_id/node_alias/binding_enabled/value/unknown_reason/observed_at/received_at/read_at/comparison). Nullable B/expiry and original UTC nanoseconds remain; same/different compares historical values, unknown stays unknown; common code/request_id failures |
| `getClient(clientID)` / Clients explicit list selection or exact-ID Read | `GET /api/v1/clients/{encodeURIComponent(clientID)}` | Complete GlobalClient including distinct display, credentials, stat identity and times |
| `updateClient(clientID,patch)` / Clients independent identity editor | `PATCH /api/v1/clients/{encodeURIComponent(clientID)}`, exact optional name/email/vless_uuid/hy2_auth | `{client: original eight fields, affected_node_ids: all actual Binding node IDs including disabled}`; central save and explicit Push separate |
| `deleteClient(clientID)` / Clients current identity confirmation | Bodyless `DELETE /api/v1/clients/{encodeURIComponent(clientID)}`; path is the only target | `{client_id, affected_node_ids}` from committed identity/all-Binding deletion, including disabled, sorted IDs or `[]`; missing 404, failed transaction retains both tables; historical data retained |
| `assignClient(clientID,input)` / Clients complete Save | `POST /api/v1/clients/{encodeURIComponent(clientID)}/assign`, required `node_id/inbound_ids/enabled` only | Six-field persisted Binding; false/[] valid, missing/null/extra rejected |
| `exportStaticSubscription(request)` / Clients static preview and Blob download | `POST /api/v1/subscriptions/export`, exact client_id/source/format=raw/base64/xray_json, original single-Node selection and explicit advertised/TLS; xray_json requires exactly one selection and explicit integer local_socks_port 1..65535 | Same-result original URI rows/provenance/typed reasons and selected-format artifact, or null artifact; native complete content preview and original Blob. [Shared source/DTO](../PM15/workers/static-links.md), [VLESS subset](../PM15/workers/vless-transport-links.md), [whole file #1982](../PM15/workers/subscription-file-import.md), [native #1984](../PM15/workers/xray-client-json.md) |
| [`getNodeDetail` / Nodes explicit details and Dashboard resources](#node-saved-details-2011) | Bodyless `GET /api/v1/nodes/{id}`, no-store | Same DB saved Node plus nullable complete observation/read_at; no SSH or writes; int64/uint64 decimal strings, original row times/error/unavailable, historical confirmation only; Dashboard reuses the same detail for system/Xray and all four traffic scopes per Node |
| `getNodeTrafficHistory` / Statistics | Bodyless `GET /api/v1/nodes/{id}/traffic-history?from=...&to=...&limit=...&cursor=...`, no-store | Node receive-observation pages with exact decimal strings, original row time and actual cursor continuation; [sole contract](../PM09/workers/node-traffic-history.md) |
| `getNodeResourceHistory` / Statistics resource panel | Bodyless `GET /api/v1/nodes/{id}/resource-history?resource=system` (or xray) plus explicit from/to/limit/cursor, no-store | Resource-typed safe section pages from the same raw samples, original IDs/receive times and true continuation; [sole resource contract](../PM09/workers/node-resource-history.md) |
| `getNodeScopeHistory` / Statistics scope panel | Bodyless `GET /api/v1/nodes/{id}/scope-history?scope=client` (or inbound/outbound) plus explicit from/to/limit/cursor, no-store | Original scope_id rows with precise directional totals/local cycle/row time, successful [] vs unavailable null and separate errors; actual loaded-page ID discovery/selection and v3 continuation; [sole scope contract](../PM09/workers/node-scope-history.md) |
| `getNodeTraffic` / Nodes | Bodyless `GET /api/v1/nodes/{id}/traffic` | Original persisted four scopes plus Controller read_at; lossless int64, null Node, original row times; no freshness claim |
| `resetNodeTraffic` / Nodes | Bodyless `POST /api/v1/nodes/{id}/traffic/reset` | HTTP202 queued Task; manual exact Task GET separates commit and execution; usage refresh is explicit |
| `getNodeQuota` / `patchNodeQuota` / Nodes explicit A editor; Dashboard GET only | `GET/PATCH /api/v1/nodes/{id}/traffic-policy` | Current central A quota/mode/reset_policy, missing policy 404; GET is pure and never synchronizes. PATCH includes separate saved/sync/sync_error facts |
| `getClientTrafficPolicy` / `patchClientTrafficPolicy` / Clients explicit B editor | `GET/PATCH /api/v1/clients/{id}/traffic-policy` | Central B policy; PATCH retains per-Node partial/unknown and no-target result |
| `copyOutbound(sourceNodeID,outboundID,input)` / explicit saved cross-node outbound copy | `POST /api/v1/nodes/{encodeURIComponent(sourceNodeID)}/outbounds/{encodeURIComponent(outboundID)}/copy`; four required non-null strings `target_node_id/tag/dependency_outbound_id/dialer_proxy_outbound_id` | Persisted `CopyOutboundResult{draft,outbound_id}`; [strict wire and errors](../PM15/workers/cross-node-outbound-copy.md) |
| `getDraft(nodeID)` / Xray and Clients Binding reload | `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/draft` | Complete `DraftView{draft,node_clients}` |
| `patchDraft(nodeID, patch)` / Xray explicit Save | `PATCH /api/v1/nodes/{encodeURIComponent(nodeID)}/draft` | Database `NodeDraft` with version/time/last_applied_revision |
| `validateDraft(nodeID)` / Xray explicit Validate | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/draft/validate`, JSON `{}` | Original `valid/findings`; envelope success can mean invalid config |
| `compileDraft(nodeID)` / Xray explicit Compile preview | `POST /api/v1/nodes/{encodeURIComponent(nodeID)}/draft/compile`, JSON `{}` | All twelve backend fields, including final JSON object/maps/validation/trace |
| `diffDraft(nodeID)` / Xray explicit Compare saved | Bodyless `GET /api/v1/nodes/{encodeURIComponent(nodeID)}/draft/diff` | `DraftDiff`: current/applied provenance, business and final JSON add/remove/replace; compared/changed or no_applied_revision/null; real failures preserved |

Each single-request invocation performs one fetch. GETs are bodyless; the independent
Tasks list uses its fixed limit and Task events use the cursor query above. System requests available kernels and actual installed/GRUB-default state only after explicit
Node selection or manual Refresh; each is a separate real GET and default-state reads create no Task or GRUB output file. Apt index refresh requires its separate explicit button and never replaces either kernel GET. Apt/install/default/reboot/upgrade/command POST submission shares the page-local pending lock through actual settle; target/API changes including A→B→A, list/Refresh, selection/mode/command edits, Cancel and unmount invalidate old confirmation and late replies. Accepted Task links retain the original Node/kind. Command input starts empty; final confirmation shows the precise Node, full shell text, SSH account permissions and noninteractive effects. Original Tasks preserves legal UTF-8 stdout/stderr, actual exit or unknown/null, and output completeness with explicit log pagination and same-DB/key rereads; opening or rereading never replays execution. An unknown POST is never automatically repeated. Complete behavior and output limits belong to [#2041](../PM13/workers/custom-command.md). Clients read the list initially and after a successful create, identity save or deletion; list Refresh, row selection, create, exact-ID read, confirmed identity deletion and complete Binding save/reload are explicit actions. Deployments Push and exact Task Refresh are
explicit user actions. Xray Save, Reload saved Draft, Validate, and Compile preview
are explicit actions; validate/compile consume centrally saved data. The single-request operations add no application retry, polling or mock fallback. Tasks details first read the exact ID, then open one SSE subscription; the server reads current Task/logs every 500ms, and the UI provides explicit reconnect, next-page and read-from-start actions. These reads never replay business execution.
The REST client still delegates `getNode`, `getXrayConfig`, and rich
`listTasks/getTask/watchTask` to `unavailableApiClient`; backend route existence
alone does not mean its UI consumer is connected. The mock client is available
only when a development, test, or demo caller explicitly supplies
`mockApiClient`.

Contract:

- Policy quotas retain lossless int64; expiry retains RFC3339 nanoseconds and absent/null semantics. B enabled requires an explicit choice. HTTP200 means central save; Node saved, applicability and execution are separate. Reload reads central facts only and clears the old execution receipt. An empty target list never means all nodes executed. Exact contract and embedded-SPA proof: [#1811 task](../PM10/workers/explicit-policy-entry.md).

- Every single-request method returns a `Result<T>` — `{ ok: true, value }` or
  `{ ok: false, error }` where `error` is a structured `ApiError` with
  `phase` + `cause` + `message`. The boundary never swallows errors and never
  throws for expected failures.
- For Dashboard, a network failure, invalid response, or HTTP 503 `UNAVAILABLE` response
  returns a structured unavailable error and no summary data. A valid HTTP 200
  `not_ready` response remains visibly `Not ready`. Cards are read independently even when summary is unavailable. Dashboard refreshes summary/cards, the shared per-Node saved detail and current central A policy by GET every 30 seconds; reads never schedule probes. Detail and quota loading, missing data and read errors stay independent and do not hide management/proxy controls. It never polls the SSH-backed getNodeTraffic method. The original received_at is the center receive time, while read_at is this read completion; offline nodes may retain historical values without a current readiness claim. The [resource contract](workers/dashboard-node-resources.md) defines system/Xray values; the [traffic contract](workers/dashboard-node-traffic.md) defines the original four traffic scopes, row times and current central A quota/mode. Both retain exact integers, B units, real zero, null/empty/section errors and late-result isolation. Node client rows are historical contributions, not central B or a user count. Historical cycle and current settings are not subtracted into a balance, percentage or current execution claim; quota zero is zero, not unlimited. Explicit selections use GET/PUT `/nodes/{id}/probe-selections`, one existing user per monitored ingress; manual checks use bodyless POST `/nodes/{id}/probe` and the real TaskRecord. Automatic checks are 10 minutes apart per connection, with 12-minute result freshness. API/source/selection changes isolate late results. Complete DTO and scope: [PM09 contract](../PM09/workers/node-health-probe.md). The [Dashboard online overview #2079](workers/dashboard-online-overview.md) receives each original NodeResources detail read without another GET or timer. It unions exact original ClientID strings and retains every source Node, source/revision/Core/version and observed_at/received_at/the same detail read_at. Only a successful current directory with at least one Node and all online sections successful has complete coverage; only all-success empty observations yield total0. Partial observations identify their successful Node denominator and missing/error/loading reasons, and a partial empty set does not claim total0. A pending or failed new directory/detail read cannot reuse old success as current complete. Original resource/traffic detail rereads, 30-second refresh, API/Node including ABA/removal-return and unmount isolation apply to the overview; central A reread remains separate. These different-time saved observations do not assert a common instant, current global online users, people or connections.
- Nodes/kernels/TaskRecord lists preserve valid empty arrays and backend error
  diagnostics; network failure and invalid JSON/envelope/rows are visible errors.
- Deployments retains the accepted Task ID and displays the complete nine-field
  record without interpreting opaque kind/payload or converting progress to a
  percentage. HTTP 202/queued means accepted; only an exact Task GET returning
  `succeeded` and `applied` displays application complete. `failed/unknown`
  remains unknown; other failures retain their backend status/phase. Refresh
  errors keep the available Task evidence visible. A Push transport/invalid
  response error does not establish that the Node failed or succeeded.
- The independent Push area remains usable alongside the original rich history's
  production unavailable error. Explicit mock injection preserves old rich
  history; its new Push/exact-record methods return structured unavailable.
- `watchTaskRecordEvents` returns an unsubscribe function and reports reads through its observer. Normal Tasks details keep the original nine fields and opaque payload, display persistent logs as text, isolate Task/API changes and retain last known state on a read error. Each page holds at most1024 logs; next-page retains the sequence, read-from-start resets it, and reconnect retains existing records/cursor. Closing details/browser stops only reads. Same DB/key in a new Controller/browser retains records; old tasks without logs remain empty. Production logs contain fixed safe `system` records from `task.runner`/`node.push` and real fixed-apt `stdout`/`stderr` plus safe `system` from `node.apt.update`, `node.kernel.install`, `node.kernel.default`, `node.reboot` and `node.system.upgrade`, separately for index refresh, exact package installation, standard GRUB default writes/generation and standard Node reboot. Proven apt exit0, nonzero and unconfirmed exit/null stay distinct. Index-refresh progress remains raw0; kernel-install progress is100 only after exact dpkg installed confirmation, otherwise0. Old unfinished operations become unknown without replay. Exact kernel selection requires explicit influence confirmation; cancel sends no POST, apt/install/default/reboot/upgrade pending excludes the other submissions until actual settle, and Node/API/list/selection/unmount isolate late results. True apt0 plus exact dpkg installed confirms the package, while unknown/no exit stays null and dpkg mismatch preserves known0 without claiming installation. Standard dependency/initramfs/hooks may update boot materials; this operation does not start a kernel. Old kernel-install Tasks preserve known facts and gain no execution authorization on restart. See [Task feedback](../PM00/workers/task-feedback.md#pm独立验收), [apt evidence](../PM13/workers/apt-update.md#pm独立验收与交付) and [kernel independent evidence](../PM13/workers/kernel-install.md#pm-独立验收与收口). Default-state GET reads actual installed images/current standard menu and separate persistent, once and previous-saved observations. A ready current full-ID/snapshot choice requires confirmation of target Node, exact package/version/release, current default source and next/prev/saved influence; cancel creates no Task. The default Task uses the original single Dispatcher/shared SSH, standard no-output-file preview, one named fixed-ID drop-in/update-grub and effective config-menu-env readback. Exit0 alone is not success; nonzero/unknown/feedback failure retains actual exits/observations, and interrupted payloads grant no execution authorization. Exact readback confirms only the persistent GRUB default, preserves complete env/other menu parameters and does not claim reboot or a running-kernel switch. PM independently ran Bookworm50→47, a real other-Node readonly write2 failure, SQL=SSE=DOM and same DB/key/new Controller/browser with all17-table/remote preservation; see [default contract and evidence](../PM13/workers/kernel-default.md#worker-交付与-pm-验收). Explicit [Node reboot #2026](../PM13/workers/node-reboot.md) confirms the exact persisted Node and temporary disconnection, sends one standard OS reboot and observes read-only recovery for at most300seconds. Acceptance, exit0, disconnection and restored SSH do not prove a new kernel boot; only a different Linux boot ID bracketing the original complete SystemInfo does. A missing exit remains null even with independent new-boot proof. The real running kernel and persistent/next/previous GRUB arrangements remain distinct. Unknown results are never replayed, and new Controller/browser reads the same original Task/logs. PM independently verified the supplied Debian12 VM53→52, real shutdown inhibitor exit1 and350second normal shutdown delay yielding unknown within300seconds; complete17-table/Node state, host trust and boot inputs were preserved. OS observations do not establish Core/business readiness; local center execution is current testing. The current [Controller Docker deployment](../PM00/CONTROLLER_DEPLOYMENT.md) was independently verified under #2032 with normal LAN UI, external-Node SSH/System/fixed apt and same DB/key replacement; it does not extend the original reboot proof or establish public-client access. Explicit upgrade/dist-upgrade starts with an empty mode and requires exact Node/host:port/mode/service-impact confirmation. The current sources and indexes remain; dist-upgrade may install/remove dependencies, and standard hooks may interrupt services. Actual exit0 plus complete dpkg comparison confirms only this execution; absent exit or observation remains unknown. Optional needrestart.kernel status2/3 is a sourced hint that may predate the operation; other values mean system-wide reboot need is unknown. No automatic index refresh/reboot/replay or new Task interpretation; see [the sole upgrade contract](../PM13/workers/system-upgrade.md).
- The older rich `watchTask` interface also returns an unsubscribe function. Its phase/log stream exists only in the explicitly injected mock provider; production rich `listTasks/getTask/watchTask` remain delegated to `unavailableApiClient`.

Client identity editing keeps per-selected-Client drafts for the page lifetime. Successful save updates the returned target and list without clearing independent Node/Binding/B inputs; failures keep editing and backend code/request_id. A lost or untrusted response leaves the save result unchecked and does not retry. Target/API/unmount changes isolate late results. The saved scope includes disabled bindings and says only this workspace did not Push this save; reopening loads central state with application unchecked. Existing Compile and Deployments navigation remains explicit. Stable ClientID/stat/created_at and Binding/A/B/history are preserved. Exact new PATCH and production proof: [PM04 #1833](../PM04/workers/client-identity-update.md#pm独立验收与交付).

Client deletion confirms the currently loaded identity using ID/name/email and explains all Binding removal, retained history and explicit Push. Cancel performs no request. One explicit DELETE returns the committed ID and full related Node range; the result remains distinct from list refresh errors. Success clears only the deleted target/workspace and its page identity draft, rereads the list and keeps creation/other-target input. Failure retains the target and editing with code/request_id; an untrusted response leaves deletion unchecked without retry. Target/API/unmount changes isolate late results. No deletion action invokes F12, SSH, Task, Compiler or Push; the original Xray/Deployments links support explicit subsequent actions. New mock/unavailable deletion remains unavailable, with the old fallback retained. Exact contract and independent proof: [PM04 #1835](../PM04/workers/client-delete-workspace.md).

### Node saved details #2011

原30秒polling复用共享SSH/CLI/Agent/parser，把实际目标完整五段与可空确认的原stdout和中心received_at保存同库node_observations（3007）。先完成原F11及提交后F12，再独立保存；任一阶段失败保各自cause和已提交事实，traffic错误不抹掉其他成功段。正常Nodes明确选择/重读经bodyless GET只读Node与已存观察，精确64位十进制字符串、逐行旧时间、段error/unavailable与历史确认分开呈现；不SSH、不写、不据ok推ready或据旧runtime推当前执行。当前node_observations及node_traffic_history进入原DeleteUnused同tx十来源保护；#2009八来源的历史验收不重写。完整wire/安全字段及独立正常embeddedSPA亲验见 [唯一任务](../PM09/workers/node-latest-details.md)。原rich getNode接口仍unavailable，不用旧mock或Xray配置DTO代替新详情。[#2075](../PM09/workers/node-online-observation.md)在同份安全观察增加可缺xray_online：Node/source/revision/Core/version/observed_at与排序去重ClientID，缺/坏/失败独立不可用，可信成功空才[]。Dashboard原NodeResources同份GET显示“最近采集在线 Client 身份”列表及数量，保原observed/received/read三种时间和source/Node/刷新/unmount隔离；不新建endpoint/poller/timer，不将它作为人数、连接数或当前在线保证，不公开IP、boot/文件路径或认证。[#2079](workers/dashboard-online-overview.md)经原NodeResources读取回传形成跨Node原ID字符串并集及全部来源/三时间/成功覆盖，无新API或身份目录；不同Node是不同采样时刻的最近保存观察。缺观察、旧缺段、段错误、HTTP错误和读取中均不计零；只在目录及全部在线观察成功且为空时显示总数0，局部成功明确只称已取得集合。完整实现、参数化正常生产材料与PM独立亲验边界取该唯一合同。

## Statistics receive history #2065/#2067/#2069/#2077

The Node lanes on normal `/statistics` read persisted Nodes and require an explicit Node and UTC `[from,to)` range; the independent central B lane below does not require a Node. Three discrete series use the actual Controller `received_at`; the table retains exact inbound_total/outbound_total/cycle_usage in B, original row updated_at, sample ID/source/state, and separate page read_at. Totals are observations, not interval consumption or rates; a lower cycle does not identify a reset. Integer display never passes through Number. Empty ranges, failed traffic, unusable source, absent Node counter and real zero remain distinct. No interpolation or missing-point zero fill.

Each page is bounded (default200, explicit1..500). Actual keyset cursors keep the first query's sample-ID upper bound; loaded count/time bounds and remaining/complete status are visible. Continue reads the real next page; failure keeps loaded points and allows explicit retry. Reread starts a new snapshot for newly received observations. Node/source including ABA/range/limit/reread/continuation/unmount changes isolate late results. No timer, polling trigger, SSH, Task or write is added by the page.

Current central mode is independently read via the existing traffic-policy GET, with missing policy and read failure separate. The page states that mode at the historical point was not recorded; current settings never recalculate the old cycle, balance, percentage or execution status. The Node lane keeps its [original history contract](../PM09/workers/node-traffic-history.md); the independent central B lane below uses its own committed contribution source and bounded overview.

The [system/Xray history contract #2067](../PM09/workers/node-resource-history.md) adds a resource panel sharing the actual selected Node and using independent resource/from/to/limit controls. Bodyless `GET /api/v1/nodes/{id}/resource-history?resource=system|xray|xray_online` uses the same persisted raw history, complete parser/target checks and existing safe fields. Each point keeps sample_id/received_at and a section with value/duration_ns/error. Selectable CPU/load/memory/swap/disk/uptime/per-interface RX-TX or Xray RSS/automatic-restart plots use actual receive times as discrete points; readable details and tooltips keep exact integer strings. No missing-value zero fill, derived rates, interpolated lines or sampled fake pagination are introduced.

The resource cursor binds resource/Node/UTC range/initial ceiling/last position. Explicit reread starts a new snapshot; continuation failure keeps loaded facts and the old cursor. Resource/Node/source including ABA/range/limit/reread/continuation/unmount isolate late results. Section failure hides its default value, while null/unavailable, real zero, successful empty collections and HTTP failure remain distinct. CPU reflects its original 100ms window, NRestarts can reset, listeners are sockets rather than active connections, and started_at is not an observation time. Original receive time and current read_at remain separate; near-neighbor historical observations do not establish current readiness, proxy availability or application/enforcement. Existing traffic/mode behavior is preserved; there is no new collection, writer, schema, timer, SSH, Task or mutation. Full system/Xray DTO/error/Reference/materials and PM independent production evidence live in the sole resource contract. The [online identity history contract #2077](../PM09/workers/node-online-history.md) extends that same resource panel with xray_online. Each original reception retains all sorted unique Client IDs, their exact list length, source/revision/Core/version/observed_at, received_at and page read_at. The plot uses discrete actual receive times; missing sections are null and failed sections unavailable, while only successful empty client_ids show zero. Readable details retain every original ID without consulting current Clients/Bindings. The original v2 cursor binds this third resource independently; continuation/retry/reread and same-DB-key reopen retain original sample IDs and times. No new writer, collector, timer or route is added. These are isolated observations, without interpolation, continuous-presence duration, people/connection counts, cross-Node totals or a promise of being online now.

The [three-scope history contract #2069](../PM09/workers/node-scope-history.md) adds an independent client/inbound/outbound panel sharing the selected Node. Bodyless no-store scope-history GET reads the same persisted raw pages through the complete parser/target checks and safe directional mapping. Each reception retains its original scope_id rows, exact uplink_total/downlink_total/cycle_usage strings in B, and original row updated_at. A selector discovers IDs from actual loaded available rows and adds IDs found on later pages; it labels this loaded coverage and keeps old identities without consulting current Binding/Draft lists. Selecting an ID shows its precise rows and three discrete series at actual received_at. An available reception without that ID is explicitly missing and has no point; it is never filled with zero. Successful empty rows [], unavailable null, failed traffic, unusable source and HTTP/SQL failures remain distinct.

Its v3 cursor binds exact scope/Node/UTC range/initial sample ceiling/last time-ID and cannot reuse Node/resource/another-scope cursors. Explicit reread and continuation have the same real paging/error-recovery semantics; scope/Node/API source including ABA/range/limit/reread/continuation/unmount isolate late results locally. The original Node/resource/mode queries remain independent. Client cycle is local persisted usage, not central B; inbound/outbound gain no quota layer. No interval SUM/difference, rate, interpolation, current execution guarantee or new collection/writer/schema is introduced. Full DTO/error/materials and independent production acceptance belong to the sole scope contract.

The [central B history contract #2071](../PM10/workers/client-b-history.md) adds an independent panel using bodyless no-store `GET /api/v1/traffic/client-history`. Explicit UTC `[from,to)` and limit controls read real positive contributions committed with the original F11 ledger transaction. Current Node listing/selection, current Client identity and Binding do not gate this panel. The [#2073 overview contract](workers/client-b-overview.md) groups that same loaded event set into the overall directional total, totals per exact original Client ID and central-B contribution totals per exact source Node ID. Groups use ascending ID-string order, without topN; each event contributes once per view and each grouping sums to the overall total. Later pages add new groups. The original Client selector still filters loaded cross-Node detail locally, without another request or current identity/Binding lookup. Exact decimal event IDs and both deltas, original source/source_updated_at/received_at, page read_at and the migration record remain visible.

All three overview views and the original detail use BigInt/decimal strings throughout, retaining real single-direction zero and avoiding Number conversion. They are labelled loaded subtotals and incomplete while a cursor remains, continuation is pending or continuation failed. Only after every page is exhausted may they be called all recorded central-B contribution totals/groups within this range and this query's event ceiling. A successful empty range explicitly means no recorded positive increment, without asserting real zero traffic. Continuation failure keeps loaded events/cursor and allows explicit retry; reread clears pages and obtains a new ceiling. API-source ABA/range/limit/reread/continuation/unmount isolate late results. No Node lookup, timer, collection or write is added. The seconds-precision history_migration_at describes the existing database migration record, not exact writer activation or first traffic. Earlier events are not reconstructed from raw/lifetime. Receipt ranges do not establish Node occurrence-time consumption, current cycle, fully caught-up global usage or current enforcement. Source-Node groups describe contributions to central B, not Node A, interface traffic, provider bills or Node occurrence-time consumption; ID rows are not people counts. Original Node/resource/scope/mode panels remain independent. People/connection counts, calendar/reset history and current global execution remain with their owners. The #2071 contract owns the unchanged writer/provider evidence; the #2073 contract owns overview material and independent acceptance.

## Node A observation and manual reset

Nodes reads persisted counters on selection and explicit refresh. Failed reads retain the prior observation and its read_at as old evidence; null Node never becomes zero. Local direction cycles are not the global Client B ledger. The separate reset panel retains the original Task association and safe eight-field receipt, including committed-but-unavailable and unknown outcomes. Complete proves that execution only, not that every user is allowed or current usage remains zero. No automatic Task read, usage refresh, retry or Push occurs; unsaved A inputs survive these actions. Normal embedded Controller/SSH/CLI/Agent/Core acceptance and bounded component evidence are recorded in [the PM10 contract](../PM10/workers/node-a-traffic.md#pm独立验收与交付).

## Unused Node deletion #2009

The [PM02 integration task](../PM02/workers/unused-node-delete.md) freezes one result for
the normal Nodes page and the new backend route. The user selects a persisted Node
from the current source's successful seven-field list and finally confirms its exact
ID, alias, host and SSH port. One bodyless, queryless DELETE uses that encoded ID.
The same DB's original transaction checks existence and any row in Draft, Revision,
Binding, trust, readiness snapshot, A-policy, contribution watermark, Task, or the
complete node_observations record (nine sources) before deleting
only the Node row. Empty, disabled, zero and terminal historical rows also return
409 CONFLICT; missing returns 404 and SQL/transaction errors retain the original
500 INTERNAL_ERROR, cause and request_id. The original general Delete and existing table schemas stay.
Complete used-Node cascade and remote uninstall remain successor work.

The committed single-field same-ID report and real list refresh failure are separate.
Pending or failed current-source lists cannot supply old candidates for new Node
actions. Only deleted management/edit/Clone-source/A/traffic targets become invalid;
surviving inputs, explicit Clone confirmation/receipt/error, accepted Task's original
Node and independent A/history remain. Failure keeps the original confirmation for
explicit recovery. Unknown may have committed and never replays automatically; an
explicit reread is read-only. Exact Node/source exclusion covers edit Save, management
test/confirm/Bootstrap, Clone source read/save and A/traffic/reset until actual request
settlement in both directions. Cancel, refresh, hidden/reopened confirmation, target
changes, API A-to-B-to-A and unmount isolate late results without releasing a pending
request's lock. Existing local props/state/request tokens provide this behavior.

The same-role successor PM independently reviewed the fixed diff, real providers and
consumers, all four runtime sources and pre-authored external input/expected/oracle.
The PM ran the normal embedded SPA/HTTP/SQLite with a different original literal and
fresh DB/key/binary: real mistaken empty Node creation, Cancel with zero DELETEs,
exact single deletion, empty Draft and zero A-policy refusals, a true AFTER DELETE
non-FK write followed by ABORT with zero partial state, explicit recovery in the same
confirmation, and a new Controller/browser reading the same DB/key. All 40 browser
results and 19 complete snapshots passed. Every row/column/BLOB and the full schema
of fifteen nonempty tables were compared, allowing only the specified Node Create/
Delete deltas and explicit trigger installation/removal. Startup/shutdown spans
passed; 11 normal polling diagnostics and independently observed zero other-table
writes are separate. The runner and all 12 normal subprocess commands exited zero.
The five Go and seven Web checks reuse personally reviewed successful logs for
unchanged product bytes; the original matrix exit143 remains a separate failure.
Backend guards cover all eight actual tables individually; browser occupation is
representative. Component/history sentinels do not establish new SSH/Core/cache
behavior. No automatic unbinding, credential/dependent deletion, new pool invalidation,
SSH, Bootstrap, Compile or Push occurs. Exact commands, hashes and limitations are in
the [PM acceptance record](../PM02/workers/unused-node-delete.md#pm-独立验收与收口).

## Existing Node metadata editing #2001

The [independently verified task](workers/node-edit.md#pm-独立验收与交付) adds an explicit editor to the existing saved-Node management target. Opening reads the actual alias/host/SSH port/existing safe credential, and Save sends only changed snake_case fields to the original PATCH. No change sends no PATCH. Cancel clears local editing only; target/Refresh/API/unmount changes isolate late Save and credential results. Failures retain inputs and show code/request_id separately; an unknown response is not retried.

Save consumes the original complete Go-cased persisted Node and rereads the real list/management target. API replacement clears old targets/credentials while the new list is pending or failed; late old reads cannot restore them. Only the current API supplies targets and safe credentials. Same-API refreshes preserve management inputs; Clone resets locally on API replacement, preserving the independent A/history page state. Same-target SSH/confirm/Bootstrap in progress blocks entering edit; editing blocks new same-target management. Connection fields rebuild the original ID/host/port/credential key and clear old SSH/challenge/installation inputs; accepted Task keeps its original Node/Task association. Alias-only keeps the connection key. Original provider/pool/trust behavior remains: host/port reset only confirmed/version, credential-only clears pool without changing host trust. Draft/identity/independent A-B/history/other Nodes stay separate; Save does not SSH/confirm/bootstrap/Compile/Push. Mock/unavailable update remains honestly unavailable. PM independently ran its different pre-dispatch literal with a fresh DB/key in the normal embedded SPA/Controller: Cancel/no-change, three actual Saves, exact presence/seven-field response, full 15-table/schema preservation and same-key new Controller/browser controls for all three Nodes passed. Public Nodes/NodeEdit/Clone/A/traffic/reset, TS and normalbuild passed. HTTP management fixtures cover interaction only; historical revision/applied/Task are preservation sentinels. Normal polling remains enabled; isolated invalid fixture keys do not imply production cannot write.

## Existing credential editing #2005

The [independently verified task](workers/credential-edit.md#pm-独立验收与交付) selects an existing credential from the
real four-field list, then opens a local name/type copy with empty optional replacement
username/secret controls; a textarea preserves password LF and full private-key text. Empty replacements are omitted; changed name/type and nonempty
replacement strings go to the original exact-ID PATCH unchanged. No change or Cancel
sends no PATCH. Success keeps the same safe ID, clears replacements and rereads the real
list; a failed list read remains distinct from an already successful Save. The saved safe target remains visible, while failed/pending lists cannot feed create/edit consumers. Definite Save
failure retains inputs and separate code/request_id. Unknown may have committed, retains
inputs and is never automatically retried. Target/API/explicit credential Refresh/Cancel/
unmount isolate late reads and Saves; Refresh closes the editor and requires a newly
read safe target before reopening. Username/secret never enter readback, URL, logs,
storage, Task or persistent cache. Mock/unavailable stays honestly unavailable.

Credential editing and relevant selected-Node SSH/confirm/Bootstrap are locally exclusive;
the existing Node editor shares only the necessary credential refresh and exclusion.
Real PATCH pending state remains keyed by exact credential/source until settlement, even
when Cancel/Refresh/target change closes the editor. Source generations isolate old
callbacks after API A→B→A. Late successful/unknown authentication settlement invalidates
only the currently associated Node before releasing its management lock.
Successful or possibly committed unknown authentication edits clear old test/challenge/
installation prerequisites only when the current management Node uses that exact credential.
Name-only and definite Save failure keep valid management inputs. Accepted Task retains its
original Node association. Independent A/history remains mounted; no Save triggers SSH,
confirmation, installation, Compile or Push. The unchanged [#2003 backend proof](../PM02/workers/credential-invalidation.md#pm-独立验收与交付)
owns committed exact-Node mapping/shared Close/next Run, while this task's fresh explicit
SSHTest proves new stored authentication consumption only. PM independently read the fixed
diff, real providers and all source/input assertions, then ran its own new literal/fresh
DB-key in the normal embedded SPA/HTTP/SQLite. All 18 results passed: actual safe controls
after successful Saves and same-key new Controller/browser reopen, original-byte password/
private-key authentication, real AFTER UPDATE abort/input-safe error/explicit recovery and
14 full 15-table/schema comparisons. Final/reopened schema equals the seeded schema.
Eight affected component/REST/typecheck groups and the normal production build passed.
Polling stayed enabled; four real xnode requests exited127 on this minimal SSH target,
with independently observed zero table writes. This does not prove production polling
cannot write, remote OS/Bootstrap/Core execution, or cache invalidation.

## Single unreferenced credential deletion #2007

The [task and independent acceptance](workers/credential-delete.md#pm-独立验收与交付) connects one explicit safe target and final
confirmation in normal `/nodes`, using the existing bodyless exact-ID DELETE. Cancel sends
no DELETE. SQLite RESTRICT allows deletion only when no Node references the credential;
the original private `CREDENTIAL_IN_USE` code maps through common to HTTP500
`INTERNAL_ERROR` with the generic `internal error` message. The UI preserves that safe wire
and does not infer a specific reference cause from it. The original backend, common,
schema and pool remain the providers for this capability.

Successful deletion consumes only the same-ID report, separates committed deletion from
list-read errors, and truly rereads the safe list and this page's create/NodeEdit/Clone
selectors. Pending or failed reads cannot feed old credentials into saves. A surviving
explicit Clone choice retains its confirmation, saved receipt and error through a
credential-only reread; a removed choice invalidates its selection/confirmation/result.
Unrelated fields stay usable, and old quota/save completions remain isolated. Definite failure retains the original target
confirmation and code/request_id. Unknown may have committed and is not automatically
replayed. Target/API A→B→A/explicit reread/Cancel/unmount isolate late results. Deletion,
same-credential editing and related saves are locally exclusive through actual request
settlement; hiding or cancelling a pending confirmation does not release its source lock.
Management test/challenge/installation input, accepted Task's original ID/Node and the
independent A/history areas remain. Deletion performs no unbinding, Node deletion,
cascade, new pool invalidation, remote action, Compile or Push.

Worker delivered fixed product and the complete runnable source before acceptance. PM
read the full product/provider/six sources and independently authored input/oracle, then
ran the normal embedded SPA/original HTTP/real SQLite with a different pre-dispatch
literal and fresh DB-key. All 25 results and 16 full snapshots passed: Cancel zero
writes, unreferenced password/private-key deletion, real Node-reference HTTP500, true
AFTER DELETE non-FK abort with zero partial writes and explicit recovery in the original
confirmation. Complete original schema plus exactly the authored trigger was compared
at installation, the full installed state at failure, and the original schema after
removal. The 15 nonempty tables retain every row/column/BLOB except three exact deleted
credential rows (50 to 47), including both starts/shutdowns. A new Controller/browser
using the same DB/key lists both survivors, selects the private-key survivor in all three
controls and reads empty replacement secrets. All pre-authored present inputs remain.

Eight PM component/REST/typecheck groups and normal production build passed, including
actual settlement locks/late isolation, typed trust candidate/old endpoint/version,
original Task/Node and independent A, surviving Clone confirmation/receipt/error and
deleted-choice invalidation. Polling stays enabled: six real connection-refused
diagnostics are separate from snapshot-proven zero independent writes. Component/REST
fixtures prove interaction only; #2005 and #2003 retain their original proof boundaries,
with no new SSH/Core or cache matrix. Product and all 13 applicable current/catalog files
share [PR #2008](https://github.com/wcyws/xui/pull/2008); exact merge and Role/Git/resource
closure facts remain in #2007 and its mailbox.

## Node onboarding

`/nodes` keeps the persisted list and independent A editor. Credential selection uses
real safe IDs; creation sends original UTF-8 password/private-key material only in
that explicit request. Node creation retains its original wire, then reloads the list.
Management uses the selected saved Node; editing creation inputs does not PATCH it.
Fresh SSH is explicit. The trust dialog shows old endpoint (possibly unknown for
legacy rows), algorithm/fingerprint and fresh observed candidate; cancel writes nothing.
Confirm does not authenticate, test or install. Users explicitly test again before
choosing v0.1.3/xray/26.7.28 and entering their own API address for Bootstrap.

202 means accepted. Manual reads retain the exact accepted Task ID and original Node,
including after target selection changes. All nine fields remain visible and kind/payload
opaque. Only that Task's succeeded/completed means managed installation; unknown/failed
never triggers replay or implies business configuration is applied. Target changes,
installation edits and re-reads clear old completion claims; late responses cannot
rebind a result to another Node. Backend failures retain inputs and code/request_id.
Mock/unavailable onboarding methods return honest unavailable. The [PM02 task](../PM02/workers/node-onboarding.md)
owns the exact contract and PM's independent production browser/VM proof;
`NodesPage.component.test.mjs` is an HTTP fixture interaction proof, not that acceptance.

## Client identity/Binding workspace

[#2016 Client B observation](../PM10/workers/client-observation.md) connects an independent panel below an actually read Client. It compares the center's current eligibility/reason/nullable expiry with the exact Client row in each current Binding Node's latest persisted complete observation, when that observation has usable confirmation; disabled Bindings are included. Center read/evaluation, original Node observation, original Controller receive and this Node-detail read times remain separate. Missing policy/observation/usable confirmation/Client is unknown; real read or complete-parse failures remain errors. Initial and explicit Refresh read once with no-store; Client/API changes and unmount invalidate late responses, preserving the other identity/Binding/B/ledger/reset/export inputs. Historical same/different does not confirm present synchronization or execution. The exact DTO/errors, external oracle, normal embedded-SPA/new-process/browser proof and PM acceptance belong to the task; PM independently ran the fixed implementation with different literal input, fresh DB/key, normal Controller/embedded SPA, same-key new processes/browsers, real SQLite failure/manual recovery and all-table zero-write/zero-SSH GET evidence.

`/clients` reads the complete persisted global Client list through bodyless GET.
Rows identify each Client by ID/name/email; explicit selection uses its actual ID
through the original Get before opening identity/Binding/B. Initial load, manual
Refresh and successful create reread the list; no automatic selection or polling.
Loading, empty and errors remain distinct. List refresh/failure preserves the current
target, creation inputs and unsaved Binding/B edits; separate request tokens and
lifetime invalidate late list/Get/create results. The [list task](../PM04/workers/client-list-workspace.md#pm独立验收与交付)
records PM independent embedded-SPA/normal-Controller/SQLite proof: two browser-created
Clients, eight fields/Get agreement, ID order, refresh, same-DB process/page reopen,
different original Binding/B targets and a real network outage retaining inputs.
Only Node/credential, an unconfigured Draft and saved Binding/B target facts were
prepared after browser creation; Compiler/SSH/A-B execution use prior evidence.

Users explicitly enter Client ID,
display name/email, VLESS UUID, HY2 auth and Xray stat identity, or read an exact
Client ID. The page displays all persisted values and times. Saved Node selection
uses the real list; inbound checkboxes use that Node's saved Draft. A new Binding
requires Enabled/Disabled, while an existing one loads its real enabled value.
Complete save replaces only that (node_id,client_id) relation and displays F16's
six-field readback; manual reload uses Draft GET's existing NodeClients Binding.
Provider time.Now writes/readback supply timestamps; the UI does not create them.

Identity and Node changes clear old results/selections and isolate late responses.
Failures preserve edit inputs and actual code/request_id/details. Existing unknown
inbound references remain visible and require explicit removal; they are not healed.
The page navigates to the original Node Xray workspace for explicit recompile.
Save reports central persistence/not Pushed; reopening/reloading reports central
state and node application unchecked. There is no persistent pending/cache, old
applied inference, automatic policy, Push, retry or application claim.

The [PM04 task](../PM04/workers/client-binding-workspace.md#pm独立验收与交付)
and [PR #1802](https://github.com/wcyws/xui/pull/1802) record independent production
embedded-SPA/normal-Controller/SQLite browser proof: real entry-created identity
and dual Node bindings, false/[], readback, process reopen, actual VLESS/HY2 JSON
and maps, real 409/404 and existing compiler 500/INTERNAL_ERROR, explicit correction
and successful recompile. Only Node and explicit saved Draft/Core/API prerequisites
were prepared; no Client/Binding was preseeded. SQLite verifies unchanged
Draft/version/applied, Traffic, Task/revision. Component HTTP fixtures are separate
from this production proof. Identity update/delete, partial/delete/reset
Bindings and B quota/expiry/contributions/synchronization remain outside this subset.

## Saved configuration templates

The [#1997 explicit whole-template replacement contract](../PM15/workers/node-template-replace.md) is the current PM15-1997 task. Node mode gains only `replace_document:true`; omitted preserves the original unconfigured/no-applied/all-Bindings-empty guard. The new action confirms the actual template, target and read Draft version, replacing all four groups while preserving the old applied pointer/revision and every independent state. Only final confirmation posts; action/type/source/template/target/API/reload/cancel/client changes invalidate old confirmations/results and late responses. Every Binding, including disabled/empty/dangling, rejects replacement; missing saved targets are not initialized. One original caller transaction/current-template/GetTx/all-Binding-read/Patch/SaveTx returns the original saved result, without new CAS/provider/identity/policy/automatic SSH-Compile-Push. Complete fresh input/oracle and the added mode of the existing two proof files belong to the task. Implementation and PM independent fresh-literal/DB/key normal embedded-SPA proof passed 27 stages with a complete oracle constructed before fixture/results: pre-confirmation zero writes, full replacement preserving old state, original Xray Save/Clients association, same DB/key new Controller/browser Compile and SQL failure after target UPDATE across all15 tables/schema with original cause and explicit retry. All three related Go packages, REST/page, TypeScript and the normal build passed. Exact product/Role/resource closure belongs to Issue1997/PR1998. Permanent PM16 ownership and original polling/provider/renderer/HY2Auth limits remain.

The [#1990 contract](../PM15/workers/inbound-templates.md) delivers VLESS/Hysteria2 inbound templates in the same normal `/templates` page alongside the delivered [#1988 six outbound types](../PM15/workers/outbound-templates.md). The new type reads an explicitly saved Node/inbound into an independent complete configuration snapshot, supports CRUD/current version, and explicitly instantiates one saved target inbound in the original transaction. Implementation and PM independent production acceptance passed with fresh literals and DB/key, the original Save/Clients controls, and a new Controller/browser Compile. All 15 tables and schema were checked through 48 stages, including a real SQL failure with no partial writes; exact evidence and limits are in the task. The old outbound carrier, four-field wire, original 3006 SQL and completed CRUD/version/SQL rollback/Save/reopen/Compile proof remain valid at the unchanged version. Type/source/current version and named safe environment values replace configuration or credential dumps. Update reads the explicit saved source of the same template type; confirmed definition deletion and updates leave existing instances and later bindings independent.

Inbound instantiation requires authored target/tag/port and an explicit default outbound ID or empty mapping; a nonempty source dialer requires a separate unique target outbound ID whose unique nonempty tag is used. It reads all target Binding InboundIDs, including disabled/dangling references, only to reserve IDs, then deep-copies configuration through the original pure/Patch/SaveTx chain. It neither copies source members nor writes Binding or identity. Success shows the real new inbound ID/template version and explicit original Xray/Clients links, without navigation or overwriting another local workspace. Users separately edit actual Xray controls and Save, then associate an existing GlobalClient through the original Clients editor before saved-data Compile; same DB/key new Controller/new browser consumption and all15-table staged preservation are required by the task. Compile is separate from Core execution/Push.

Node/Draft reads are real existing APIs. Draft GET may independently create an empty version1 saved Draft before its separate identity read, whose failure does not undo initialization. Template commands use GetTx and never initialize missing rows. Type/source/target/template/API, reload, cancel and new edits invalidate old selections/results and reject late responses through the original token mechanism; failures retain inputs/code/request_id without retries. Secrets stay in complete typed snapshots and authorized target Drafts, while normal preview uses only the named whitelist and original credential-bearing environment hiding rule. Source snapshot/local/saved/Compile/running remain distinct. The delivered six-type outbound and two-P0 inbound contracts share one repository/API/page; the exact tagged DTOs, strict arms, SQL identity and accepted proof inputs belong to the original linked tasks. PM15 integrates the one product PR, permanent PM16 ownership remains; configured-node replacement with zero Bindings passed PM independent production proof in #1997; replacement with Bindings, merge, complete internal VLESS/Relay and default Freedom remain successors; bounded fresh-node cloning is the separate #1995 capability; the bounded node-template capability below has passed PM independent production verification.

The current [#1993 whole saved node contract](../PM15/workers/node-templates.md) delivers a third `node` arm in the same page. It snapshots the complete saved typed Document and current version, independently instantiates only an existing unconfigured target with no applied revision and no Binding of any kind, and changes only the explicitly entered Core APIAddress. All four groups, IDs, tags, order and internal references remain; source members, identities, node resources and Draft envelope are excluded. The node preview has source/current version, actual inbound/outbound counts and named safe environment values, without a singular protocol or configuration/credential dump. There is no single-value selector/tag/port/reference mapping for node mode. Original Xray Save, explicit existing GlobalClient association in Clients, and same DB/key new Controller/browser Compile are separate user actions. The original type/source/target/template/API/reload/cancel/edit token invalidation applies. The product and PM independent fresh p2 proof passed the complete 38-stage normal SQLite/Controller/embedded-SPA version chain, original Save and explicit Clients association, two-P0 identity Compile in a new process/browser on the same DB/key, real SQL500 with no partial writes across all 15 tables/schema including a nonzero snapshot, and the relevant Go/REST/page/TypeScript/normal build checks. Exact wire, empty-state rules, 23 Worker/13 PM paths, complete caller input/oracle, commands and renderer/provider limits belong to the task; exact PR, acceptance/archive and resource closure belong to Issue1993. The omitted-selector #1993 result remains unconfigured-only; #1997 delivers zero-Binding configured-node replacement with PM independent production proof, while replacement with Bindings, merge and complete internal VLESS/Relay remain successors; bounded fresh-node cloning is the separate #1995 capability.

## Fresh Node and full saved configuration clone #1995

The [#1995 contract](../PM15/workers/node-clone.md) provides a normal Nodes section separate from the existing onboarding and A/traffic controls. The user selects an existing saved source and explicitly enters new alias, host, SSH port, existing credential and Core APIAddress. Confirmation displays the source A quota/mode or missing state and explains that zero is exhausted and only central configuration is copied. One POST creates the new Node, full independent saved Document and optional independent A in one original caller transaction. No source membership, identity, B, ledger, counters, trust, applied revision, Task or node resources are inherited. Active source scope is two P0 inbounds and six non-Relay outbounds; inactive VLESS and all four groups/IDs/tags/references/typed opaque/presence values are preserved except the authored APIAddress.

The result shows the actual new Node ID, saved Draft/source version and A or unconfigured state, refreshes the existing list, and gives explicit Xray/Clients links. It does not navigate or associate/Compile/SSH/Bootstrap/Push automatically. Failure retains inputs/code/request_id; source/input/API/cancel/unmount invalidate old confirmations, results and late responses through the existing request-token convention. Original Xray Save, explicit association with an existing GlobalClient in Clients, and original saved-data Compile in a new Controller/browser on the same DB/key remain separate user actions. The implementation and PM independent fresh DB/key proof passed: 26 stages/31 child commands, original Save/Clients association, true identity Compile in a second Controller/browser, and all15-table/schema rollback after a real new Node insert followed by explicit retry. All nine related Go packages ran without skip; REST/page, TypeScript and the normal build passed. Complete fresh literals/oracle/commands and unchanged polling disclosure are recorded with Issue #1995/PR #1996; snapshots are included and observed fixture authentication failures do not guarantee polling cannot independently write in production. Zero-Binding configured-target replacement is the separately verified #1997 capability; replacement with Bindings, merge, complete internal VLESS/Relay and default Freedom remain successors.

## Static links, subscription files, native JSON and multi-Client ZIP

[#1986](../PM15/workers/all-clients-export.md) connects the ancillary multi-Client ZIP flow. PM15 independently ran fresh private p2 inputs for two different authenticated Clients through normal Controller/SQLite/original Push/embedded SPA: complete original results, the same ZIP Blob, unchanged standard-extracted native files directly to pinned Xray and separate VLESS/HY2 markers. Raw/Base64 mixed entries retained their original bytes and authentication. Exact product and Role closure are recorded in #1986. From the existing saved Client/Node/Binding export inputs, users explicitly Add to ZIP. The page keeps only temporary original request IDs and connection intent, replaces an existing Client in place, and allows remove/clear/one batch preview. Switching the selected Client or Node permits adding another Client while invalidating an old batch result. Identity edits or Save, Binding Save, Unassign/Delete/Reload, related source/format/selection/endpoint/TLS/local-port edits and queue edits invalidate the result; API instance changes clear the queue, and request tokens reject late responses.

The ancillary all-clients POST returns ordered Client ID/entry-name/original complete ExportResult and one ZIP artifact only when every selection is exportable. Display each original row/URI and full file content; blocked/unsupported keeps all per-Client diagnostics but disables the whole ZIP. Download decodes the explicit outer Base64 carrier once to bytes and uses an application/zip Blob, with no second POST or frontend ZIP/native renderer. Inner raw/Base64/native bytes, source/identity/current restrictions and trust boundaries below remain unchanged. No new Draft initialization, identity snapshot, Save/Push/synchronization or public download URL is introduced; existing BindingEditor GET remains. Full wire/filename/runner and independent fresh PM inputs belong only to the linked task.

The [shared source/DTO/identity contract](../PM15/workers/static-links.md) defines the connected static export;
[#1980](../PM15/workers/vless-transport-links.md) adds VLESS WS/gRPC/XHTTP to the existing RAW subset.
Transport fields come from the final patched compiled member. XHTTP effective extra replaces outer advanced fields,
then outer host/path/mode takes priority. Client TrimEx changes and parameters outside the declared subset yield precise unsupported;
gRPC local tuning comes from real client Config and need not equal server tuning.
Clients uses the selected real Client/Node's persisted Binding InboundIDs, including
IDs missing from the current Draft view. Unsaved Binding checkboxes and identity
inputs do not become export selections or credentials. Users enter each advertised
host/port and applicable SNI/pin/REALITY short ID explicitly. Source defaults to the
original applied Frozen; saved_draft is an explicit, unapplied alternative.
The original dialog defaults to Raw links and offers Base64 subscription file through
the Export format selector. The [#1984 native contract](../PM15/workers/xray-client-json.md) adds Xray client JSON, exactly one explicit selection and a required local SOCKS port (initially blank, integer 1..65535). Zero or multiple selections and invalid ports disable preview; no first connection or port default is inferred. Base64 wraps the original full UTF8/LF list once on the
backend; it keeps original preview URIs, authentication, labels and diagnostics.

The result keeps source/version/recorded/read times, final listen and advertised
endpoint, current identity-change/Binding/B/A facts, independent safe Node runtime
and exact unsupported/blocked reasons separate. Unknown runtime is unconfirmed,
central applied/B eligibility does not prove current execution. Applied credentials
remain from the original final compiled member after current identity edits;
saved_draft uses the original CompileFrozen path. No export action initializes a
Draft, saves, synchronizes limits or Pushes. The original Binding editor keeps its
existing Draft GET behavior.

Preview and download use one artifact. Raw is `xui-links.txt`, one original URI per
LF-terminated line. Base64 is `xui-subscription-base64.txt`, standard RFC4648 padded
encoding of the entire raw UTF8 list including its final LF, with no outer BOM,
line wrapping or final LF. Both use `text/plain; charset=utf-8`. Blob downloads the
exact returned content without another POST, renderer or frontend encoding.
The native artifact is xui-xray-client.json/application/json: one complete UTF8 object, two-space indent and final LF, one 127.0.0.1 SOCKS noauth/UDP inbound and one selected proxy outbound. Show the complete artifact.content preview and download that same Blob without frontend JSON construction. Any blocked or unsupported selected row leaves artifact null in all formats.
Client/Node/source/format/selection,
advertised/TLS/local SOCKS port changes or identity/Binding Save invalidate the old artifact;
request tokens isolate late responses from the previous format. Mock/unavailable providers report honest
unavailable for this method. Fixed consumer versions, literal inputs, normal
embedded-SPA/SQLite/Push and same-file marker proof are recorded in the task;
PM independently verified the three VLESS transport lines from the same Blob through original v2rayN Resolve/InitApp/real Config/ContextBuilder/Generator and pinned Xray to real markers. The fixture supplies private CA trust separately via SSL_CERT_FILE; the URI alone does not establish that trust. Original RAW and official HY2 Config/client proofs remain in #1978; export writes were zero with independent production polling writes observed.
Official HY2 with a private CA requires extra client trust; URI pin does not
replace normal CA/SNI verification. [#1982](../PM15/workers/subscription-file-import.md)
independently verified the complete downloaded Base64 text entering original v2rayN
AddBatchServers, real SQLite VLESS/HY2 Profile readback after the import process exited,
and the persisted imported VLESS through its original ContextBuilder/Generator/Xray
to a marker. The new fixture used its own database and CA; the runner exited zero.
Original v2rayN HY2 TrimEx, cleared ALPN and pin-to-AllowInsecure conversions remain
consumer limitations; Base64 changes no trust or source fields. Fixed Xray native leaf pin verification succeeds on an exact leaf hash before CA/SNI; without a pin normal CA/SNI is required. This differs from the official HY2 URI consumer above. PM independently ran a fresh private p2 through normal Clients and original Push: one POST per connection, full preview equal to artifact and original Blob, then each unmodified file directly to pinned Xray config-test/run and its separate VLESS/HY2 marker. VLESS used normal private CA/SNI with extra SSL_CERT_FILE; HY2 used the new exact native leaf pin with no extra CA. The runner exited zero, export stack/HTTP goroutine writes were zero, independent polling remained active, and all task ports were released. These native files contain one loopback SOCKS and one selected proxy; they do not expand the internal outbound editor. Multi-Client ZIP and its extracted original-file proof are separately recorded under #1986; full internal VLESS outbound editing, public subscription servers and remote refresh remain outside these results.

## Typed Draft workspace

The [ordinary VLESS client TLS contract #2087](workers/outbound-vless-tls-form.md#pm-独立审查与生产亲验) delivers a C29-F06 consumer on current `texts.outbounds`: explicitly select an existing ordinary VLESS with a matching RAW/XHTTP/WS/gRPC arm, `security.Kind=tls` and a plain TLS object. It reuses the #2083 ordinary-source reader: absent/null/empty id can still be recovered in the original six-field editor; nonempty internal, conflicting or non-string service_uuid is never converted. Identity and actual Kind are read-only. Its three groups cover exactly ServerName, ALPN, Fingerprint; PinnedPeerCertSHA256, VerifyPeerCertByName, DisableSystemRoot, AllowInsecure; MinVersion, MaxVersion, CipherSuites, EnableSessionResumption, CurvePreferences and ECHConfigList. The two lists are ordered original string rows, three flags are bool and the rest string. Keep/Set/Unset writes only explicit differences; empty/duplicate rows, zero-row `[]`, whitespace and unedited presence/unknown/lossless number tokens remain. Cancel/no-op keeps original text, and collapsing groups or switching actions keeps authored inputs.

The consumer uses original editGroup/formsEditKey, reciprocal old/new Submit including no-op, and both REALITY generation guards. Submit performs no HTTP or persistence; original Save alone stores the target typed Draft, a new Controller/browser reads actual controls from the same DB/key, and complete Compile consumes saved values. Server-only Certificates/RejectUnknownSNI/ECHServerKeys remain stored without controls or outbound output; common/client fields follow original omitempty. AllowInsecure true is saved but fails the original Compiler with no artifact; explicit false restores it without the old wire or automatic pin/name. Pin stays a Core-interpreted hex SHA256 string, without the reference panel's Base64 hint. Local lexical preservation, typed DB normalization, renderer output and network effects are separate. PM independently reviewed the complete diff/provider/reference and all five runnable sources, then personally passed its pre-dispatch sealed Orchid WS+TLS input/full literal oracle through normal embedded production SPA: thirteen actual controls, original Save, same DB/key new Controller/browser readback and five complete twelve-field Compile responses. Unsaved=baseline; saved=reopened=recovered. AllowInsecure=true produces the original HTTP500/INTERNAL_ERROR with no data; explicit false restores the full response. All discovered schema/22 tables/42 rows/BLOBs, identities and nonzero independent A/B history remain unchanged for pure/startup/shutdown actions; four Saves change only target document/version/time with +1 each. Targeted components, 26 old-entry reciprocal Submit/no-op, both REALITY guards, typecheck and normal build pass; HTTP-simulated page checks are separate. Normal polling remains enabled with disclosed invalid-key/sentinel isolation, not external Node health. The task owns runnable sources, full originals, presealed oracle, exact acceptance-check corrections for generic API errors/inactive typed null arms, and local/typed/renderer/network limits; product and lifecycle facts stay in #2087/PR2088. Unchanged #2081/#2083/#2085/#1936 evidence and behavior remain applicable. Other REALITY editing, RAW/XHTTP/DownloadSettings, combination switching and full Relay/Copy remain with their owners.

The [ordinary VLESS upstream contract #2081](../PM05/workers/vless-upstream-draft.md) delivers authored `id` and optional uint32 `level` through the original C29-F04 JSON/Save/Frozen Compile chain. PM05 independently verified the complete unmodified official-Core gRPC+TLS/max-level marker and wrong-ID control; its Worker ran WS+TLS/level0. This backend/Core evidence remains reusable while those paths are unchanged. Ordinary upstream authentication is separate from inbound GlobalClient and internal ServiceUUID; internal RAW+REALITY/canonical UUID gates and existing Copy scopes remain.

The [six upstream fields #2083](workers/outbound-vless-upstream-form.md) adds a C29-F06 local consumer for an explicitly selected existing ordinary VLESS RAW/XHTTP/WS/gRPC outbound: address, decimal port1..65535, sensitive id, encryption, flow and optional uint32 level. Keep/Set/Unset preserves every unedited arm, stream parameter, presence and lossless number token; strings are authored without trimming, UUID generation or defaults. Actual transport/security Kind is read-only. Missing/null/empty ordinary id stays editable for explicit recovery; nonempty internal service_uuid and conflicting sources cannot be converted. The original internal nine-field editor and FinalMask gates remain. Submit uses original editGroup/formsEditKey and reciprocal no-op/REALITY generation guards; original Save owns persistence, a new Controller/browser uses the same DB/key for six actual-control readback, and complete Compile reads only saved typed values. PM independently ran its sealed Lotus WS+TLS/max input through the normal embedded production SPA, same DB/key new Controller/browser and complete twelve-field Compile, including Unset id failure and explicit same-form recovery; all schema/22 tables and nonzero independent state were preserved, with only the target Draft three columns/version changing on Save. Full material, the initial Go-module path failure and exact evidence belong to the task. No backend/API/schema/identity/transport-security editor is added; Other REALITY/DownloadSettings, VLESS/Relay Copy and full Relay remain with their owners; ordinary client TLS is scoped by #2087 above.

The [ordinary VLESS outbound WS/gRPC consumer #2085](workers/outbound-vless-ws-grpc-form.md) uses the same current `texts.outbounds` and ordinary-source reader as #2083. Explicitly select an existing VLESS with `transport.Kind=ws/grpc` and a plain matching `WS/GRPC` object; missing/null/empty ordinary id remains eligible for separate six-field recovery. Internal/non-string/conflicting sources cannot be converted. The WS editor covers Host, Path, Headers, AcceptProxyProtocol and HeartbeatPeriod; gRPC covers ServiceName, Authority, MultiMode, IdleTimeout, HealthCheckTimeout, PermitWithoutStream, InitialWindowsSize and UserAgent. Identity and actual transport/security Kind remain read-only. Keep/Set/Unset changes only authored members, preserves untouched presence/unknown/lossless number tokens and all other arms/texts, and leaves Cancel/no-op text unchanged. Strings are exact, Headers are string rows (last duplicate wins; zero rows means `{}`), HeartbeatPeriod accepts uint32 and the three gRPC numbers accept signed int32. Collapsing advanced controls does not clear values.

WS Host/Path/Headers and gRPC fields describe outbound client behavior; AcceptProxyProtocol is stored/emitted without claiming client consumption. Legacy Headers.Host interpretation stays in Core without moving or deleting Draft members. Signed negative gRPC timeout/window values stay saved; only the original renderer maps nonpositive timeouts/negative window to zero. Submit reuses original editGroup/formsEditKey, reciprocal old/new Submit including no-op and both REALITY generation guards. Save alone persists, new Controller/browser actual controls read the same DB/key, and the original complete Compile reads saved data. PM independently passed the sealed Iris dual-target input/full literal oracle through normal production embedded SPA, all thirteen actual controls, original Save, same-DB/key new Controller/browser and complete Compile, including original six-field encryption failure and explicit recovery. All schema/22 tables and independent nonzero state were preserved; only four target Draft Saves changed document/version/time. The task owns runnable input/source hashes, complete response/maps/trace, control readbacks and whole-schema/table evidence. This adds no backend/API/schema/validator, combination switch, creation or network/Push proof; unedited #2081/#2083 evidence and internal credentials/gates remain applicable. Other REALITY editing, RAW/XHTTP/DownloadSettings and complete Relay/Copy remain with their owners; #2087 above scopes ordinary client TLS.

The [same-node six ordinary outbound deletion consumer #1999](workers/outbound-delete-form.md#pm-独立验收与交付) is connected to the existing Xray local workspace and independently verified by PM. It selects one actual object, requires final confirmation and blocks every surviving typed inbound default/outbound dependency by exact ID or sibling in/out sockopt.dialerProxy by exact tag, showing all locations. Deletion preserves every survivor and its order/lossless values plus the other three texts; VLESS/internal credentials are excluded. It reuses editGroup/formsEditKey/pending, including relevant no-op and both generation guards. PM ran normal embedded SPA with a different new literal/fresh DB-key: Cancel, four reference guards, explicit original Basic/Sockopt reference edits, six single deletions, original Save, same-DB/key new Controller/browser actual controls and three complete saved-value Compile comparisons against the independent literal oracle. All 15 tables/schema and nonzero snapshots were compared; only the target Draft's document/version/time changed on Save. Local lexical preservation, original typed normalization, renderer output and runtime remain separate. The UI discloses possible implicit default changes and opaque-reference limits; users may explicitly select a retained outbound through original inbound Basic. C13-F03 remains an unconnected Go service, polling is unchanged and no reference cleanup, Freedom injection or runtime-preservation promise is added. Full source/results and component/HTTP-simulated lifetime proof belong to the task.

The [saved cross-node six-outbound copy contract #1965](../PM15/workers/cross-node-outbound-copy.md#pm-独立验收与交付) adds `CrossNodeOutboundCopyEditor` and `ApiClient.copyOutbound`. It reads saved `view.draft`, with an explicit other Node/tag and separate target ID choices for each nonempty source dependency/dialer; empty references remain empty. One original transaction/Patch saves a complete typed independent target copy while source local edits remain. Errors retain inputs and code/request_id; confirmation hides secrets and displays actual non-sensitive environment values. Success links to the original target editor for separate Save/reopen/Compile and explicit inbound routing. No Freedom is injected and existing explicit routes remain; canonical sorting can change the implicit default outbound. Typed preservation, opaque limits, renderer consumption and runtime behavior are separate. PM independently ran normalproduction six UI copies, representative original controls, independent Save, same DB-key new Controller/browser, complete Compile/maps and explicit routing, plus minimal dangling/conflict/missing-mapping/save-failure cases. Inputs, literal oracles, write boundaries and lifecycle belong to the task/Issue.

The [saved cross-node two-P0 copy contract #1962](../PM15/workers/cross-node-inbound-copy.md) adds CrossNodeInboundCopyEditor and `ApiClient.copyInbound`. It uses saved source configuration and all source memberships, including disabled members, with one explicitly selected other Node, target tag/port/outbound (or no explicit mapping), and explicit Enabled choices for newly created target bindings. Existing target memberships, order, duplicates and Enabled remain; IDs avoid dangling references. The new REST command saves target Draft and bindings in one transaction. Source local edits remain untouched; errors retain inputs and the common code/request_id. Confirmation exposes only non-sensitive environment values. Success links to the original target editor/Compile; it does not Push. The original same-node local copy keeps its separate Save behavior. Runnable sources, independent expected values, same-DB/key new Controller/browser proof and SQL rollback evidence are owned by the task.

The [same-node two-P0 inbound copy contract #1959](workers/inbound-copy-form.md) defines explicit existing VLESS/Hysteria2 source selection and authored nonempty tag/decimal port. Copy appends an independent first-free node-scoped inbound-n, changing only id/tag/port; every other lossless configuration member, security parameter, ordered list, reference, unknown/null/presence and number token remains. Existing forms edit the copy through original editGroup/formsEditKey, all affected no-op submissions and both REALITY guards. Copy remains local/unsaved, reuses source connection/security settings and leaves source/routing references unchanged. Original Save persists; a new Controller/browser reads actual controls from the same DB/key. Document has no ClientRefs: only an explicit existing-Client Binding Save in Clients adds the new IDs while retaining source memberships, before original Compile projects real UUID/HY2Auth/stat identity and maps/trace/default routing. PM independently reviewed the complete diff/provider/eight executed sources and ran normalproduction with two UI copies, seven reopened control groups, an explicit existing-client Binding and complete Compile/maps/trace/default routes. Pure stages preserve all tables; Draft Save and Binding Save have separate exact write boundaries. Runnable input/oracles, prepared polling isolation and local-versus-typed-versus-renderer limits belong to the [PM acceptance](workers/inbound-copy-form.md#pm-独立验收与交付); this adds no backend/API/schema/dependency/renderer, cross-node C08-F06/C12-F01 or Core/network/Push claim.

The [same-node six non-Relay outbound copy contract #1957](workers/outbound-copy-form.md) implements explicit selection of an existing local source and a nonempty authored new tag. Copy appends a new first-free node-scoped outbound-n identity and retains every other lossless configuration member, upstream credential, dependency ID and numeric token. Existing forms edit the independent copy, using original editGroup/formsEditKey, pending invalidation and both REALITY generation guards. Source objects/references and other groups stay unchanged. Original Save owns persistence, fresh Controller/browser actual controls read the same DB/key, and Compile reads saved typed values; only explicit inbound selection of the new ID changes default routing. Copy reuses source connection/authentication settings and remains unsaved. VLESS/internal credentials, central identities/Bindings and A-B history are outside this copy action. The task owns runnable material and bounded independent acceptance; this does not implement C08-F07/C13-F01, cross-node Copy/Template/Relay/WARP/Profile or network/application behavior.

The [existing VLESS combination contract #1955](workers/inbound-combination-form.md) extends the same Basic target/dialog/Submit with explicit transport and security choices. Only supported ordinary transport/security objects are editable; unavailable combinations retain original JSON while basic/protocol fields stay usable. A final changed group alone replaces its known typed arms with one empty matching arm (none has no active arm), retaining unknown members, the unchanged group, protocol and advanced fields. Final original selections keep the entire group, including a change away and back. The original Submit displays old/new changed categories and clear-parameter/complete-existing-form/unsaved guidance without sensitive values; actual combination changes ending in WS+REALITY are blocked until an explicit correction. Existing WS/gRPC/XHTTP/TLS/REALITY forms complete the local target, using original editGroup/formsEditKey and both generation guards. Original Save persists, same DB/key new Controller/fresh browser actual controls read back, and original Compile consumes saved typed data and true central UUID/CoreEmail/stat identity. Save failure retains local input, and Compile before Save reads the old combination. Exact material and proof limits are in the task; ID/protocol/Binding/internal outbound service identity and backend/provider ownership stay unchanged.

The [existing VLESS protocol consumer #1953](workers/inbound-vless-protocol-form.md#pm-独立验收与交付) extends the original Basic editor and its existing target/open/Cancel/Submit. The VLESS-only protocol group edits original protocol_config.decryption and flow with existing Keep/Set/Unset controls; the four basic fields submit together. Only a plain protocol_config object is editable; absent/null/array/number/string stays unchanged while the original basic fields remain usable. Keep preserves unknown/null/presence/numeric tokens, Set retains exact strings including empty/whitespace, and Unset removes only the chosen member. Decryption uses the existing hidden original summary/password input. The protocol group retains the original protocol value; current Basic transport/security selection follows #1955, and flow applies to each actually bound Client and does not edit identity or Binding. Current local text, original editGroup/formsEditKey, pending/Node/API/Save/reload/restore and both REALITY generation guards remain the same source/lifetime. Submit is local only; Save persists, fresh Controller/browser actual controls read the same DB/key, and original Compile projects real GlobalClient UUID/stat identity and emits nonempty settings.decryption/client.flow. The original builder rejects unknown/null/nonstring payload members; empty values are omitted only by the existing renderer. Compile does not validate every Core protocol value or establish network/application support. PM independently passed the normal embedded production build and six actual control values after Save/same-DB-key new Controller/fresh browser, real identity Compile consumption, empty-flow omission and null failure/Unset recovery. Sixteen pure browser stages plus two shutdowns preserve all fourteen tables; four Saves change only the target Document/version/time with +1. Runnable inputs, preparation limits and full-table evidence belong to this task; no parallel selector, provider/API/schema/dependency or identity source is added.

The [two P0 inbound creation consumer #1951](workers/inbound-create-form.md#pm-独立验收与交付) appends one local VLESS or Hysteria2 object after explicit protocol/tag/port input. VLESS requires explicit RAW/XHTTP/WS/gRPC, none/TLS/REALITY and decryption; optional flow stays omitted when empty, and WS+REALITY cannot be added. Hysteria2 uses fixed version 2/Hysteria/TLS. Only matching empty arms are created, with a first-free stable node-scoped inbound-n ID; existing rows, number tokens and other groups remain unchanged. Existing basic/transport/security/advanced forms complete the new target. Original editGroup/formsEditKey covers creation, all existing submissions and both generation guards. Add remains unsaved; original Save persists the typed Document, then the existing Clients page explicitly saves a Binding to an existing GlobalClient before original Compile. Document carries no ClientRefs or identity credentials. PM independently verified normal embedded production, fourteen migrations and a new SQLite/key: five UI-created targets, same-DB new Controller/new browser twelve actual form records, two explicit Binding saves, real UUID/HY2Auth/stat maps/trace/routing and duplicate correction. The task records exact inputs, table-write boundaries and preparation limits; this establishes center persistence/Compile consumption, without extending Core/network/Push or C12-F01/backend ownership.

The [six non-Relay outbound creation consumer #1946](workers/outbound-create-form.md#pm-独立验收与交付) adds one exact minimal typed arm and a first-free stable node-scoped outbound-n ID to current texts.outbounds after explicit protocol/tag selection. Existing forms supply real parameters; Hysteria2 alone has fixed version2/Hysteria/TLS structure. Original editGroup/formsEditKey and pending invalidation cover creation, all previous editors and both generation guards. PM independently reviewed the full diff/provider/six source assertions and passed normal embedded SPA/14 migrations/new SQLite: six UI-created targets, original protocol/TLS inputs and Save, the same DB/key with a new Controller/fresh browser and all 16 actual necessary inputValue readings, then identical complete Compile artifacts. Addition leaves inbound routing unchanged; explicit original inbound selection of the new HTTP ID produces its tag. A real duplicate tag fails original Validate/Compile with no artifact and recovers after explicit basic-form correction and Save. 38 browser pure operations plus 2 shutdowns preserve all schema/14 tables; 5 Saves change only target Document/version/time with +1. Existing VLESS/all arms/internal service identity, Clients/Bindings/nonzero independent A-B/history/applied/Task/revision/other Drafts and all other compiled contents/maps/trace remain. Typecheck/normal build and affected components pass; reciprocal nineteen-entry lifetime, both generation guards and Save failure retention use simulated HTTP. Runnable source/results and prepared polling/local-lossless/typed DB/renderer limits are in the task. No Core/network/Push/Relay or C13-F01 capability is claimed.

The [seven-P0 outbound basic consumer #1942](workers/outbound-basic-form.md#pm-独立验收与交付) delivers the bounded C29-F06 consumer of current local `texts.outbounds`: explicit existing freedom/blackhole/vless/hysteria2/socks/http/wireguard selection and only the common tag/send_through. Tag keeps its required string key with Keep/Set; send_through uses original string Keep/Set/Unset without trimming or defaults. IDs/protocol/dependency stay read-only, internal service_uuid and all protocol/advanced arms stay unchanged. Submit uses original editGroup/formsEditKey, including reciprocal no-op invalidation with all original editors and both generation guards. Original Save owns persistence. PM independently reviewed the complete diff/provider/six runnable sources and passed normal embedded SPA/14 migrations/new SQLite: seven-target Save, the same DB/key with a new Controller/fresh browser profile and all fourteen actual inputValue readbacks, original Compile and stable-ID default routing to the new tag. Canonical order changed and actual trace pointers identify the renamed outputs; all other complete config/json/maps/trace content remains. Twenty-five browser pure operations plus two shutdowns preserve all schema/14 tables; three Saves change only target Draft Document/version/time with +1 each, retaining internal service identity/Bindings/nonzero A-B policies and ledger history/applied. Typecheck/normal build and affected public components pass; eighteen-editor reciprocal no-op invalidation, both generation guards and Save failure retention use simulated HTTP. An actual duplicate tag failed through the original saved-data Validate/Compile with no compiled artifact and recovered after explicit same-form correction and Save. Raw/opaque authored tag references are not rewritten; dependency is graph-only. Local lossless presence differs from typed DB empty/null/unknown normalization and renderer omission; canonical sorting/fingerprint/maps/trace may derive new values. Runnable production inputs, independent acceptance and limits remain in the task; no API/backend/Core network/Push or Relay lifecycle is added.

The [existing outbound FinalMask entry extension #1940](workers/outbound-vless-finalmask-form.md#pm-独立验收与交付) delivers the bounded C29-F06 consumer: select an existing local VLESS/raw/reality with matching objects and edit only nested vless.final_mask through the original editor. The Hysteria2 target, ordered type/opaque JSON masks, complete QUIC14/typed UDP Hop, lossless presence controls and shared editGroup/formsEditKey stay in one entry. PM independently reviewed the full diff/provider-consumer/six runnable sources and passed normal embedded SPA/14 migrations/new SQLite: TCP4/UDP8/QUIC14/typed Hop Save, the same DB/key with new Controller/fresh profile and all 45 actual value inputValue readbacks, exact tag Compile and original congestion HTTP500/no artifact followed by explicit same-form correction. Exact large integers remain; twelve browser pure operations plus two shutdowns preserve all schema/14 tables, three Saves change only target Draft Document/version/time with exactly +1 each. Internal service identity/Bindings/independent nonzero A-B policies/ledger history and complete other compiled config/json/maps/trace remain. Typecheck/normal build and affected public components pass; seventeen-editor reciprocal no-op invalidation and both generation guards use simulated HTTP. Source, exact inputs/results, preparation and local/typed/renderer limits remain in the task. Internal service_uuid and RAW+REALITY remain, with no backend/API/Core runtime, network or application claim.

The [VLESS RAW+REALITY connection form #1936](workers/outbound-vless-connection-form.md) consumes current local `texts.outbounds` through C29-F06: explicit existing VLESS/raw/reality matching objects, four protocol fields address/port/encryption/flow and five original client REALITY strings Fingerprint/ServerName/PublicKey/ShortID/SpiderX. Identity and Kind stay read-only; internal service_uuid receives no new display/edit/generate/Client control. Member Keep/Set/Unset, lossless explicit differences and reciprocal no-op invalidation across seventeen editors reuse original editGroup/formsEditKey and both original generation guards. Server-only Reality fields and all other arms remain stored. PM independently passed the normal production Save, same DB/key new Controller/new browser actual nine-control readback and saved-data Compile, empty-encryption failure followed by explicit correction, and all-table preservation boundaries. Public component tests prove editor invalidation with simulated HTTP. Runnable source, preparation and local/typed/renderer limits remain in the task; no backend/API/identity lifecycle, Core network or Push proof is added.

The [Mux/XUDP contract #1930](workers/outbound-mux-form.md#pm-独立验收与交付) delivers one new C29-F06 consumer of current local `texts.outbounds`: explicit existing seven-P0 selection and only sibling mux enabled/concurrency/xudpConcurrency/xudpProxyUDP443. Both integers retain the full signed int16 range; Keep/Use/Unset and member Keep/Set/Unset preserve untouched presence/tokens, empty/unknown policy and disabled members. Submit uses the original editGroup/formsEditKey, including reciprocal no-op invalidation across all sixteen editors. PM independently reviewed the complete diff/provider-consumer/eight runnable sources and passed one normal embedded SPA/14 migrations/new SQLite run: seven targets/common Save, same DB/key new Controller/fresh profile actual 28-value and 35-action inputValue readbacks, exact seven-tag Compile and original illegal-policy HTTP500/no artifact followed by explicit same-form correction. Empty policy remains saved empty and only renderer output defaults to reject. Thirty-six pure browser operations and two shutdowns preserve all schema/14 tables; three Saves change only target Draft Document/version/time with exactly +1 each. Other arms/order/internal identities/Bindings/independent nonzero A-B policies/both Clients’ nonzero ledgers/history and complete compiled maps/trace remain. Typecheck/normal build and affected public components pass; sixteen-editor/generation/Save-failure checks use HTTP simulation. The seven typed providers/C17-F03/C16-F09 are reused. Save/Compile do not establish protocol/flow runtime compatibility, upstream support or application. Exact prepared inputs, runnable source, local/typed/renderer limits and PR/Role/Git/resource lifecycle remain in the task/#1930; no backend/API/schema/dependency or network matrix is added.

The [VLESS/Hysteria2 outbound Sockopt contract #1926](workers/outbound-sockopt-form.md#pm-独立验收与交付) delivers the C29-F06 consumer of current local `texts.outbounds`: only sibling `outbounds[].sockopt`, all 20 fields, four Happy Eyeballs members, ordered custom rows with six strings and ordered XFF strings. It reuses inbound Sockopt interaction, lossless integers/presence and original editGroup/formsEditKey across all fifteen old/new editors. Identity and actual transport/security Kind remain read-only; VLESS RAW+REALITY/internal service identity and all endpoint/Auth/TLS/FinalMask/xmux/mux arms stay unchanged. PM independently reviewed the full diff/provider-consumer/eight source files and passed normal embedded SPA/14 migrations/new SQLite: both complete forms Save, same DB/key new Controller/fresh profile 172 actual-control inputValue readbacks and exact saved-data Compile. Numeric negative/fractional/exponent TFO and boolean false, maximum uint64 and HE saved zeros with output-only 1/4 defaults pass; original enum HTTP500/no artifact recovers through explicit correction in the same form. Sixteen pure browser operations and two normal shutdowns preserve the whole schema/all14 tables; three Saves change only target Draft Document/version/time with exactly +1 each. All other arms/internal identity/Bindings/nonzero A-B ledgers/history and complete compiled maps/trace remain. Typecheck/normal build and affected public component checks pass; fifteen-editor reciprocal no-op/old-generation and Save-failure checks use HTTP simulation. Preparation, normal polling/invalid-key-sentinel isolation and typed normalization limits stay in the task. Existing providers/direct Go calls do not change; only UI/persistence/original Compiler consumption is proven. Exact PR/Role/Git/resource lifecycle facts stay in #1926/#5.

The [Hysteria2 outbound FinalMask / QUIC contract #1924](workers/outbound-hysteria-finalmask-form.md) delivers the C29-F06 consumer on current local `texts.outbounds`: explicit existing Hysteria2/object selection, nested `hysteria2.final_mask` ordered TCP/UDP type and arbitrary opaque settings JSON, all fourteen QUIC members and typed UDP Hop ranges/interval. It reuses the existing lossless/presence/list controls and original editGroup/formsEditKey, including reciprocal no-op invalidation across all fourteen old/new editors. Identity, versions and transport/security remain read-only. Original Save, same DB/key new Controller/new browser actual control readback and saved-data Compile own persistence and consumption. PM independently reviewed all product changes/provider-consumer/eight source files and passed normal production embedded SPA/14 migrations/new SQLite: 3 TCP and 7 UDP rows, QUIC14 and three typed range/interval inputs Save, same DB/key new Controller/new browser profile actual41-control readback and exact Compile. Unsupported congestion returns the original HTTP500 INTERNAL_ERROR with no artifact; explicit correction in the same form restores Save/Compile. Fourteen whole-schema/table pure checks write nothing; three Saves change only target Draft Document/version/time with exactly +1 each. Normal polling and prepared invalid-key/sentinel isolation, preserved identities/nonzero ledgers/history and local consumer limits are documented in independent acceptance. Public new/inbound FinalMask and fourteen-editor page checks (HTTP simulated), typecheck and normal build pass. Exact product/Role/Git/resource lifecycle facts remain in #1924. This delivery proves the new UI/persistence/compiler path; prior Auth/TLS proof is reused and mask/QUIC/UDP Hop network effects are outside its scope. Precise fields, allowed paths, command and acceptance assertions stay in the task.

The [Hysteria2 outbound client TLS contract #1922](workers/outbound-hysteria-tls-form.md#pm-独立验收与交付) delivers the C29-F06 consumer on current local `texts.outbounds`: existing Hysteria2/security.Kind=tls/TLS-object selection and thirteen original string/string[]/bool members, grouped as client TLS, certificate verification and advanced TLS. Identity, Kind and stored versions are read-only. Keep/Set/Unset, ordered string rows and existing lossless controls preserve untouched fields; server-only RejectUnknownSNI/ECHServerKeys/Certificates remain stored without controls or outbound output. Submit uses original editGroup/formsEditKey with reciprocal no-op invalidation across all thirteen old/new editors. Original Save, same DB/key new Controller/new browser actual thirteen-control readback and saved-data Compile own persistence and consumption; AllowInsecure=true saves but fails the original Compiler with no artifact, explicit false resolves it without synthesized pin/name. PM independently reviewed the complete product diff/provider-consumer/materials and passed the normal embedded SPA/14 migrations/new SQLite thirteen-control Save, same DB/key new Controller/new browser actual readback/Compile and AllowInsecure failure/explicit-false recovery. Full untouched Compiled.JSON on pinned official Core obtains the marker with the correct leaf pin; changing only the pin through the same form causes a certificate rejection on a new Core connection. Sixteen pure operations preserve all schema/14 tables; five Saves change only the target Draft Document/version/time. Thirteen-editor reciprocal no-op and stale-generation checks use component HTTP simulation. Runnable materials disclose prepared inputs, normal polling with invalid SSH-key/sentinel isolation and local consumer limits; exact PR/Role/Git/resource facts remain in #1922. This adds no API/backend/renderer/application path and does not claim runtime effects for every TLS field or Node deployment. Complete inputs, minimum proof and preparation remain in the task; other protocol/advanced/Relay/WARP/Profile/creation/deletion remain successors.

The [Hysteria2 outbound contract #1920](../PM06/workers/outbound-hysteria-auth.md#pm-独立验收与交付) provides a C29-F06 consumer on current local `texts.outbounds`: explicit existing Hysteria2/Hysteria object selection, address/port and transport Auth/UDPIdleTimeout in two visible groups. Identity, both stored versions and security Kind are read-only; Auth uses the original hidden summary/password input. Four member Keep/Set/Unset actions retain untouched presence and numeric tokens through existing lossless controls. Submit uses original editGroup/formsEditKey; all eleven original editors and this editor invalidate one another after Submit including no-op. Original Save, same DB/key new Controller/new browser actual four-control readback and saved-data Compile retain their roles. Shared typed Auth emits nonempty original `auth` only outbound; inbound authentication remains PM04 Client/Binding→settings.clients/validator. Timeout0 stays0 in storage and only renders60; original version/timeout/Masquerade errors remain. PM06 owns implementation, runnable material and independent normal embedded-SPA/SQLite plus unmodified Compiled.JSON official-Core upstream marker/wrong-Auth proof, with preparation and limits stated in the task. PM06 independently passed normal production embedded SPA/14 migrations/new SQLite four actual controls Save, same DB/key new Controller/new profile readback/Compile, timeout1 failure explicitly corrected to0, and unmodified complete artifacts on the official Core with authenticated upstream marker and wrong-Auth new-connection rejection. All schema/14 tables remain exact for14 pure checks; four Saves change only the target Draft, preserving identities/Bindings/nonzero ledgers/history/applied. Twelve-editor reciprocal no-op/stale-generation checks are component tests with simulated HTTP. Preparation and local Core consumption limits are in the task; exact PR/Role/resource lifecycle facts remain in #1920. Full TLS/advanced/Relay/Profile/creation/deletion and Node deployment remain outside this subset; precise results stay in #1920.

The [WireGuard contract #1911](workers/outbound-wireguard-form.md#pm-独立验收与交付) provides the C29-F06 consumer on the same local `texts.outbounds`: an explicit existing WireGuard selector, hidden private key/PSK, ordered address/peer rows, original Base64 reserved wire with readable byte input, and exact signed int32 MTU. Keep/Set/Unset and list Keep/Use/Unset preserve untouched values; Interface/Workers remain stored without controls or renderer output. Submit uses original editGroup/formsEditKey; all ten original editors and WireGuard invalidate each other after Submit including no-op. PM independently passed normal embedded SPA/14 migrations/new SQLite with all five groups, original Save, same DB/key new Controller and browser profiles, eleven actual reopened inputs, original Compile and one empty-endpoint failure explicitly corrected in the same form. Whole-table/schema assertions prove Cancel/no-op/Submit/read/Compile zero writes and three Saves changing only the target Draft Document/version/time; other Drafts/arms/identity/Bindings/A-B nonzero ledger/history/applied remain unchanged. Runnable material states normal polling/invalid SSH-key sentinel isolation and browser environment limits. Local lexical preservation differs from typed DB normalization; full WARP/account generation, other fields and tunnel effects remain successors.

The [Freedom / Blackhole contract #1905](workers/outbound-direct-form.md) delivers this C29-F06 form subset on the same local `texts.outbounds`: four Freedom scalars, complete fragment packets/three typed int32 endpoint objects, ordered noises with type/packet/apply_to and optional typed delay, plus Blackhole explicit response.type none/http. Member Keep/Set/Unset, object/list Keep/Use/Unset, stable row keys and exact numbers reuse the current controls; final_rules remains in the original JSON editor. Submit uses original editGroup/formsEditKey, including reciprocal invalidation after every original/new form Submit even no-op. Normal Save, same-DB/key new-process/new-browser actual control readback and saved-data Compile own persistence and consumption; no new API/backend/validator/renderer or application path. Original Blackhole missing/unknown response errors remain and are corrected explicitly through the form. PM independently passed normal embedded SPA/14 migrations/new SQLite with every authored field, 22 actual reopened controls/Compile, none/http and one original failure correction; whole-DB assertions prove reads/Submit/Compile are pure and Save changes only the target Draft. Preparation and normal polling/invalid-key isolation limits are disclosed in [independent acceptance](workers/outbound-direct-form.md#pm-独立验收与交付). Freedom Compile does not establish Core acceptance or network effects; exact lifecycle facts stay in #1905/#5.

The [SOCKS5 / HTTP form contract #1903](workers/outbound-proxy-form.md#pm-独立验收与交付) provides the direct C29-F06 consumer of current local `texts.outbounds`: explicit existing target selection, read-only identity/protocol, address/port and optional upstream username/password/user_level groups. Keep/Set/Unset uses the existing lossless controls; passwords stay hidden, strings are not trimmed, and only input representation/port/uint32 ranges are checked locally. Submit returns selected-arm differences through original editGroup, with reciprocal invalidation after every old or new form Submit including no-op. PM independently ran normal embedded SPA/14 migrations/new SQLite: all five controls on both protocols → original Save → same DB/key with a new Controller and browser profile/page → all ten actual inputs readback → Compile. Paired/empty auth and real auth failure/correction passed; Cancel/no-op/Submit/readback/Compile leave every table unchanged, Save changes only target Draft Document/version/time. Prepared identity/policy/history, normal polling, invalid SSH key/sentinel and browser environment limits are explicit in runnable material. This subset adds no API/backend/protocol/creation/deletion/Profile or proxy runtime claim; other complete outbound forms remain successors.

The [FinalMask / QUIC contract #1900](workers/inbound-finalmask-form.md#pm-独立验收与交付) provides a direct C29-F07 consumer of current local `texts.inbounds`: explicit existing VLESS/Hysteria2 selection, ordered TCP/UDP masks with string type and opaque raw JSON settings, all fourteen QUIC members and typed UDP Hop object/range rows. Keep/Use/Unset and explicit member/list operations retain untouched presence and numeric tokens; integer inputs use the original Go ranges and exact lossless values. Submit uses the original editGroup and shared invalidation keys, including reciprocal no-op Submit with every original form; Save and Compile keep their existing roles. PM independently ran the normal embedded SPA/14 migrations/new SQLite: both full forms → original Save → same DB/key with a new Controller and browser profile → every actual field readback → Compile, plus real validator failure and correction. Cancel/no-op/Submit/readback/Compile leave all DB tables unchanged; Save only changes Draft Document/version/time and preserves original fields, identity/Binding/A-B/history/applied. Prepared inputs, normal polling and the unusable SSH key/TCP sentinel limit are explicit in the runnable material. This proves the new UI/persistence/compiler path; backend/Core/Push and mask/QUIC/UDP Hop network effects are outside this delivery.

The [Sockopt form contract #1898](workers/inbound-sockopt-form.md) provides an explicit existing VLESS/Hysteria2 selector for the original sibling `inbounds[].sockopt`: all 20 fields, four Happy Eyeballs members and six string members per custom option. C29-F04 passes current `texts.inbounds` directly to the C29-F07 consumer. Object/list Keep-Use-Unset and member Keep-Set-Unset retain untouched presence and number tokens; custom entries have stable row keys and XFF uses ordered string rows. TFO has an explicit bool/JSON-number input, including negative/fraction/exponent representations; HE uint64 stays exact. No defaults or transport presets are written. HE zero normalization stays in the original renderer. Submit returns only explicit local differences; original Save, same-DB reopen and Compile retain their roles. PM independently ran the normal embedded SPA/14 migrations/new SQLite with both P0 forms, original Save, same-DB new Controller/browser/page, actual field readback and original Compile. Maximum HE uint64 and ordered custom/XFF values remain exact; Submit/Compile write no tables, Save changes only Draft, and original identity/Binding/A-B/history remain. Prepared inputs and an unusable SSH key with normal polling/TCP sentinel zero connections are disclosed in the task. This proves UI/persistence/compiler consumption; local lexical preservation is distinct from the original typed DB's zero/unknown-field/float64 decoding.

Existing `/xray` and `/nodes/:nodeId/xray` routes use the seven-field persisted
Node list. The workspace edits `inbounds`, `outbounds`, `core`, and `raw_patch`
as whole typed JSON groups; it sends only edited groups. It transports original
nested field names and values without reconstructing the carrier, including
Go-cased transport/security arms and unknown-to-editor fields. `node_clients`
is the complete read-only PM04 binding/statistics view and never enters a Patch.

`lossless-json` 4.3.0 is the sole new direct dependency. Draft responses,
editor text, and Patch serialization preserve numeric token text, including
large integers, and RawPatch `{present,value}` distinguishes omission,
`present:false`, explicit JSON null, and a supplied value. Empty newly initialized
Drafts stay visibly unconfigured; the Web adds no Core/API/Profile defaults.

Save returns a real persisted version and database timestamps; manual re-read
uses GET. Save/preview never Push, create Task/revision, update applied identity,
or write PM04/traffic policy state. Validation displays backend `valid` and
findings rather than treating `ok:true` as configuration success. Compile
retains the full twelve-field backend artifact; final `json` is rendered from
the backend object, with warnings/maps/trace available. Missing Profile and other
backend errors remain errors. Editing/saving invalidates older results; the
compile wire has no source Draft version, so the UI cannot claim an atomic
version binding across requests. `last_applied_revision` is a historical
confirmed identity and cannot establish that a new edit is applied.

The original snapshot/live rich Task UI and explicit mock provider remain;
unavailable production snapshot methods do not block the Draft workspace.
Mock/unavailable clients return structured unavailable for the four new
methods rather than fabricate a saved Draft or compiled result. The existing
Deployments link leads to a separate explicit Push of saved data.

The [frozen task](workers/draft-workspace-ui.md) defines the exact carrier/error
contract and minimum production browser evidence. Production verification uses
`build-production.sh` and the real executable's embedded SPA, same database,
PM04 identities, BuildNodeIR and Compiler; prepared Node/Draft/Client/Binding
inputs are disclosed and do not prove Bootstrap or Node application.

[PM16 #1889](workers/inbound-reality-form.md#pm-独立验收与交付) adds the existing VLESS/REALITY
nine-member editor on this same local `texts.inbounds`, verified independently
by PM. Target, ServerNames, PrivateKey and ShortIDs are server
fields. Fingerprint, ServerName, PublicKey, ShortID and SpiderX are stored fields
that do not take effect on an inbound. Keep/Set/Unset and explicit string rows
preserve untouched presence, numeric tokens and array order; PrivateKey uses a
hidden original summary and password input. Identity and Kind values are
read-only, and the existing remount/pending guards isolate stale edits. Submit
only returns local differences via editGroup; the original Save, saved-data
Compile and explicit Push own persistence and application. The #1889 delivery introduced no API, backend fields, generation, scanning or final Core JSON path. PM verified
normal embedded-SPA/SQLite Save, actual WAL-lock failure with local input and
database/Node state retained, recovery, same-database process/new-page reopen
and Compile. One original browser Push through real SSH/SFTP/CLI/UDS/Agent and
official Core accepts new ShortID B with the original Client UUID, rejects old
A and a wrong UUID, and keeps identity/Binding/A-B/history/old Bundle intact.
Save and Compile perform no implicit SSH/Apply. Prepared key/target/Node/identity and isolated service
commands are prerequisites; they do not deliver central generation, Bootstrap,
host systemd or public target reliability.

[PM16 #1880](workers/inbound-tls-form.md) adds the existing VLESS/Hysteria2
TLS editor to this same local `texts.inbounds`. Identity, protocol and both Kind
values remain read-only. Fifteen scalar/array members plus Certificates use the
original Go-cased carrier; the six certificate members use their JSON tags.
Keep/Set/Unset preserves untouched presence and number tokens; ALPN and
CurvePreferences are explicit string rows, with empty/duplicate values and order
retained. Certificates Keep/Use/Unset and Add/Remove keep entry edits attached to
stable local rows. ocspStapling is an exact uint64 using BigInt/LosslessNumber.
Collapsing or switching actions retains edits; the original local remount/pending
guards invalidate stale forms. Submit only returns local differences through
editGroup; original Save, saved-data Compile and explicit Push remain separate.
The existing inbound side-filter still excludes six stored outbound-only fields.
AllowInsecure=true may be saved and still fails the original Compiler; an explicit
false resolves it without the removed wire key. Certificate paths reference
existing Node files; ECH input is hidden and no files/keys are generated or sent.
Local lexical preservation does not claim byte-identical typed database storage.
PM independently verified the normal embedded production executable and real
SQLite: both P0 forms Save/Compile, a real filesystem WAL lock causing Save500
while retaining local/data/schema/Node state, explicit unlock recovery, and
same-DB process/new-page reopen. AllowInsecure=true produces the original typed
error with zero FrozenCompilation; the same form setting false recovers. One
original explicit browser Push through real SSH/SFTP/CLI/UDS/Agent to official
Core changes certificate A to B and TLS1.2 to1.3. Forced TLS1.2 and wrong identity
fail; a new connection with the original legal identity succeeds. Save/Compile
sends no implicit SSH/Apply. All existing forms/JSON/history/restore/Diff remain;
The REALITY nine-member form is delivered in #1889; central key generation is integrated under PM06 #1892, and explicit server ShortID generation and append under PM06 #1896 are independently verified. Expanded REALITY fields, outbound, Profile, ACME and file distribution remain separate goals.
Prepared Node/CA/certificate paths/identity and isolated system-manager commands
are disclosed in the linked task.

[PM16 #1867](workers/hysteria-inbound-form.md#pm-独立验收与交付) adds the
existing Hysteria2/Hysteria timeout and full eight-member Masquerade form on the
same local `texts.inbounds`. Stored Version stays read-only; object Keep/Use/Unset
and member Keep/Set/Unset preserve absent/null/empty/false/zero and untouched
number tokens. Content supports multiple lines; Headers retains empty keys/values.
Changing Type or collapsing groups never seeds or clears members. The form only
submits explicit local differences; original Save/Reload/Compile/explicit Push own
persistence and application. Original basic/XHTTP/XMUX/WS/gRPC/JSON/history/restore/Diff
remain. PM independently verified the normal embedded executable and real SQLite:
all fields entered through the new form, actual SQL Save failure retaining input,
same-DB process/new-page reopen and Compile, then one original explicit browser Push.
HTTP/3 changes from404 to201 with authored header/body; a new official client using
the original legal identity connects, while the wrong identity gets no tunnel.
Save/Compile sends no implicit SSH/Apply and preserves identities, Binding/A-B,
ledger/history and old Bundles. Fresh Node/TLS/identity and exact marker-rule prerequisites
and isolated service-manager commands are disclosed in the task. File/proxy inactive
members were saved/compiled for this string chain; the accepted provider mode matrix
was not rerun. Other protocol/security/outbound/Profile and file distribution remain
separate goals, with no new API or credential/TLS editor.

[PM16 #1863](workers/ws-grpc-inbound-form.md#pm-独立验收与交付) adds an explicitly
selected existing VLESS WebSocket/gRPC editor beside the basic/XHTTP editors.
All five WS and eight gRPC fields use Keep/Set/Unset on the same local
`texts.inbounds`; identity and transport kind stay read-only. WS heartbeat is
uint32; gRPC timeout/window fields remain signed int32 in the saved Draft,
with normalization only in the original renderer. Untouched presence and
numeric tokens, other groups and JSON/history/restore/Diff are retained.
The form submits locally; the original Save/Compile/explicit Push still own
persistence and application. PM independently verified the normal embedded
SPA and production SQLite: all fields authored in the actual forms, real SQL
Save failure retaining input, same-DB process/new-page reopen and Compile,
then one original explicit browser Push. Both official Core transports accept
new parameters and reject old ones after Push; a wrong WS Host is rejected.
Save/Compile sends no implicit SSH/Apply. Prepared identity/Binding/A-B and
isolated service-manager commands are disclosed in the task. Client-only
fields are stored/output on inbound; other protocol/transport/security forms,
outbound and Profile remain later goals.

[PM16 #1861](workers/xhttp-inbound-form.md#pm-独立验收与交付) adds the local consumer for an
explicitly selected existing VLESS/XHTTP inbound: all 27 fields plus the original
separate six-field XMUX. Common/advanced groups use Keep original, Set value and
Unset, preserve authored presence and number/range types, and submit only explicit
field changes to the same local text. Identity and transport kind are read-only.
JSON, the basic editor, history/restore and Diff remain available. The existing
Save/Reload/Compile/explicit Push remain the only persistence and application path.
PM independently verified the normal embedded executable and production SQLite:
the new form, real SQL Save failure retaining local input, same-DB process/new-page
reopen, Compile and original explicit Push. Actual official Core connections
change only after Push; old parameters and a wrong session key are rejected,
and configured padding and NoSSEHeader take effect. Prepared identity/Binding/A-B
and isolated service-manager commands are disclosed in the task. Client-only
fields and XMUX are stored/output, without claiming inbound client-pool behavior.

[PM06 #1859](../PM06/workers/xhttp-inbound-fields.md) extends the backend typed
XHTTP inbound carrier consumed by this existing JSON workspace. Users edit
`Transport.XHTTP` and the original separate `XMUX`, then use the same explicit
Save, Reload, Compile and Deployments Push. Optional authored values and integer
or range strings retain their presence and JSON type. PM06 independently verified the normal embedded SPA and same-DB executable/page
reopen through the existing production path. Saving changed only the Draft and
sent no implicit SSH/Apply; the original explicit Push changed actual official
Core XHTTP connections. This adds no Web API or second configuration source. Full protocol/transport forms, full outbound XHTTP and Profile sources
remain later product goals. PM06 owns the capability's independent browser and
actual Core evidence in the linked task.

The [PM17 Diff contract and independent acceptance](../PM17/workers/draft-applied-diff.md#pm独立验收与交付) adds an explicit Compare action in the same workspace. It reads saved backend Draft and referenced identities from one CompileFrozen and the original last-confirmed revision. Business and final JSON changes retain exact numbers, missing sides, null and array order; both source Node/version/time and revision ID are shown. Invalid unsaved text is preserved and excluded. No applied baseline is explicitly incomparable; missing history, wrong Node and real compiler errors remain failures. Edits/save/reload/Node switch/new request/error clear the result; pending controls and unmount isolation prevent stale display. The mock and unavailable providers return structured unavailable. This read does not initialize/save Draft, create Task/revision, change applied or prove the live Node state; Profile/history list/rollback remain separate goals.

## Tech debt (milestone scope)

- Old rich Task/history/`watchTask` and other remote stdout/stderr remain unavailable; normal TaskRecord events/safe system logs are connected under #2018, fixed apt/kernel/default streams under #2020/#2022/#2024, explicit reboot under #2026, two-mode upgrade under [#2035](../PM13/workers/system-upgrade.md) and single-command output/exit/unknown rereads under [#2041](../PM13/workers/custom-command.md). Other domains and old rich history remain separate. Node detail and the original rich Xray snapshot client reads remain unavailable.
- The bounded saved-source new Node Clone is connected under #1995; full Node copy/detail/CRUD and System optimization/templates and independent Node IPC remain product goals; explicit upgrade/dist-upgrade is connected within [#2035](../PM13/workers/system-upgrade.md), without changing distribution sources or claiming every package is current, and single noninteractive commands are connected within [#2041](../PM13/workers/custom-command.md); explicit Node reboot is connected and independently verified under #2026 above; exact selected kernel package installation is connected under #2022 and installed-kernel GRUB default read/confirmation/set is connected under #2024 above. Existing-Node four-field editing is connected and independently verified under #2001 above. Same-ID authentication invalidation is delivered under #2003; the bounded existing-credential editor/management state is connected and independently verified under #2005 above. Single unreferenced credential deletion is connected and independently verified under #2007 above, including the original reference/SQL failures and same-key new Controller/browser safe controls. Full CRUD remains a successor.
- Mock data is for explicit development, test, or demo injection only.
- Minimal styling; no design system yet.
- Most Wave 3-5 pages remain placeholders. Deployments connects saved-config Push
  and exact Task results; its original rich history provider is still unavailable.
  Full protocol forms, Client identity update/delete/partial relationship management, B quota/expiry/contributions/synchronization, Revision/Rollback and old rich history/other remote stdout-stderr remain product goals;
  the separate Xray workspace connects typed JSON editing/save/read/validation/compile and saved-to-applied comparison.

See [PM16 current](README.md),
[Nodes evidence](workers/c29-f02-nodes-page.md),
[System evidence](workers/c29-f13-system-page.md),
[Tasks evidence](workers/c29-f17-tasks-page.md),
[saved-config Push contract and evidence](workers/saved-config-push-ui.md),
[Draft workspace contract and evidence](workers/draft-workspace-ui.md),
[Client/Binding workspace contract and evidence](../PM04/workers/client-binding-workspace.md),
[Global Client list contract and evidence](../PM04/workers/client-list-workspace.md),
[Dashboard REST evidence](workers/dashboard-rest-consumer-629.md), and
[production artifact evidence](workers/web-production-artifact-656.md).

## Production executable

From `web/`, run `./build-production.sh`. It builds Web assets, stages them for
PM00 compile-time embedding, then retains the ignored `web/xpanel-controller`
executable. The executable reads no `web/dist` files at runtime. Configuration
and HTTPS/secret inputs follow the [PM00 runnable contract](../PM00/workers/controller-runnable-config-startup-contract-640.md).

Integrating PM00-2032 delivers the runnable linux/amd64 image xui-controller:2033-b43c6f15 through this unchanged producer. Two actual fixed Node22/Go1.25 builds freshly generated SPA assets and the embedded executable; the final image adds only CA and that Controller binary. PM independently verified normal LAN UI/API, original SSH control of the external Node, fixed-apt Tasks/logs, same DB/key container replacement and exact readback without replay, key/TLS failures and recovery, and direct Linux/SIGTERM. See the [deployment guide](../PM00/CONTROLLER_DEPLOYMENT.md) and [Docker task](../PM00/workers/controller-docker-deployment.md) for identities, saved artifacts, commands and LAN/public/TLS trust limits. Web production ownership and API behavior remain here.

## Central REALITY key pair consumer #1892

The [PM06 task](../PM06/workers/reality-keypair-form.md#pm-独立验收与交付) defines the newly authorized API and consumer; #1889's earlier no-generation boundary describes its historical delivery. `ApiClient.generateRealityKeyPair(signal?)` makes one same-origin bodyless `POST /api/v1/security/reality/keypair`, returning the existing Result with `private_key/public_key`; the response is no-store and the mock/unavailable clients remain unavailable. Only the current valid existing VLESS/REALITY form writes the pair into its PrivateKey/PublicKey field edits. Cancel, manual edits, target/text/pending/Node/API changes invalidate the request and isolate late responses; failures keep inputs and show safe backend code/request_id. Submit still owns the local text update, Save persists, Compile reads saved input, and the original explicit Push applies. PM independently ran the normal embedded SPA/new SQLite generation, original Save, same-DB process/new-page reopen, Compile and one original browser Push: an official Core client using this API public key and original UUID gets the VLESS marker; changing only the public key denies it. Generation/local/Save/Compile send no implicit SSH/Apply, and original identity/Binding/A-B/history remain. Targeted failure and stale-response checks passed; prior SQL500/nine-field/identity proofs are reused only at their original scope. No automatic Save/Push, ShortID generation, scan, new field or outbound/Profile is included. Exact PR and Role/resource closure remains in #1892.

## Central server ShortID append #1896

The [PM06 task](../PM06/workers/reality-shortid-form.md#pm-独立验收与交付) defines bodyless `POST /api/v1/security/reality/short-id` and `ApiClient.generateRealityShortID(signal?)`, consuming the existing server generator with the common Result/no-store response. The current VLESS/REALITY editor appends one value to its effective ShortIDs edits: original rows for Keep, current rows for Set, empty for Unset. Empty strings, duplicates, order, client ShortID and all other edits remain. The existing shared request guard cancels stale generation after manual edits or workspace invalidation; Submit, Save and Compile retain their roles. PM ran the normal embedded production SPA/new SQLite generation and cancellation, original Submit/Save, same-DB new-process/new-page reopen and Compile; only Save changes Draft. The unchanged provider/renderer/Push reuse #1889 application evidence. No Node deployment or old SQL500/TLS/nine-field/identity matrix was rerun; normal polling encounters an intentionally unusable prepared SSH key before dial, and the sentinel observes zero Node connections. Exact acceptance and lifecycle remain in the task and original Issue.
