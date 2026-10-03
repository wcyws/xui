# C02-F13 — HandleTestNodeSSH and production hookup

任务：实现 `C02-F13 HandleTestNodeSSH(w,r)` 与不可分离的 production route/composition 接入。

目标：让真实用户可通过 `POST /api/v1/nodes/{id}/test-ssh` 调用已交付的 C03-F06，贯通 persisted
Node → Credential → HostKey → authenticated SSH → `true` / `uname` / `cat /etc/os-release`。

包含的 Function IDs：`C02-F13`；直接消费已交付的 `C03-F06` 与 `C02-F03`。

输入/输出与调用接口：

- 输入是 path 中 exact non-empty opaque `id`，不得 trim/normalize；path-only POST 无业务 body，不调用 C02-F02。
- 成功必须使用统一 API envelope，`data` 是安全 typed DTO：`dns`、`connect`、`auth`、`command` 四个
  boolean，以及 UTF-8 JSON string `uname`、`os_release`。不得直接暴露 `[]byte` 造成 Base64。
- 已知 C03-F06 阶段失败在内部保留完整 phase/cause 链；wire 只暴露 `dns`、`connect`、`auth`、
  `command` 之一和既有 HTTP error 语义。不得泄露 credential、command、stderr 或底层 cause。
- runtime chain：HTTP → C02-F13 → C03-F06 → C05-F03 invalidate → C05-F04 → C05-F02 → persisted Node/Auth/HostKey。每次显式测试建立 fresh 握手。
- #1817 先以 `errors.As` 识别 `SSHTrustRequired`，返回 common-shape HTTP409 的安全 trust challenge；其他原阶段映射保持。确认是独立 `NewConfirmHostKeyHandler`，精确 wire 见 [API目录](../../../catalog/API_COMMANDS.md#网页-node-添加与-ssh-信任确认)，不改 common mapper。

主要代码路径：`internal/controller/httpapi/nodes`、`internal/controller/httpapi/router.go`、
`internal/controller/app/controller.go`、`internal/controller/app/start_controller.go`。

允许修改的代码路径：

- `internal/controller/httpapi/nodes/**` 与对应测试；
- `internal/controller/httpapi/router.go` 与直接 `router_test.go`；
- `internal/controller/app/controller.go`、`internal/controller/app/start_controller.go` 与两者直接测试。
- 额外授权 A 的唯一新增路径：`internal/controller/sshtransport/manager_test.go`；必须保持
  `package sshtransport`，仅移除其对 app 的测试依赖并直接建立测试 SQLite。

允许修改的文档路径：本文件、`docs/pm/PM02/README.md`。Issue/PR 与 PM tracking 由 PM 管理。

production composition：必须构造真实 Node/Credential repository、AuthResolver、HostKeyProvider、
ConnectionManager、C05-F04 Run adapter、NodeSSHTester 并注入 route；Controller shutdown 必须关闭 connection
pool。不得以 fake/mock/no-op 冒充 production。若编译需要第四处 production composition 路径，立即停止并向
PM 精确报告，不自行扩权。

需要保持的错误/日志行为：沿用 C02-F03/C02-F04 HTTP envelope/status；内部错误链保留 C03 phase/cause；
wire 只给安全 phase。不得新增 shared HTTP error seam。

合同来源为现有代码与已交付 C03-F06。实现细节按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合冻结合同择优并记录来源；已有代码或合同不构成免读依据。

完成后如何证明行为：handler 成功、四类安全阶段错误映射、取消、最小稳定 writer failure；router route；
production composition 与 manager shutdown；复用现有真实 persisted SSH integration 根链；fresh focused tests/race、
`gofmt -d`、`git diff --check`、exact changed-path audit。

修改链路、调用关系与数据流闭环：成功 DTO 必须从 C03-F06 输出显式转换为 string；错误不得丢失内部 cause；
production service 必须由实际 migrated DB 与 SecretCodec 构造，并由 StartController 关闭其 manager。

