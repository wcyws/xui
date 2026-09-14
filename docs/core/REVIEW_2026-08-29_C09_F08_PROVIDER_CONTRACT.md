# C09-F08 Node Client provider contract Review

- 日期：2026-08-29
- Fresh baseline：`origin/main@4665242bc73f065f928189a7d0e41e99ebf14ce0`

## 结论

C09-F08 **不能**只依赖已冻结的 C01-F18 直接实现。C01-F18 正确地只返回
`[]NodeClientBinding{NodeID, ClientID, InboundIDs, Enabled, CreatedAt, UpdatedAt}`，其中没有且不应加入
`xray_user_stat_identity`。该 identity 属于 `GlobalClient`，与 display name/email、VLESS UUID 和 HY2 auth
独立持久化。

active catalog 已存在唯一精确的 Global Client 按 ID read Function：C01-F12
`ClientRepo.Get(ctx, clientID) (GlobalClient, error)`。不得新增 Function，也不得用 C01-F15 全量 List、直接 SQL
join、C09-F11 service 绕行或扩张 C01-F18 output。最小产品链是：

```text
C01-F12 ClientRepo.Get
  → C09-F08 ListNodeClients
  → C23-F09 BuildTrafficPolicyBundle
```

## C09-F08 frozen provider/DTO contract

精确 direct callees 与 active call edges：

- `C09-F08 → C01-F18`：一次读取该 node 的 typed bindings；
- `C09-F08 → C01-F12`：对 C01-F18 返回的每个 binding，按既有 `client_id ASC` 顺序各读取一次
  `GlobalClient`。

最小 consumer-owned repository seam：

```go
type NodeClientRepository interface {
	ListBindingsByNode(context.Context, string) ([]NodeClientBinding, error)
	Get(context.Context, string) (GlobalClient, error)
}
```

最小 canonical view：

```go
type NodeClientView struct {
	ClientID             string
	Binding              NodeClientBinding
	XrayUserStatIdentity string
}
```

`NodeClientView` 不携带 display name/email 或 VLESS/HY2 credential。`ClientID` 取 binding 的 stable
`ClientID`；`XrayUserStatIdentity` 取同一 ID 的 `GlobalClient.XrayUserStatIdentity`，二者显式成对，不靠相等、
前缀裁剪或任何 display/credential 反查。

调用顺序固定为：先恰一次 C01-F18；若成功且非空，再串行按返回顺序调用 C01-F12；全部成功后才返回完整、
non-nil view slice。不并行、不 retry、不 cache、不返回 partial view。

## Missing、empty 与 error

- node missing：原样保留 C01-F18 structured not-found code/cause；不调用 C01-F12，返回 nil view/error。
- existing node + zero bindings：成功返回 non-nil empty `[]NodeClientView`；不调用 C01-F12。
- bound GlobalClient missing：C01-F12 not-found 使整个 C09-F08 失败；不返回 partial view，并停止后续 Get。
- 任一 provider/context/repository error：保留原 provider code/cause，只增加 C09-F08 的 phase、node ID，并在
  client Get 阶段增加 stable client ID；不把 display/credential/identity 写入错误或日志。

数据库的 binding FK、复合主键和 GlobalClient stat identity unique 约束已保证正常持久化路径的一致性；
C09-F08 不再增加重复校验、fallback 或另一套 identity 规则。

## 最小验证

1. typed unit fake：证明 C01-F18 恰一次且先调用、C01-F12 按 binding 顺序各一次，输出只含 exact
   `ClientID + Binding + XrayUserStatIdentity`，display/credentials 不进入 view/counter key；
2. missing node/list error：零 Get，保留 not-found 或 provider error；
3. existing empty node：non-nil empty success，零 Get；
4. 第二个 Get missing/error：立即停止、nil view、无 partial result，保留 provider cause；
5. 一个 repository-shaped integration：migration 2003/2004 + real C01-F12/C01-F18，在 close/reopen 后返回
   exact pairing 和 deterministic order。

不增加全量矩阵、并发、cache、retry、HTTP、compiler、C23-F09 或 N05-F01 测试。

## 跨 PM 边界

- PM10/C23-F09 只消费 `[]NodeClientView` 生成 `ClientTrafficIdentity{client_id, xray_user_stat_identity}`；不读取 PM04 DB、display/credential 或猜 identity，并消费独立的 compiler-applied inbound/outbound/user identity/tag provider。
- N05-F01 只消费 node-local N03-F24 policy，不直接依赖 PM04。

## Fresh evidence

- C01-F18 产品 PR #840 的 merge 为 `4665242bc73f065f928189a7d0e41e99ebf14ce0`；该基线 focused clients/migration/app tests 通过。
- `GlobalClient` 独立持有 stable ID、display、credentials 与 `XrayUserStatIdentity`；C01-F12 为 `client_id → GlobalClient` repository Function。
