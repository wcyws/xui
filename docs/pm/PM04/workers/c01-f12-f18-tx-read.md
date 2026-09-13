# C01-F12/F18：显式同事务读取补强

PM04 [tracking #830](https://github.com/wcyws/xui/issues/830) / [Issue #1262](https://github.com/wcyws/xui/issues/1262)。唯一分支 `codex/pm04-c01-f12-f18-tx-read-1262`，基线 `08b73a365fc846e59e9c2898d0acc3a4c9c12326`。这是既有两个读操作的不可分事务读取补强，不新增 Function，不重做 Get/List/C09-F08。

## 冻结合同

PM17 拥有一次短事务和整个输入冻结；其 Draft 纯读与下列 PM04 入口必须使用同一个显式 `*sql.Tx`。结束事务后再按真实 binding/inbound/protocol 投影并编译。

```go
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, clientID string) (clients.GlobalClient, error)
func (r *Repository) ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]clients.NodeClientBinding, error)
```

- tx 入口所有 SQL（含 node existence）使用传入 tx；不访问 r.db、不调用 r.tx、不 Begin/Commit/Rollback。tx 是此入口的读取依赖，不要求另一个 db；nil tx 用现有 unavailable 诊断，不 fallback。
- 共用原 SQL/解码/错误实现。可用包内最小 QueryRowContext/QueryContext 接口接收 *sql.DB/*sql.Tx，不对外引入框架。原 Get/List 保持输入校验顺序、依赖判定、operation/event/code/cause、UTC 时间、ORDER BY client_id ASC、缺 node NotFound、存在 node 空列表为非 nil 空 slice。
- GetTx 返回原 GlobalClient 的真实 VLESSUUID、HY2Auth、独立 XrayUserStatIdentity；ListBindingsByNodeTx 返回全部真实 binding（含 disabled），不增加资格策略，不生成或改身份。失败分别返回零 GlobalClient/nil slice；consumer 中任一读取或事务提交失败，丢弃整个冻结值。
- 不改 C09-F08 view/服务或公共类型。PM17 不复制 SQL，compiler 不读 DB；PM17 自身纯读入口和 C10-F06 consumer 尚未交付。

## 范围及证明

Worker 允许：`internal/controller/store/clients/` 本片必需文件/最小测试、本任务文档。PM 另维护 README/catalog；Worker 不修改这些文件。禁止 schema/migration/app/router、clients 服务/types、PM17/05/06、其他目录。不得删除业务 fallback/兼容/备用流程；若确需删除先报 PM 说明作用/原因/影响。

保留现有逻辑，仅抽取共用读取体及增加 tx 入口。最小真实 SQLite 测试：单连接、传入事务内未提交的 node/binding/client identity 数据，证明 node lookup/list/get 真用 tx；读出 credential/stat 和 inbound/enabled 原值。事务后既有 Get/List/C09-F08 直接读链仍兼容；检查失败零值/无 partial 与 NotFound/sql cause（含完成的 tx）。运行 `go test -count=1 ./internal/controller/store/clients ./internal/controller/clients` 与 `git diff --check`，不全仓、不重验 compiler、不扩矩阵。

## Reference 与已接受依据

完整展开 [#1249 accepted review](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308) 第4节；读 `core/transactor.go`：WithTx 只传 tx，不替换 repository db。Go database/sql 的 Tx.Query* 在事务绑定连接执行（本机 Go 源码可读）；不要把外层 WithTx 直接包原 Get/List 当同快照。

PM 实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/web/service/xray.go:145–239,275–368`、`setting.go:446`、`internal/database/model/model.go:181–218,343–391`。保存模板→DB inbound→ListForInbound→按协议装配是采用的职责分层；拒绝 display email 作为统计身份、资格过滤副作用、静默 healing/default/旧兼容；其逐次 DB 读取不是原子快照证明。源码可按 exact commit raw GitHub 读取，不切共享 reference checkout。

## 启动、历史与文档责任

从实际 assigned cwd 的 `docs/README.md` 走唯一启动链：USER_REQUIREMENTS→USER_DIALOGUE 索引→archive/README 索引→本 Worker task→PM04 README/相关代码和 Issue。读 DELIVERY/GITHUB 的 Worker 规则，不读/管理/等待 Zcode。核验真实 Luna/max/full-access/never、自有当前用户 HOME/CODEX_HOME/config/auth ownership、sudo、GitHub、cwd/baseline；只回传非密钥证据。启动证据已由 PM 核验，恢复仅核对本任务持久证据，不重复创建 Worker。

必展开 #1249 读取/ownership、`SUPERVISOR_HANDOFF_2026-09-13_DRAFT_STORE.md` 后继/保全段。#842/#843、#838/#840 是已交付 Get/List；#198/#199（独有 f2d83ab3）、#220/#221（独有 2d1a0007）是历史 Zcode stack，保留原 base/head，不恢复/清理。共享 /work/xui HEAD06ccb0e3 dirty/index、全部历任资源、/tmp/xui-pm17-f21-preservation、refs/pm17-preserve/pr-*、旧 #197/#201 base 与后四级独有提交、原 c002 ref/完整归档均保全。

阶段性整理本任务 current/实现链路/运行证据，失效内容直接替换；保留有效合同/原文/证据。无需新增历史文件；README→本 task→Issue/唯一PR 为索引。跨 ownership 文档缺口报 PM 精确位置。冲突沿 Worker→PM04→Supervisor，不向用户转交普通实现选择。无授权 workaround/技术债。

## 交付与独立验收

PM `01a09b44-778a-7503-bf51-40389e879b34` 已完成 Worker 启动验收并授权实现；PM assigned cwd 为 `/home/capi/.codex/worktrees/ad75/xui`，Worker 正式 thread 为 `01a09b4a-903e-7341-b668-d524b32800bb`。

Worker 启动核验：assigned cwd `/home/capi/.codex/worktrees/8f8a/xui`，唯一分支 `codex/pm04-c01-f12-f18-tx-read-1262`，冻结 task 提交为 `f7775e68002f95ab6f6707fecd99f8d38907063b`，实现提交为 `86e397c51ccfcac1b9488d463a6109f395efc83a`；模型 `gpt-5.6-luna` / `max`，`danger-full-access` / `never`。当前用户 `capi` UID 1002，自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、config/auth ownership、sudo 与 GitHub `wcyws` 均已核验；不记录认证内容。

实现链：`internal/controller/store/clients/repository.go` 增加包内最小 SQL 查询接口；`get.go` 增加 `Repository.GetTx` 并与原 `Get` 共用查询/解码/错误体；`list.go` 增加 `Repository.ListBindingsByNodeTx` 并与原 `ListBindingsByNode` 共用 node lookup/list/decode/错误体；`tx_read_test.go` 使用单连接真实 SQLite 的同事务未提交 node、binding、client identity，证明凭据/stat、inbound/enabled、排序与直接读取兼容，并覆盖零值/nil、NotFound/sql cause、非法解码无 partial 及已完成 tx 的 `sql.ErrTxDone`，不触及其他 ownership。

唯一 PR [#1266](https://github.com/wcyws/xui/pull/1266)，Issue #1262，tracking #830；Worker 产品固定提交 `86e397c51ccfcac1b9488d463a6109f395efc83a`，交付文档 head `ba7d607088abc3d6ad9fd338344336c42dc4eaee`。后者仅 task 文档差异。合并/正式 Worker 归档及本次分支/临时树回收终态见 tracking；无新 Function、无 workaround/技术债。

PM 在自身 assigned ad75/xui 的产品固定提交独立执行 Go1.27.1 `go test -count=1 ./internal/controller/store/clients ./internal/controller/clients`：PASS（0.233s / 0.049s），`git diff --check` PASS；日志 `/tmp/xui-pm04-tx-evidence/pm-tests.log`。完整查看产品 diff、原 SQL/解码/诊断调用链，确认 tx 入口不读 DB/自开事务，所有读取共享传入 tx，list rows 关闭后可继续 Get。真实单连接未提交 node/binding/credential/stat、完成 tx 的 sql.ErrTxDone、NotFound/cause/失败零值与无 partial 均通过；既有直接读取与 C09-F08 包回归通过。验收及 Worker final 的 store/clients tree 均为 `d686215dd216f01086087edd3000c5d536dbb9da`，PM 后续只集成文档。

PM README 给出精确签名与完整失败丢弃的同事务短示例。PM17 [#1263 / PR #1264](https://github.com/wcyws/xui/pull/1264) 已冻结后继 consumer；PM04 只提供读取，PM17 自有 Draft 纯读、冻结与结束后投影仍待实现。catalog 仅同步 F12/F18 与 F06 待消费关系，既有 Reference ID/pin/ownership 不变；跨领域 README/ARCHITECTURE/STATUS 的后继文字已交对应 owner 更新。

Zcode: none(本片为 Codex 必需 provider/凭据/事务一致性，不可投递；仅补既有 Reference ID 证据，#287 新 ID 触发条件不成立)。Worker 未读取/管理/等待 Zcode。
