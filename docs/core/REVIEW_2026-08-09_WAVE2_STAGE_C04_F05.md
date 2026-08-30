# Wave 2 下一切片复核：C04-F05 MaskCredential（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer 输出摘要

- 检查范围：`main@90101cfc32d69b94c78357ba02bacf729c1f6e33` 的真实 root/Linux 干净 worktree、canonical Reviewer 路由与 delivery skill、完整用户要求、PRODUCT/ARCHITECTURE/DELIVERY/REFERENCES/STATUS、最新 C04-F04 Stage 与 PM02 交接、active catalog、原始 v2.0 合同以及真实 Go/HTTP common 代码。
- 结论：唯一选择 PM02 `C04-F05 MaskCredential`。现有 `SSHCredential` 已携带完成投影所需字段；一个 Worker 可以交付严格三字段、无 secret 的 `CredentialView`，并用真实 PM00 HTTP common serializer证明跨 PM 可消费，不需要新的 repository、schema、DB lifecycle 或未登记 call edge。
- PM/Wave 建议：只启动一条 PM02 / 一个 C04-F05 Worker 链；不并行启动 C04-F08、Credential repository Update/List/Delete、Node repository、SSH transport、Controller entrypoint、Compiler 或 Slot/Apply。完成后默认由 Supervisor/PM 依据新 main 重评下一 Function。
- 接口或路径决定：PM02 唯一拥有 `CredentialView` 和 `MaskCredential`；view 精确只有 `name`、`type`、`updated_at`，**不含 ID**，也不得含 username、ciphertext/secret、createdAt。C04-F08 未来返回该类型，credential HTTP handler未来将它交给 PM00 `httpapi/common.WriteAPIResult`；本切片不实现任一未来 caller。
- Reference 动作：无。原始产品合同、actual C02-F73 contract、当前 persistence entity与真实 HTTP serializer已经足以冻结边界；外部面板不能覆盖 XUI 明确的最小展示合同。
- 真实阻塞：C04-F05 自身无启动 blocker；C04-F08、C02-F73及路由尚未实现。若后续列表或 mutation UI 证明 response 必须携带 ID，需要新的跨 PM/API contract 纠偏，不得由本 Worker扩字段。
- 下一步：Supervisor 在本文合并后创建独立 PM02 Session，由 PM02 创建一个 C04-F05 Worker；本 Reviewer 只提交文档 PR 后退出。

本次调用 Reviewer 的唯一理由是 **PM02 `CredentialView` 将跨到 PM00 shared HTTP adapter，且 ID 是否属于 API whitelist 在既有合同中存在真实歧义**。合并本文只发布这一个 durable cross-PM/API contract；它不建立逐 Function Reviewer gate，也不要求后续普通 PM 任务取得 Reviewer 批准。本文合并后，由 Supervisor 结合 advisory candidate 与已发布合同选择并启动 PM02；日常实现、Worker review及领域内后续排序仍由 PM负责。

## 结论与实际依赖

从指定基线 `90101cfc32d69b94c78357ba02bacf729c1f6e33` 唯一启动 **PM02 `C04-F05 MaskCredential`**。

这不是按编号续排。真实代码现已提供：

```text
SSHCredential{ID, Name, Kind, Username, EncryptedSecret, CreatedAt, UpdatedAt}
  -> C04-F05 MaskCredential
  -> CredentialView{Name, Type, UpdatedAt}
  -> C04-F08 GetCredential (future direct caller)
  -> C02-F73 credential handler (future product caller)
  -> PM00 httpapi/common.WriteAPIResult (existing shared HTTP serializer)
```

- `internal/controller/credentials/types.go` 已有完整 persistence entity；C01-F57 Create 与 C01-F58 Get 已保证合法 kind、opaque ciphertext、UTC timestamps及 bytes isolation。
- C04-F05 没有 direct callee；active catalog 唯一 direct caller 是 C04-F08。实现纯投影不会新增 Function、point 或 active call edge。
- `internal/controller/httpapi/common.WriteAPIResult` 已能把任意 typed data 包进统一 JSON envelope；因此本切片能证明 PM02 DTO 可被 PM00 shared adapter消费，但不能声称尚缺的 C04-F08/C02-F73、router或真实 Controller process已完成。
- 既有总量保持 **541 unique Functions / 1598 points / 645 unique active edges**。

