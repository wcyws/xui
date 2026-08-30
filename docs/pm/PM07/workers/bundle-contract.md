# Worker 任务：BUNDLE-CONTRACT（最小共享 Bundle contract）

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM07
- 任务名：`BUNDLE-CONTRACT`
- 类型：最小内聚共享契约工程任务（不对应独立 Function ID）
- PM tracking issue：#7
- 关联架构 issue：#3
- 允许落盘路径（唯一）：`internal/contracts/bundle/`、`go.mod`、`internal/contracts/bundle/example_test.go`
- 不允许修改：`internal/controller/**`、`internal/node/**`、`web/**`、其他 PM 文档与共享路径

## Function IDs

无独立 Function ID。本任务是最小共享 contract 工程任务，不伪造 Function ID。
Catalog 中的相关消费/生产函数（仅作为字段设计参考，本任务不实现它们）：
- 生产侧（PM07，Wave 3）：`C19-F01 PrepareDeployment`（编译结果 + 独立 `TrafficPolicyDocument` 组装进 Bundle）、`C19-F03 ApplyDeployment`（Agent 返回逐阶段结果 → `NodeApplyResult`）、`C19-F06 FinalizeDeployment`。
- 消费侧（PM08，Wave 2）：`N08-F01 InsBundle`、`N08-F02 ValidateBundleTarget`、`N08-F03 ExtractBundle`、`N08-F04 ApplyPolicyDocument`、`N08-F05 StageBundleToSlot`、`N08-F06 SwitchIfRequested`、`N08-F07 RecordDeployment`。

## 目标

为 PM08 的 Node Bundle Apply 提供最小可消费的共享 contract，覆盖：

1. 最小 bundle 容器；
2. manifest（schema/version、目标 Node/Slot、组件列表、可选 TrafficPolicyDocument 引用）；
3. component/artifact 描述（最终 Xray JSON artifact + 独立 `TrafficPolicyDocument`）；
4. 逐阶段 apply-result（每阶段名称、状态、错误、摘要）；
5. 最小构造/解析示例和兼容性说明（供 PM08）。

## 必须满足的契约约束

- `Bundle` 能携带**最终 Xray JSON artifact**（以 `json.RawMessage` / opaque bytes 形式，本包不解析 Xray 语义）和一份独立的 **`TrafficPolicyDocument`**（同样 opaque，Traffic 不回写 Draft）。
- manifest 至少包含：`SchemaVersion`（string，本任务固定 `"bundle.xui/v1"`）、`NodeID`、`Slot`（`"A"`/`"B"`）、可选 `SwitchAfterApply`（bool）、`Components []ComponentDescriptor`。
- 每个 `ComponentDescriptor` 至少包含：`Name`（如 `"xray-config"`、`"traffic-policy"`）、`Kind`、`MediaType`、可选 `Digest`（algorithm:value，仅描述，不做密码学验证）、`Bytes []byte` 或 `JSON json.RawMessage`。
- `ApplyResult` 包含：`NodeID`、`Slot`、`Stages []StageResult`、整体 `Status`。每个 `StageResult` 至少：`Name`、`Status`、`Error`、`Summary`/`Detail`（map[string]string 或类似）。
- 提供常量/枚举：stage 名称（如 `validate`、`extract`、`apply-policy`、`stage-slot`、`switch`、`record`）、状态（`pending`/`running`/`succeeded`/`failed`/`skipped`）。
- 提供 JSON marshal/unmarshal round-trip（标准 `encoding/json`），并提供 helper（如 `NewBundle`、`Bundle.Manifest()`、`Bundle.XrayJSON()`、`Bundle.TrafficPolicy()`）。

## 输入/输出与调用接口（示意，Worker 可微调命名）

```go
package bundle // import "github.com/wcyws/xui/internal/contracts/bundle"

type Slot string // "A" | "B"

type Manifest struct {
    SchemaVersion   string
    NodeID          string
    Slot            Slot
    SwitchAfterApply bool
    Components      []ComponentDescriptor
}

type ComponentDescriptor struct {
    Name      string
    Kind      string      // "xray-config" | "traffic-policy" | ...
    MediaType string
    Digest    string      // optional "algo:hex"
    JSON      json.RawMessage
}

type Bundle struct { /* opaque */ }

type StageResult struct { Name, Status, Error string; Detail map[string]string }
type ApplyResult struct { NodeID string; Slot Slot; Status string; Stages []StageResult; ... }
```

## 完成如何证明行为

1. `go build ./internal/contracts/bundle` 通过（Go 1.25）；
2. `go test ./internal/contracts/bundle` 通过，含一个 round-trip 示例：构造带最终 Xray JSON + `TrafficPolicyDocument` 的 Bundle，marshal → unmarshal → 字段可取回；
3. `go vet ./internal/contracts/bundle` 无报错；
4. 包内不 import 任何 `internal/controller/**` 或 `internal/node/**` 包（依赖方向：contracts 不依赖业务包）。

## 允许的临时变通和后续技术债

- Digest 仅作为描述字段，不做密码学验证（与 `N08-F01` 一致）。
- `TrafficPolicyDocument` 本轮以 opaque `json.RawMessage` 承载；具体结构由 PM10 在 Traffic 领域定义，本 contract 不固化其内部字段。后续 PM07 可按 PM08/PM10 评审增加 typed accessor，但 v1 字段保持兼容。
- 本轮不定义 wire 传输封装（SFTP 路径、tar 封装等），留给 Wave 3 编排。

## 不在本任务处理

- Wave 3 Controller deployment 编排、SSH/SFTP push；
- Slot planning、activate、rollback 实现；
- Deployment REST handlers；
- Node Apply 实现；
- Traffic、Draft、Compiler 业务逻辑；
- Xray 配置语义解析；
- 数据库、文件系统、进程实现。

## Reference 文件

无。本任务是纯共享契约，参考依据为 `docs/catalog/active_function_ownership.csv` 中 C19/N08 的输入输出描述。
