# C01-F19 当前主线按 Client 读取绑定

- Owner：PM04；任务 [#1411](https://github.com/wcyws/xui/issues/1411)，tracking [#830](https://github.com/wcyws/xui/issues/830)，Supervisor 主线 [#1403](https://github.com/wcyws/xui/issues/1403)。
- 创建者分配基线：`2b08d816bcaca90ba1caa2e50f3836863f007b27`；PM assigned cwd `/work/xui/.worktrees/pm04-c01-f19-1411`，唯一实现分支 `codex/pm04-c01-f19-list-bindings-1411`。已集成 Supervisor 文档 `docs/core/STATUS.md@0720d2e0` / main merge `6d359085`，集成提交 `1696b74993d8e9ab02841ef756716888d4e42ccb`。
- 本文件是冻结的 Worker route。启动仍从 `docs/README.md` 唯一链进入，读取 `USER_REQUIREMENTS`、`DELIVERY`、本任务、相关 PRODUCT/ARCHITECTURE、catalog 完整 C01-F19 及直接 provider/caller；普通实现按 `REFERENCES` 和实际源码。Worker 不读、管理或等待 Zcode。

## 冻结合同与交付范围

完整 repository Function `(*storeclients.Repository).ListBindingsByClient(ctx context.Context, clientID string) ([]clients.NodeClientBinding, error)`。用 `clients` 表先确认 Client 存在，再从 `node_client_bindings` 按 `client_id` 读全部字段 `node_id/client_id/inbound_ids/enabled/created_at/updated_at`，按 `node_id ASC` 返回，包含 disabled。存在 Client 无绑定返回非 nil 空 slice；缺 Client 返回 `CodeNotFound`，错误链保留 `sql.ErrNoRows`。所有失败返回 nil slice，不返回 partial；只读，不经 `TxRunner`，不做额度/资格过滤。

生产 provider：Controller migrations `2003/2004` 的 `clients`、`node_client_bindings`；当前 `internal/controller/clients/types.go` 的 `NodeClientBinding`；`store/clients/binding.go` 的 `selectBindingClientSQL` 与 `decodeBinding`；`store/clients/list.go` 的 F18 同类读取。复用 F18 的 context/实体/不可用/查询/扫描/迭代/解码错误分类与只记录 opaque ID 的日志约定；本 Function 使用 catalog 事件 `BINDING_REPO_LIST_CLIENT`、自身 op/code、`client_id` 上下文，原 cause 可由 `errors.Is/As` 取得。不要新建事务变体、迁移或另一套 decoder。

直接计划 caller 为 C09-F03/C09-F07；`C23-F12` 只经计划 C09-F07 间接依赖。本片不接入这些 caller，也不计 C09-F07/C23-F12/资格同步完成。0 额度和缺 policy 的业务语义留给未来真实资格消费。

产品允许路径：`internal/controller/store/clients/list.go`、`internal/controller/store/clients/list_test.go`。
PM 文档允许本文件和 `docs/pm/PM04/README.md`；catalog 仅 `FUNCTION_CONTRACTS.md` 的 C01-F19 章节及 `active_function_ownership.csv` 的 function_id=C01-F19 行。Worker 文档只限本文件；其余路径只读。
不加迁移、事务变体、policy/额度/Draft行为或未授权业务删除。最小真实 SQLite/Controller migrations 验证覆盖完整字段、disabled、排序、隔离、空/缺失、重开和只读；PM 验收 exact head并完成唯一产品 PR/Issue/Worker生命周期。

Worker 的最小证明：复用 `openClientDB`、`seedBindingClient`、`seedBindingNode` 与真实 `UpsertBinding`；多节点、另一 Client 及 disabled 样本在关闭重开后断言完整 typed 字段与 `node_id ASC`，读后绑定数据不变；验证存在无绑定为非 nil 空集、缺 Client 的 NotFound/原 cause、未迁移 DB 的原 cause 与失败无 partial。定向运行 `go test -count=1 ./internal/controller/store/clients`、`git diff --check`，只在具体风险仍在时追加测试。Worker 提交允许路径内代码与任务证据，以 detached commit 交 PM 集成，不另建产品 PR/分支。

## Reference 与实现取舍

- `remnawave/panel@79a7542f5929734a67b8bfb5c381261aff0d9584` 的 `docs/learn-en/users.md`、`docs/learn-en/nodes.md` 展示中心用户、节点和入站管理；该仓库当前是文档站。为核实际源码，另读同组织 `remnawave/backend@b22970cc88481a7e278b5767721672a18f8b2ada` 的 `prisma/schema.prisma`、`src/modules/users/repositories/users.repository.ts:getUserAccessibleNodes`、`src/modules/users/users.service.ts:getUserAccessibleNodes`：服务先确认用户存在，关联查询按节点顺序返回。采用“身份存在性与关联集合区分”；拒绝其 squad/active profile/可达性过滤、PostgreSQL/队列/节点通信，因为 F19 必须保留 disabled 且只读当前 SQLite binding 表。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/database/model/model.go:ClientRecord/ClientInbound`、`internal/web/service/client_portable.go:ExportAll`、`internal/web/service/client_link.go:ListForInbound` 与 `internal/web/service/xray.go:GetXrayConfig`：中央 Client 与关联行分离，关联枚举显式排序；配置投影才按启用/限额筛选。采用“完整关联按明确 key 排序，过滤留到后续消费”；拒绝 GORM/面板字段、显示 email 身份、额度和配置投影逻辑。未复制 Reference 代码；实际 SQL、类型和错误语义以 XUI 当前 schema/F18 为准。

## 继承与保全

[固定 Reviewer 结论](https://github.com/wcyws/xui/issues/1403#issuecomment-5808879707) 已指向本片，无需重做判断。
旧 [#222](https://github.com/wcyws/xui/issues/222)/[#223](https://github.com/wcyws/xui/pull/223) 只保全：head `3ecbebe4981c7ca5d815536d05439fc7daedb6b4`，base `2d1a0007d5f33b7cb77ad48bec9be20aeae5ee5a`（旧 F18 分支）。新片创建前已保存 `/work/xui/.local/supervisor-f19-20260924/old-222.json`、`old-223.json`、`old-223.patch`；本次只读核其 metadata 仍为上述 head/base、open/unmerged，完整 patch SHA256 `ac665e0cd95116d7991e4edd7efadd05c69061358bd145ebbf12c5eca9010ac7`。继承“按 Client 枚举绑定”的意图与引用证据；原 refs/PR 不改写、不恢复、不合并、不 rebase 或关闭。
实现以当前类型/schema为准，不移植旧 opaque repository。

## Worker/PM 回执与收口

- Worker 已分配 `/work/xui/.worktrees/pm04-c01-f19-worker-1411`，detached/clean HEAD `67880f314beb8f51ad35289f2d85b1393ec247b5`，无第二实现分支。现有 App Server `0.156.1` 创建回执：正式 thread `01a0d230-6154-7322-b603-b8b2af706ecf`、非空 turn `01a0d230-8366-7291-8e79-187ff1c29574`；`thread/list` 按 cwd 查询一条且可见，`thread/read` 为 `inProgress/error=null`；实际 `turn_context` 为 `gpt-6-sol/high`、该 cwd、`danger-full-access/never`。原始回执保存在项目 `/work/xui/.local/pm04-f19-1411/worker-{created,started}.json`。
- Worker 在原 turn 已回执实际读取 `docs/pm/PM04/README.md` 与本文件 `@bde454cdf11ec160ed4b778c814259a957528401`，在干净 detached 工作树集成提交 `9954030faf4539f723531dddceaa4dbec3a37713`；PM 比对两份文档树完全一致。Worker 最终 turn `completed/error=null`，实现提交 `035c7e63257e8688e380f335025de2b6112de0c9`，工作树干净；仅修改本文件及两个允许代码文件。
- PM 将 Worker 提交 cherry-pick 到唯一产品分支 `7ab8ea9b19db65bf234b3ae43d5255f4ffa790b1`，核代码/任务文件与 Worker 提交相同。PM 在该 exact head 独立运行 `PATH=/usr/local/go/bin:$PATH /usr/local/go/bin/go test -count=1 ./internal/controller/store/clients` 与 `git diff --check origin/main...HEAD` 均通过；相对 main 的变更仅为两个允许代码文件、PM04 README/本文件和 C01-F19 catalog 章节/行。唯一产品 [PR #1413](https://github.com/wcyws/xui/pull/1413)；合并与 Issue/Worker/分支收口以 #830 最终回执为准。
- Zcode: none(本片是 Codex 主线立即依赖的生产 provider；公开 `zcode-reserve` 中无 PM04 相关 Reserve，#287 仅在 main 新增已接受 Reference manifest ID 时触发，本片未改 manifest)。

## Worker 实现与验证证据

- 文档同步：实际读取 PM04 提供的未合并提交 `bde454cdf11ec160ed4b778c814259a957528401` 中 `docs/pm/PM04/README.md` 与本文件，在干净 detached 工作树 cherry-pick 为 `9954030faf4539f723531dddceaa4dbec3a37713`；冻结合同未变。
- F19 实现：仅在 `internal/controller/store/clients/list.go` 增加 `ListBindingsByClient`。先以现有 `selectBindingClientSQL` 确认 Client，再按 `client_id` 查询六个 binding 字段并以 `node_id ASC` 排序；复用 `decodeBinding`。包含 disabled；存在无绑定返回非 nil 空集；缺 Client 为 NotFound 并保留 `sql.ErrNoRows`；失败均返回 nil，保留查询/解码原 cause。沿 F18 的 context、实体、依赖、扫描/迭代、错误上下文与 opaque ID 日志约定，不调用 TxRunner。
- `internal/controller/store/clients/list_test.go` 用真实 Controller migrations、SQLite 和现有 `UpsertBinding`，验证多节点完整 typed 字段、disabled、顺序、跨 Client 隔离、关闭重开及读后数据不变；另验证空/缺失、未迁移库 SQLite 原 cause，以及已有一条有效结果后解码失败仍无 partial。`/usr/local/go/bin/go version` 为 `go1.25.0 linux/amd64`；`/home/capi/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.0.linux-amd64/bin/go test -count=1 ./internal/controller/store/clients` 通过；`git diff --check` 通过。当前 shell 的 PATH 无 `go`，使用已安装工具链的绝对路径。
- 实际核对固定 Reference：`remnawave/panel@79a7542f` 的 `docs/learn-en/users.md`、`nodes.md`，`remnawave/backend@b22970cc` 的 schema、`users.repository.ts:getUserAccessibleNodes`、`users.service.ts:getUserAccessibleNodes`；`MHSanaei/3x-ui@2730e4d0` 的 `model.go:ClientInbound`、`client_portable.go:ExportAll`、`client_link.go:ListForInbound`、`xray.go:GetXrayConfig`。沿已冻结取舍采用身份存在性与关联集合区分、显式排序；不引入 Reference 的配置/资格过滤或技术栈。
- 本片仍只是 repository provider；计划 caller C09-F03/C09-F07 未接入，C23-F12 未消费。PM 负责 exact head 验收、唯一产品分支/PR/Issue 与领域索引收口。
