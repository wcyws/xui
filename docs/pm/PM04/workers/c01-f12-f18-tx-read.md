# C01-F12/F18 — 显式同事务读取补强

[领域入口](../README.md) · [Tracking #830](https://github.com/wcyws/xui/issues/830) · [Issue #1262](https://github.com/wcyws/xui/issues/1262) · [PR #1266](https://github.com/wcyws/xui/pull/1266)

已合并：`be7189c665ef502b381a7c47d1903c1b475f00a2`。以下保存接口与交付时验证证据；当前消费关系见领域入口。

## 接口合同

PM17 拥有一次短事务和整个输入冻结；其 Draft 纯读与下列 PM04 入口必须使用同一个显式 `*sql.Tx`。结束事务后再按真实 binding/inbound/protocol 投影并编译。

```go
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, clientID string) (clients.GlobalClient, error)
func (r *Repository) ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]clients.NodeClientBinding, error)
```

- tx 入口所有 SQL（含 node existence）使用传入 tx；不访问 r.db、不调用 r.tx、不 Begin/Commit/Rollback。tx 是此入口的读取依赖，不要求另一个 db；nil tx 用现有 unavailable 诊断，不 fallback。
- 共用原 SQL/解码/错误实现。可用包内最小 QueryRowContext/QueryContext 接口接收 *sql.DB/*sql.Tx，不对外引入框架。原 Get/List 保持输入校验顺序、依赖判定、operation/event/code/cause、UTC 时间、ORDER BY client_id ASC、缺 node NotFound、存在 node 空列表为非 nil 空 slice。
- GetTx 返回原 GlobalClient 的真实 VLESSUUID、HY2Auth、独立 XrayUserStatIdentity；ListBindingsByNodeTx 返回全部真实 binding（含 disabled），不增加资格策略，不生成或改身份。失败分别返回零 GlobalClient/nil slice；consumer 中任一读取或事务提交失败，丢弃整个冻结值。
- 不改 C09-F08 view/服务或公共类型。PM17 不复制 SQL，compiler 不读 DB；PM17 自身 Draft.GetTx 与 C10-F06 consumer 已在 [PR #1264](https://github.com/wcyws/xui/pull/1264) 交付。

## Reference 与依据

[#1249 accepted review](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308) 第4节与 `core/transactor.go` 证明：WithTx 只传 tx，不替换 repository db。Go database/sql 的 Tx.Query* 在事务绑定连接执行；不要把外层 WithTx 直接包原 Get/List 当同快照。

交付时 PM 实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/web/service/xray.go:145–239,275–368`、`setting.go:446`、`internal/database/model/model.go:181–218,343–391`。保存模板→DB inbound→ListForInbound→按协议装配是采用的职责分层；拒绝 display email 作为统计身份、资格过滤副作用、静默 healing/default/旧兼容；其逐次 DB 读取不是原子快照证明。源码可按 exact commit raw GitHub 读取。

## 实现与独立验收

实现链：`internal/controller/store/clients/repository.go` 增加包内最小 SQL 查询接口；`get.go` 增加 `Repository.GetTx` 并与原 `Get` 共用查询/解码/错误体；`list.go` 增加 `Repository.ListBindingsByNodeTx` 并与原 `ListBindingsByNode` 共用 node lookup/list/decode/错误体；`tx_read_test.go` 使用单连接真实 SQLite 的同事务未提交 node、binding、client identity，证明凭据/stat、inbound/enabled、排序与直接读取兼容，并覆盖零值/nil、NotFound/sql cause、非法解码无 partial 及已完成 tx 的 `sql.ErrTxDone`，不触及其他 ownership。

PM 交付时在固定提交 `86e397c51ccfcac1b9488d463a6109f395efc83a` 独立执行 Go1.27.1 `go test -count=1 ./internal/controller/store/clients ./internal/controller/clients`：PASS（0.233s / 0.049s），`git diff --check` PASS；日志 `/tmp/xui-pm04-tx-evidence/pm-tests.log`。完整查看产品 diff、原 SQL/解码/诊断调用链，确认 tx 入口不读 DB/自开事务，所有读取共享传入 tx，list rows 关闭后可继续 Get。真实单连接未提交 node/binding/credential/stat、完成 tx 的 sql.ErrTxDone、NotFound/cause/失败零值与无 partial 均通过；既有直接读取与 C09-F08 包回归通过。验收及 Worker final 的 store/clients tree 均为 `d686215dd216f01086087edd3000c5d536dbb9da`，PM 后续只集成文档。

持久验收：[PR #1266 PM 验收](https://github.com/wcyws/xui/pull/1266#issuecomment-5654167666)。原 Get/List/C09-F08 语义保持，没有新 Function 或技术债。生产消费与调用示例见 [领域入口](../README.md#pm17-生产消费)。

旧 Draft stack 的独有提交与保全来源由 [PM17 F21 task](../../PM17/workers/c01-f21-persistent-draft.md#旧-stack-保全) 保存；本事务读取交付不接管或处置该 stack。
