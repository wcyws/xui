# Draft GET production composition — C00-F04 / C02-F01

[Issue #1295](https://github.com/wcyws/xui/issues/1295) · [tracking #17](https://github.com/wcyws/xui/issues/17). Unique branch `codex/pm00-draft-get-composition-1295`, target main. Provider #1294 merged `0bf5da92abde01ef9cb5a5a1465e6dd8aae5e685`; Supervisor explicitly released implementation. Existing Function enhancement, no count increase.

## Startup, ownership and scope

Start only at actual assigned cwd `docs/README.md` unique chain: USER_REQUIREMENTS → USER_DIALOGUE index → archive/README index → this Worker route/task, then PM00 README/current, related PRODUCT/ARCHITECTURE/catalog and DELIVERY/GITHUB. Use the app-assigned worktree, never create an alternative or switch another Role/shared directory. Verify current user-owned HOME/CODEX_HOME/config/auth ownership, sudo ability, actual Terra/max/danger-full-access/never and GitHub identity without secrets. Terra max explicitly authorized because current-user Luna 403 is already established; do not retry Luna.

PM00 `01a09ebd-9efb-7891-9917-2747d2c4b790` owns Issue/branch/PR, README/catalog/tracking, independent acceptance, merge and Worker lifecycle. Worker works detached at PM freeze commit, commits only allowed paths, reports exact SHA; no branch creation/push/PR/merge. Ordinary implementation choices follow actual Reference/source first; critical product choices, scope conflicts and unauthorized business deletion use Worker → PM00 → Supervisor `01a09e94-c565-7d73-9579-3846fe7f9e8c`.

Worker code only:
- `internal/controller/app/controller.go`
- `internal/controller/app/draft_get_test.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`

Worker docs only this task. PM additionally owns `docs/pm/PM00/README.md`, C00-F04/C02-F01 exact sections/rows in FUNCTION_CONTRACTS.md/active_function_ownership.csv, and API_COMMANDS.md only F17 actual consumption status. Do not change domain/store/common/handler/migrations/go.mod/Profile/defaults/permissions/qualification, DTO, topology or business deletion. Keep PATCH/compile and existing entrypoints.

Replace stale current at milestones; retain useful interfaces and verification. Completed status is not grounds for moving useful evidence to history. Give PM precise index/history or cross-owner gaps; do not edit other docs. Relevant history only PM00 draft-patch-composition/draft-compile-composition and PM17 c10-f01-get-or-create-draft when needed. Never expand Supervisor handoff history. Preserve shared /work/xui HEAD/index/dirty, c002 original ref/archive, PM17 preservation and old 197/201 bases and 209→211→213→215. Worker does not read/manage/wait for Zcode.

## Frozen implementation and verification

Reuse existing `transactor`, `draftRepository`, `clientRepository` in BuildController. Construct `domaindrafts.NewGetService(draftRepository, domainclients.NewNodeClientListReader(clientRepository))`; inject `Services.DraftReader` typed as existing `httpdrafts.DraftReader`; register `GET /api/v1/nodes/{id}/draft` using `httpdrafts.NewGetHandler`. Update actual route count and comments.

Provider interface: `GetOrCreateDraft(context.Context,string)(domaindrafts.DraftView,error)`, `NewGetHandler(DraftReader)*GetHandler`, ServeHTTP/HandleGetDraft. Original context/path ID once; no request body decoding. Common result/error envelope, data DraftView (`draft`/`node_clients`), causes retained. F21 creates missing Draft version1 unconfigured; existing Document/version/timestamps unchanged. F08 reads independent binding identity view; its failure returns error/zero view but committed initialization stays. No cross-read atomic snapshot, Save/compile/Push, new defaults or DTO.

Use minimal real BuildController→BuildRouter→HTTP→F01→production migration/SQLite/F08 proof: new node empty state; existing complete Draft unchanged including Document/version/timestamps; real persisted client/binding view; representative missing-node/F08 error with persistent initialization boundary and reopen. Reuse existing test helpers; no duplicated provider matrix or Core/compile/deployment revalidation. Existing entrypoint checks retained. Focused command: `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`; gofmt/diff-check and exact paths.

Reference: re-read suitable source from existing `/tmp/xui-pm06-c17-f07/3x-ui` at `2730e4d071ae7d05225d44930463fccfa89b630e`, `internal/web/controller/xray_setting.go` getXraySetting/initRouter and `internal/web/service/setting.go:446` GetXrayConfigTemplate (`xray_setting.go` only calls it). Adopt real handler→service→persistence boundary; do not adopt healing/default/restart/global DB. No new Reference ID. PM uses Zcode protocol: none(composition prohibited; #287 new Reference ID condition untriggered).

## Current

Worker composed the existing `NewGetService(draftRepository, NewNodeClientListReader(clientRepository))` into `Services.DraftReader`, then registered `NewGetHandler` at `GET /api/v1/nodes/{id}/draft`; route count is now 19. No provider, handler, DTO, migration, Core/compile, PATCH, or default behavior changed.

The new production-composition proof uses the existing migrated SQLite Controller: an existing Node returns a version-one explicit empty Draft and empty client view; a separately persisted complete Draft retains its Document/version/timestamps and returns the real Client/Binding identity view; a missing Node returns F08's `404 NOT_FOUND` after F21 initialization, and that initialized Draft remains after SQLite reopen. The router test proves the original request context and path ID reach the reader once. Passed `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/app ./internal/controller/httpapi -run 'TestBuildController|TestBuildRouter'`, gofmt, and `git diff --check`.

Reference correction above was verified at the pinned 3x-ui commit. The Worker will return the exact detached commit to PM00; PM00 alone manages branch `codex/pm00-draft-get-composition-1295`, PR #1296, acceptance, merge, and catalog/README/tracking updates. No workaround or authorized incomplete debt.