Fresh verification（草稿首轮 fixed head）：

- `python3 docs/source/planning_v2.0/tools/audit_spec.py`：**22/22 checks passed**。
- 在 `docs/source/planning_v2.0` 执行 `sha256sum -c ../../catalog/source_planning_v2.0.sha256`：**23/23 entries OK**。
- 解析 active catalogs：ownership **541 rows / 541 unique IDs / 1598 points / 0 missing PM**；calls **645 rows / 645 unique edges / 0 missing endpoint**。
- `go vet ./...` 与 `go test -count=1 ./...`：全仓通过。
- `git diff --check`：通过；`git diff --name-status 90101cfc32d69b94c78357ba02bacf729c1f6e33...HEAD` 仅包含新增本文与修改 `docs/core/STATUS.md`，无产品代码、catalog或 PM 日常状态变更。

## 候选比较

| 候选 | 当前真实 provider / 缺口 | 单 Worker价值与风险 | 裁决 |
|---|---|---|---|
| PM02 `C04-F05 MaskCredential` | `SSHCredential` 与 PM00 common response serializer均已存在 | 可冻结唯一无 secret 的跨 PM response DTO，直接解除 C04-F08 的唯一缺失 callee；无 DB/SSH/process side effect | **唯一选择** |
| PM02 `C04-F08 GetCredential` | C01-F58 已有；仍直接依赖 C04-F05 | 同 Worker吞并 F05会越过一个独立 Function；自行内联 masking会复制合同并绕过登记边 | 阻塞于 F05 |
| PM02 `C04-F01 CreateCredential` | Encode/Create 已有 | input DTO、ID生成与 catalog `SSHCredential`/HTTP `SSHCredentialView` 输出差异仍未冻结；直接实现会冒险泄漏 entity或新增未登记 mask edge | 暂缓 |
| PM02 `C01-F59 Update` | entity/schema/Tx/Get/Create 已有 | repository本身可做，但上层 C04-F02 要求通知 SSH pool；当前 pool invalidation seam与 lifecycle尚不存在，repository leaf暂不如 response seam靠近用户可见链 | 不选 |
| PM02 `C01-F60 List` | entity/schema/Get/Create 已有 | 排序/空集语义可由 PM冻结，但 C04-F09 catalog没有登记 F05 masking edge，直接向上衔接会产生脱敏合同歧义 | 暂缓 |
| PM02 `C01-F61 Delete` | entity/schema/Tx 已有 | nodes表、credential FK、SQLite FK enforcement与 referenced delete policy均未落地；不能用当前孤立表伪证 `CREDENTIAL_IN_USE` | 阻塞 |
| PM02 Node repo `C01-F06..F10` | Controller DB/migration core已有 | Node entity、endpoint、nodes schema、credential FK/delete policy仍未冻结；不能把 entity+migration+repo伪装成一个 Function | 暂缓 |
| PM03 SSH transport | AuthMaterial已完成 | Node endpoint、host-key policy、timeout/keepalive、connection ownership与 pool lifecycle仍缺；手工注入无法形成真实产品链 | 暂缓 |
| PM00 Controller entrypoint | DB open/migrate/common adapters已有 | config/build/start仍分别依赖 router、SSH、Compiler、TaskRunner与polling；单个 leaf不能形成真实 process lifecycle | 暂缓 |
| PM06 compiler/transport | 最小 Neutral IR与固定 Xray-core已有 | inbound/outbound builders、compiler callees与完整模型仍缺；孤立 factory会形成伪闭环或第二模型 | 暂缓 |
| PM08 Slot/Apply | Bundle Inspect/Validate、Node DB与 `node.id` writer已有 | Slot entity/schema/transaction、staging/record/IPC与 activation providers仍缺；不能把 inspect/validate冒充 apply | 阻塞 |

## 唯一 Function、owner 与冻结 seam