GitHub PM issue / Worker issue：PM tracking `#38`；Function Issue `#998`；PR [#999](https://github.com/wcyws/xui/pull/999) 已合并为 `083d67cdc17133e96d184a5afa1d7935732a23cf`。

明确允许但尚未完成的技术债及退出条件：无。

## Worker result / validation

实现与授权 A 修复已完成，代码提交如下：`499042a`（HandlerTestNodeSSH 与安全 DTO/wire 映射）、`4975c33`（production route）、`4e32d56`（真实 repository/AuthResolver/HostKeyProvider/ConnectionManager/Run adapter/NodeSSHTester composition 与 StartController pool shutdown）、`3c0df0b`（真实 persisted SSH → HTTP integration proof）、`dc13d3a`（保持 `package sshtransport`，仅移除 `manager_test.go` 对 app 的测试依赖，改用现有 `modernc.org/sqlite` 与测试 pragma/schema）。

调用链已闭合：`HTTP POST /api/v1/nodes/{id}/test-ssh` → `C02-F13` → `C03-F06` → production `C05-F04 Run` adapter → `ConnectionManager` → persisted Node/Credential/Auth/HostKey。path ID 原样传递，path-only POST 不调用 decoder；成功 wire 为统一 envelope、四阶段 bool 与 `uname`/`os_release` JSON string；已知 C03 阶段失败保留原 phase/cause 链，wire 仅暴露白名单 phase 与既有 `UNAVAILABLE` 语义；StartController 返回后关闭 connection manager。

原 `go test ./...` cycle 已按授权 A 解除：`manager_test.go` 仍保持 `package sshtransport`，`openManagerDatabase` 直接使用现有 `modernc.org/sqlite` 建立测试 SQLite，配置 busy timeout、foreign keys、WAL pragma，并创建原有三表 schema；全部 manager lifecycle/concurrency/真实 SSH/persistence 断言保留。此前列出的 PM03 测试包边界与第四 production cmd 两条路径均未采用。

fresh 已通过：`go test ./internal/controller/sshtransport`；`go test -race ./internal/controller/sshtransport`；`go test -race ./internal/controller/httpapi/nodes ./internal/controller/httpapi ./internal/controller/app`；`go test -race ./internal/controller/httpapi/nodes -run '^TestHandleTestNodeSSHRealProductionPersistedChain$' -count=1`；`go build ./...`；`go test ./...`；真实 persisted SSH integration（host-key 持久化、一次 authenticated pooled handshake、`true`/`uname`/`cat /etc/os-release` 三次执行）；`gofmt -d`、`git diff --check`、exact allowlist audit。production composition、wire contract 与 StartController shutdown ownership 未变。

不在本任务处理：其他 PM00 common/task、PM03 transport实现、schema/migrations、Web、Bootstrap、C05-F06、
catalog/core/status；不添加 retry/backoff/keepalive/health/eviction/coalescing/output limit/fallback。

文档整理：本文件保存 Worker current/证据；收口时更新结果并清除 PM README 的 Active 状态。完全作废内容
删除；普通生命周期不另建 archive。

上下文规则：按 [docs/README 唯一启动链](../../../README.md#唯一启动链)读取用户要求和索引，再进入 [PM 路由](../../../routes/PM_INDEX.md)、本任务及直接 provider/consumer；历史按相关性展开。

当前 catalog 已移除 `C02-F13 → C02-F02` 假边，与 path-only POST 一致。真实链的变化 key 自动替换已由 #1817 改为[显式确认](c05-f02-host-key-provider.md)，替换能力仍保留在同源CAS确认入口；本文件旧交付证据不替代 [Node 添加与信任确认任务](node-onboarding.md) 的新链验收。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

模型、权限、实际 assigned cwd、当前用户自有配置认证与 fresh Git/GitHub 核验统一按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)和 [GITHUB](../../../core/GITHUB.md)执行，不从旧任务复制账号、目录或启动 gate。
