# N04-F07 AddVLESSUser — #1524

## 冻结任务

唯一 Function 是 **N04-F07**；PM08-1524 是 integrating owner，直接上级是 SUPERVISOR。来源为 [#1524](https://github.com/wcyws/xui/issues/1524)，跟踪 [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm08-n04-f07-add-vless-1524`，原基线 `d46525b6d15641f4f0710a868c6902653c238326`；本分支已实读并快进集成全局 [#1526](https://github.com/wcyws/xui/pull/1526) 的 `b2b4ce68`、`97b68ba9`，集成 HEAD `f896c9efe4945c49865462506d4650d8a856b073`，`STATUS.md` blob `87b8016f61eeffd876c18692faeb6068ff8db0bc`。Worker 从含本 task 的冻结提交 `fe603419f2507ca0b80333deeb98cd07da93b917` 建立独立干净 detached 工作树；启动与验收实证见下文。

目标只是在现有 `UserProvider` 上向指定 Xray VLESS 入站热添加一个真实认证用户。已交 N04-F08 `RemoveVLESSUser` 与 PM10 N06-F06 保持；PM10 N06-F07/F05、完整 Apply/Agent、运行 Core 与映射配对及已执行回报仍属后继。无获准未完成债。

## 最短生产 API 与来源

```go
type VLESSUser struct {
    UUID      string // 实际配置中的 VLESS id
    CoreEmail string // 实际 Xray 统计身份，不是展示 Email
    Flow      string // 实际配置中的用户 flow；空值也原样传递
}

func (p *UserProvider) AddVLESSUser(ctx context.Context, inboundTag string, user VLESSUser) error
```

复用 `NewUserProvider(endpoint)`：endpoint 是 caller 显式给出的实际 loopback `host:port`；方法使用 caller 的 context、实际运行配置的 inbound tag、同一配置用户的 UUID/CoreEmail/Flow。`CoreEmail` 对应中心持久 `XrayUserStatIdentity` 经同次 compiler 输出的 Core email。既有 PM10 `EvaluateAllPolicies` 的 Plan 只有目标和决定，没有 UUID/Flow，七字段 policy 的 maps 也没有认证材料；provider 不读它们、不从展示 email/数组位置推导凭据、不生成身份或配置默认。后继 caller 负责提供并核对实际配置材料与运行 Core；本片不实现该 caller。

固定官方 Xray 的 `AddUserOperation.user` 是 `xray.common.protocol.User{level=0,email,account}`；当前 XUI compiler 只为 VLESS 用户输出 `id/email/flow`，没有用户级 level，其有效值与 Core JSON 默认零一致。账号 TypedMessage 必须用完整类型名 `xray.proxy.vless.Account`、protobuf wire 字段 `id=1,flow=2`；`User.email` 取原样 `CoreEmail`。入站 `decryption` 不是用户账号字段，其他官方 Account 字段不由当前 XUI compiler 输出。provider 对空 `CoreEmail` 返回错误，避免 Core 接受无法统计的无 email 用户；UUID 格式、重复 CoreEmail、未知 tag 由实际 Core 返回错误。除这个必需身份检查外，不增加预查询或推断性校验。

生产实现把上述 User 嵌入 `xray.app.proxyman.command.AddUserOperation` 的 TypedMessage，以现有 HandlerService 的 `AlterInbound({tag,operation})` 调用一次。沿现有 Remove provider 的 context/显式 endpoint/本地 insecure gRPC 模式，实际 dial、account/operation protobuf 编码、RPC 失败都用 `%w` 保留 cause 和阶段。不重启、不重试、不调用 CLI、不写 policy/资格/账本/运行状态，不添加 fallback；旧 catalog 的“可 fallback restart”只是旧目标描述，并无可删除的现存业务代码。

## Worker 精确 allowlist

唯一 Worker `WORKER-PM08-1524` 可新增或修改下列九个产品路径，并只在本 task 补实际实施/验证证据：

1. `internal/node/xray/add_vless_user.go`
2. `internal/node/xray/add_vless_user_test.go`
3. `internal/node/xray/add_vless_user_integration_test.go`
4. `internal/node/xray/handler/command/command.proto`
5. `internal/node/xray/handler/command/command.pb.go`
6. `internal/node/xray/handler/protocol/user.proto`
7. `internal/node/xray/handler/protocol/user.pb.go`
8. `internal/node/xray/handler/vless/account.proto`
9. `internal/node/xray/handler/vless/account.pb.go`

只给现有 command proto 加官方字段号的 `AddUserOperation` 和必需 import；已有 service 与 `command_grpc.pb.go`、`serial/typed_message.*` 保持。新增两个窄 proto 只承载实际所需的官方 User 与 VLESS Account wire 字段；生成文件须由所提交 proto 再生并核 descriptor/full name。不得改 Remove/Stats/Runtime、其他业务、go.mod/go.sum、schema/migration、Controller、PM10 quota、Apply/Agent 或删除业务代码。范围外先给 PM 具体证据；产品/ownership/未授权删除冲突由 PM→Supervisor。

PM 独占 README、两 catalog、PM10 README、Issue/tracking、唯一 PR、验收与合并。Worker 不改这些文件，也不管理 Zcode。

## 最小真实证明

使用官方固定 `XTLS/Xray-core v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 临时本地进程与生产 Go provider。已核项目本地官方二进制 `/work/xui/.local/pm08-n04-f07-1524/xray` 的 `version`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；原官方 release zip digest 与来源见已交 [N04-F08 证据](n04-f08-remove-vless-user-1199.md)。不以 CLI `api adu` 或 fake RPC 冒充 provider；官方 CLI `inbounduser` 可只用于观察 Core 用户列表。

一例双 VLESS 入站即可：请求入站和未请求入站各有对照用户，目标 UUID 在添加前不能完成新认证/echo 数据往返；调用生产 `AddVLESSUser` 后，目标仅在指定入站出现在真实 Core 用户列表并完成新的认证/原 payload 往返，未请求入站仍无目标，两个对照用户仍可往返。现有 Remove 集成测试的本地 echo、VLESS 往返、Core 启动/用户查询 helper 可复用；只为本测试补双入站配置。一个窄 wire 检查可核外层 AddOperation、User email 与内层 UUID/Flow 原样。真实 unknown tag、重复 CoreEmail 或非法 UUID 的 Core 错误选必要最小例，断言错误有原 gRPC cause；取消 context 不能转成功。空 CoreEmail 的本地错误不得发 RPC。使用测试专用 loopback Freedom allow rule 允许 echo，不改生产 provider。

定向运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/xray -run 'TestUserProviderAddVLESSUser|TestAddVLESSUserAgainstPinnedXray' -count=1 -v`，另核 `gofmt -l`、`git diff --check` 与九路径 allowlist。无全量覆盖矩阵、systemd 部署或完整限制/Apply 宣称。

## Reference 与取舍

PM 已核只读 checkout `/work/xui/reference_projects/Xray-core` 为上述固定 commit，并实读 `app/proxyman/command/{command.proto,command.go}`、`common/protocol/{user.proto,user.go}`、`common/serial/{typed_message.proto,typed_message.go}`、`proxy/vless/{account.proto,account.go,validator.go}`、`proxy/vless/inbound/inbound.go`、`infra/conf/vless.go`、`main/commands/all/api/inbound_user_add.go`。采用官方双层 TypedMessage、原字段号、入站 tag 定位、真实 validator/Core 错误；不采用官方 CLI 的逐项打印/成功计数、其默认 API endpoint或读取配置推断 caller 身份。XUI 本地核 `remove_vless_user.go`、`compiler/inbounds.go`、`controller/clients/types.go`：复用显式 endpoint provider，只传当前实际配置的认证/统计身份；不引入 Xray-core Go module 或复制其业务实现。Worker 在实施前定向复核这些文件与版本。

## 通信与交付

Worker route 是本 task；唯一启动 `docs/README.md` → 完整 `USER_REQUIREMENTS`/`DELIVERY` → 本文件及其点名的现行合同。必须核 assigned cwd、干净 detached HEAD/STATUS blob、capi 自有 HOME/CODEX_HOME/auth、原生独立 thread 与非空 turn、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never和列表可见，再通过 `/work/xui/tools/role-mailbox/role-mailbox` 首报 status。本人消息箱标识 `WORKER-PM08-1524`，直接上级 `PM08-1524`，唯一库 `/work/xui/.local/role-mailbox/state.sqlite3`；发送/回执、文档版本同步、delivered 与归档只按 `docs/core/CODEX_ROLE_WORKFLOW.md` 对应章节，Git 生命周期按 `docs/core/GITHUB.md`。无必要历史对象。

Worker 只在 detached 树提交上述产品路径和本 task 的证据，向 PM delivered 报 commit、实际路径、真实命令/结果、Reference 与剩余边界；PM 在唯一 PR fixed head 独立验收后合并。不要自行合并/关闭 Issue/归档 PM，也不启动父任务。

## 实施与验收证据

唯一 Worker thread `01a0e2d2-6ac6-7650-ada8-69e92ebd8c5d`、非空 turn `01a0e2d3-1a46-75c1-a9cc-e28f665557de` 已核 `gpt-6-sol/high`、danger-full-access/never、独立列表可见，从干净 detached 冻结 `fe603419` 启动。Worker fetch/read 并实际集成 `a43130ac3f4e294d1e11864398f4f21f8c551e2d` 的精确 README 文档提交后继续 detached 实施；README blob `51ae7d84b2a5e2b8fd12efefba07843b43bfa625`，STATUS blob 仍为 `87b8016f61eeffd876c18692faeb6068ff8db0bc`。唯一产品提交 `bb3cd3e736c650a0a14ae0f04c05b71982472b4c` 已在 [PR #1527](https://github.com/wcyws/xui/pull/1527) 发布；Worker 自然 completed/error=null，delivery 145 由 PM 独立验收 accepted。

- `AddVLESSUser` 只在 `CoreEmail` 为空时本地拒绝；其余输入经现有显式 endpoint 的 gRPC `AlterInbound` 送入官方 `AddUserOperation → User → VLESS Account` 两层 TypedMessage。`User.level` 为官方默认零，`email`、`id`、`flow` 原样来自 caller。dial、两层编码和 RPC 错误带阶段并用 `%w` 保留 cause。
- proto 取自固定 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.proto`、`common/protocol/user.proto`、`common/serial/typed_message.proto`、`proxy/vless/account.proto`；复核了 `command.go`、`proxy/vless/{account.go,validator.go,inbound/inbound.go}`、`infra/conf/vless.go` 与 `main/commands/all/api/inbound_user_add.go` 的 AddUser 调用和 Core 解析。采用官方字段号、完整类型名与 Core 错误；保持已有 serial、gRPC service 生成文件和 Remove provider 原样。窄 proto 用 `protoc 33.5`、`protoc-gen-go v1.36.11` 生成，未引入 Xray Go 依赖。
- 官方本地 Xray `v26.7.28 / 5ca6f4b` 二进制 SHA256 为 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/xray -run 'TestUserProviderAddVLESSUser|TestAddVLESSUserAgainstPinnedXray' -count=1 -v`：3 项通过。双入站启动时目标认证及 echo 失败；生产 Go provider 添加后，目标只在请求入站的真实 Core 用户列表出现并完成原 payload 往返，另一入站仍拒绝目标，两名对照用户前后均可往返。真实未知 tag 的 gRPC `Unknown` 原 cause、预取消 context、空 CoreEmail 零 RPC 及 UUID/Flow/email 窄 wire 均通过。CLI 仅查询用户，未执行添加。
- 同一二进制运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/xray -run 'TestUserProviderRemoveVLESSUser|TestRemoveVLESSUserAgainstPinnedXray' -count=1 -v`：既有 Remove 的 4 项通过。`gofmt -l` 对新增 Go 与三个生成文件无输出；`git diff --check` 通过。

本片仅交热添加 provider；后继 N06-F07/F05、运行配置材料与 Core 配对、Apply/Agent 和完整两层限制仍由各 owner 完成。

PM 在固定产品 head `bb3cd3e7` [独立验收](https://github.com/wcyws/xui/pull/1527#issuecomment-5855817621)：读九路径/调用链与本 task，确认官方字段号/完整类型名，使用 `protoc 33.5` 和 `protoc-gen-go v1.36.11` 从提交的三份 proto 再生并逐字节比对三个 pb 文件；官方固定 Xray 二进制独立执行 Add/Remove 七项定向测试全部 PASS、0 FAIL/SKIP，gofmt 空、diff-check 通过。PM 未把测试用 CLI 查询当作生产 Add provider，也未宣称 N06-F07/F05 或完整 Apply 已闭合。PR 合并及生命周期证据在 #41 收口。