- Function：`C04-F05 MaskCredential`，既有 3 points。
- PM/interface owner：**PM02**；implementation owner：**Worker**；active Worker unit只有 C04-F05。
- 产品路径：`internal/controller/credentials/**` 中的 types/projection及必要测试；文件名由 PM按同包清晰性决定。
- 跨 PM consumer seam：PM02 owns `CredentialView`；未来 C04-F08/C02-F73传递该值，现有 PM00-owned `internal/controller/httpapi/common.WriteAPIResult` 只负责 envelope/JSON，不重建、不扩展、不反射过滤 credential DTO。
- Reviewer 冻结的全局 seam 仅是下述 public Go struct、JSON whitelist及 PM02→PM00 ownership/消费方向。PM仍自行决定同包内部文件名、代码布局、projection实现方式、测试组织与 RED/GREEN 顺序，只要 observable contract保持一致。

冻结 public seam：

```go
type CredentialView struct {
    Name      string         `json:"name"`
    Type      CredentialKind `json:"type"`
    UpdatedAt time.Time      `json:"updated_at"`
}

func MaskCredential(entity SSHCredential) CredentialView
```

`CredentialView` 是 C04-F05 catalog `CredentialView` 与 C04-F08/C02-F73 catalog `SSHCredentialView` 的唯一 Go realization；不得再创建并行 `SSHCredentialView`、HTTP-only credential DTO或 map projection。

### 为什么不包含 ID

1. 原始产品与 C04-F05 canonical error/debug contract 都精确写明“**只显示类型、名称、更新时间**”；“只显示”是字段白名单，不是示例。
2. actual C02-F73 contract把 `credential_id` 放在 logical input，把 `SSHCredentialView` 放在 logical output；它授权 handler按 ID 查询 masked view，但没有授权 response回显 ID。
3. 因此本轮冻结的 JSON data payload只允许 `name`、`type`、`updated_at`。ID虽不是 secret，也不属于该 Function 已批准的显示合同。
4. C02-F71 list及未来 edit/delete交互若证明无 ID 无法满足产品，需要 Reviewer/相关 PM显式修改 API contract与调用方；这属于后续事实驱动纠偏，不是本 Worker可静默预判的字段。

## 可观察行为、副作用与错误边界

- `Name` 逐值复制 `entity.Name`；`Type` 逐值复制 `entity.Kind`；`UpdatedAt` 保留相同时间点。当前 repository provider已返回 UTC，MaskCredential不承担时间生成、数据库解析或 clock policy。
- 返回值的 Go public fields和 JSON keys精确为上述三个；默认 `encoding/json` timestamp表示可由 PM00 common adapter直接输出。
- 无论输入携带何值，view的类型结构都无法携带 `ID`、`Username`、`EncryptedSecret`、`CreatedAt`；不得通过嵌入 entity、`any`、map、custom marshaler、隐藏 raw字段或 debug metadata旁路带出。
- 该 pure projection 不读取、修改、清空或 alias `EncryptedSecret`，不 decode secret，不访问 DB，不使用 transaction，不记录日志，不生成 ID/time，不调用 HTTP或 SSH，不持有 cache/state。
- canonical signature没有 error。输入 entity由 upstream repository/service contract负责；C04-F05不得新增 validation error、normalization、kind转换或 secret-dependent branch。若未来 consumer需要错误返回，先做 contract纠偏。

## 允许与禁止路径

允许：

- `internal/controller/credentials/**`：只增加上述 view/projection与必要验证；
- PM02 Worker note与 `docs/pm/PM02/README.md` 状态，由后续 PM/Worker按职责维护。

禁止：

- `internal/controller/store/**`、`migrations/**`、PM00 app/core、`cmd/**`、`go.mod`、`go.sum`；
- `internal/controller/httpapi/**` 产品实现、`internal/controller/sshtransport/**`、Node/Client/Draft/Xray/Slot/Bundle paths；
- C04-F01/F02/F03/F08/F09、C01-F59/F60/F61、C02-F71..F75或任何 Node repository Function；
- `ID`、`Username`、`EncryptedSecret`/secret、`CreatedAt` 字段，entity embedding、parallel DTO、custom marshaler、reflection sanitizer、generic redaction/security framework；
- fake C04-F08/C02-F73、临时 handler/router、map persistence或未登记 production call edge。

## 必要 acceptance 与 caller-side integration 含义

