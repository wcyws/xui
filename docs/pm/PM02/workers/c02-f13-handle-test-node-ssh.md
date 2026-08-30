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
- runtime chain：HTTP → C02-F13 → C03-F06 → C05-F04 → C05-F02 → persisted Node/Auth/HostKey。

主要代码路径：`internal/controller/httpapi/nodes`、`internal/controller/httpapi/router.go`、
`internal/controller/app/controller.go`、`internal/controller/app/start_controller.go`。

允许修改的代码路径：

- `internal/controller/httpapi/nodes/**` 与对应测试；
- `internal/controller/httpapi/router.go` 与直接 `router_test.go`；
- `internal/controller/app/controller.go`、`internal/controller/app/start_controller.go` 与两者直接测试。

允许修改的文档路径：本文件、`docs/pm/PM02/README.md`。Issue/PR 与 PM tracking 由 PM 管理。

production composition：必须构造真实 Node/Credential repository、AuthResolver、HostKeyProvider、
ConnectionManager、C05-F04 Run adapter、NodeSSHTester 并注入 route；Controller shutdown 必须关闭 connection
pool。不得以 fake/mock/no-op 冒充 production。若编译需要第四处 production composition 路径，立即停止并向
PM 精确报告，不自行扩权。

需要保持的错误/日志行为：沿用 C02-F03/C02-F04 HTTP envelope/status；内部错误链保留 C03 phase/cause；
wire 只给安全 phase。不得新增 shared HTTP error seam。

Reference 文件：无；现有代码与已交付 C03-F06 是合同来源。

完成后如何证明行为：handler 成功、四类安全阶段错误映射、取消、最小稳定 writer failure；router route；
production composition 与 manager shutdown；复用现有真实 persisted SSH integration 根链；fresh focused tests/race、
`gofmt -d`、`git diff --check`、exact changed-path audit。

修改链路、调用关系与数据流闭环：成功 DTO 必须从 C03-F06 输出显式转换为 string；错误不得丢失内部 cause；
production service 必须由实际 migrated DB 与 SecretCodec 构造，并由 StartController 关闭其 manager。

GitHub PM issue / Worker issue：PM tracking `#38`；Function Issue `#998`；PR 由 PM 在本分支创建并回填。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：其他 PM00 common/task、PM03 transport实现、schema/migrations、Web、Bootstrap、C05-F06、
catalog/core/status；不添加 retry/backoff/keepalive/health/eviction/coalescing/output limit/fallback。

文档整理：本文件保存 Worker current/证据；收口时更新结果并清除 PM README 的 Active 状态。完全作废内容
删除；普通生命周期不另建 archive。

上下文规则：遵守 `docs/README.md` 唯一启动链；Worker 只读本任务文件、目标代码和关联 Issue/PR，不读
Zcode、USER_DIALOGUE、archive/source 或其他 PM 文档。

文档冲突：active catalog 仍列 `C02-F13 → C02-F02`，但本 path-only POST 不调用 decoder；本 PR 禁止改
catalog，作为 drift 交回 Supervisor/owning 文档链。其他冲突无；如出现会改变产品行为或超出路径授权的
冲突，停止并报 PM，不自行猜测。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

正式环境：Worker 必须是独立可见可恢复的 `gpt-5.6-luna/max` Session；Linux 用户 `wcyws`，保留
`HOME=/home/wcyws`、`CODEX_HOME=/home/wcyws/.codex` 与自身 auth/token，root/sudo 仅作权限。只在创建流程
分配的独立 cwd/worktree/branch 工作，完全访问，approval disabled；普通环境问题自行解决，不向用户请求批准。