1. 直接投影 password 与 private-key entity时，Go view与 JSON data都精确包含对应 `name/type/updated_at`，不得出现 `id`、`username`、`encrypted_secret`/`secret`、`created_at` 或 input中其他字段和值。
2. 提供**包外 compatibility evidence**：public `MaskCredential` 输出必须能交给真实现有 PM00 `httpapi/common.WriteAPIResult`，并观察到 exact success envelope、JSON keys和 timestamp，证明跨 PM边界可消费。PM可选择等价的 package-external integration/example组织方式，并可自行构造合法 `SSHCredential`；C04-F05 没有 repository callee，故不要求为纯投影重复搭建 DB lifecycle，也不规定一套 synthetic test architecture。
3. 第 2 项是可观察兼容性证据，不是 C04-F08/C02-F73 的替身或 fake，也不要求新建临时 service/handler/router。它只证明未来真实 callers可以消费同一 public seam；C04-F08/C02-F73仍是明确 remaining，不得宣称已完成。
4. 证明输出类型不可能序列化 forbidden fields，且调用前后 entity所有字段（包括 ciphertext bytes和timestamps）不变；MaskCredential无 DB、transaction、codec、log、HTTP request或 SSH side effect。
5. diff只包含 C04-F05所需 PM02 credential code/tests与 PM02自有交接文档；不得出现 repository/schema/HTTP product handler/SSH/entrypoint或禁止字段。
6. PM决定 RED/GREEN步骤、具体测试布局、fixture/fake细节和 focused command；Reviewer不规定 exact call count、测试文件名、永久脚本 gate、coverage或实现顺序。PM/PR提供足以复查上述 observable contract的 focused 与 cross-PM consumer evidence即可。
7. 交接只声明 C04-F05完成。C04-F08、C02-F71..F75、router/Controller process、Credential create/update/delete/list、Node repo与 SSH transport仍未完成。

## Remaining gates

C04-F05 合入后不自动延号。Supervisor/PM基于真实 main重新比较下一 Function；后续普通 PM任务不需要 Reviewer批准，只有全局 ownership、跨 PM/API contract再次出现真实不确定性时才另启 Reviewer：

1. C04-F08 可在 F05 合入后消费 C01-F58 Get与唯一 CredentialView；caller-side product integration仍需区分 package consumer proof和未实现 C02-F73。
2. 若 C02-F71/List 或 mutation UI需要返回 credential ID，先显式纠偏 CredentialView/API contract；不得让后续 Worker扩字段或建立第二 DTO。
3. C04-F01仍需冻结输入 DTO、ID生成及返回 view的登记关系；C01-F59上层仍需 pool invalidation，C01-F61仍需 nodes FK/delete policy。
4. PM03必须等真实 Node endpoint、host-key和pool lifecycle；Node repo必须先冻结 entity/schema/FK；Controller entrypoint、PM06与PM08继续按真实 providers重评，不能用 fake补洞。

本 Reviewer停止于文档合同和裁决，不启动 PM/Worker、不实现产品代码、不合并 PR。

## Stage findings

- 独立双轴首轮复审：Standards 1 项，指出 STATUS 在复审结果记录前提前宣称 Ready；Spec 1 项，指出 Stage 未落盘 fresh source/hash/catalog/diff/vet/test evidence。两项均已修复。第二轮 Standards 发现 STATUS 下一步仍残留一处 Ready 时序措辞，同样已修复。合同内容 fixed head `56095e7c2ac10705a5d560153b4ae570448bc70b` 复审为 **Standards 0 / Spec 0**；最终 commit只记录该结果与 Ready 状态。
- Supervisor 复审为 Spec 0；Standards 提出 2 项风险：Reviewer可能被误读为逐 Function gate，以及 caller-side acceptance可能被误读为强制 synthetic architecture。Supervisor裁决本次 Reviewer因 CredentialView ownership/ID whitelist的真实跨 PM/API歧义而正当，同时要求明确 PM自治和等价 compatibility evidence。上述段落已据此修复；修复 head `54656c90b0d42ea3614630d572d4d050286e068d` 独立复审为 **Standards 0 / Spec 0**。
- 产品/ownership blocker：**0**；C04-F05 可按上述边界启动。
- Reviewer 纠偏：未来真实 UI若证明 ID 必需，必须带 actual consumer evidence重新冻结 API；本轮不预埋未批准字段。
