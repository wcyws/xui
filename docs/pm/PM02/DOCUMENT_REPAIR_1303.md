# PM02 第二轮文档修复

任务 [#1303](https://github.com/wcyws/xui/issues/1303) / 总 [PR #1304](https://github.com/wcyws/xui/pull/1304)，领域 tracking [#38](https://github.com/wcyws/xui/issues/38)。读取/修改基线 `4b4d3779da355fba2060f8d887fb8462e4545d04`，产品基线 `main=7a6bf1ec37a0d43e42075abb4585bda02c20e251`。按 [BATCH2 的 PM02 owner 表](../../core/REVIEW_2026-09-14_ROUND2_BATCH2.md#新增-owner-精确待办)修订；仅文档，无产品测试或产品变更。

## 逐项修订与证据

| 待办 | 实际修订与保留边界 |
|---|---|
| host-key 目标与实现冲突 | task 改以 PRODUCT 的首次自动记录、key/地址变化经 UI 确认为目标；删除禁止确认、自动替换作为冻结目标、pool 未接入及已解决 migration 阻塞。真实 provider/repo 仍自动替换，endpoint 不入持久比较、确认链缺失；明确保留为产品差距。首次/相同/reopen/原子替换失败不变/事件/migration 的原固定版本验证保留。 |
| CredentialView 缺少 id | 四份 HTTP、Create/Update/Get/List service 与 Mask 共九份 task 对齐 `id/name/type/updated_at` 目标，保留当前三字段实现与旧验证范围。C04-F02 虽未在 owner 表逐项列出，也属于同一投影链，已全文核对并同步。未以旧测试 PASS 证明四字段目标完成。 |
| 已存在 consumer / merge | C03-F02 → C02-F11、C03-F06 → C02-F13、C03-F05 → C02-F08 与 host-key → pool 已真实装配。清除待接入/待验收/待 merge 状态，保留原 leaf 范围与固定验收。README 改用本地完整任务索引。C28-F01 实际直接读 C01-F10；C28-F02、filter/sort、最近 Snapshot 的规划保留。 |
| 已解决 catalog 假边 | 删除 C02-F08/F13、C03-F05/F06 的未来 catalog 修订待办；当前 bodyless GET/POST 无 DecodeJSON，C03-F06 仅直接调用 C05-F04。没有把尚未实现的筛选/Snapshot 规划当错误删除。 |

上述文档待办已修；确认流程与四字段输出尚未实现，不计为文档未修，也不计为产品已完成。

## 实际全文范围

本领域原有34份 Markdown，本次全文17份：下表16份修订，另 `workers/C02-F11.md` 全文核对后保留。新增本报告另计；未把搜索、链接检查或前批 Reviewer 阅读计入本次全文。

| 全文并修订文件（相对本目录） | 对应内容 |
|---|---|
| `README.md` | 当前能力/缺口、tracking、报告与本地任务入口 |
| `workers/c05-f02-host-key-provider.md` | 信任目标、已接入 pool、原验证 |
| `workers/c02-f71-list-credentials-101.md` | List HTTP 四字段目标/三字段事实 |
| `workers/c02-f72-handle-create-credential-109.md` | Create HTTP 同上 |
| `workers/c02-f73-get-credential-92.md` | Get HTTP 同上 |
| `workers/c02-f74-update-credential-122.md` | Update HTTP 同上 |
| `workers/c04-f01-create-credential-106.md` | Create 投影及 ID 目标 |
| `workers/c04-f02-update-credential-117.md` | Update 同一投影链 |
| `workers/c04-f05-mask-credential-87.md` | 唯一投影目标/实现差距 |
| `workers/c04-f08-get-credential-89.md` | Get 投影及原三字段验证 |
| `workers/c04-f09-list-credentials-97.md` | List 投影及原三字段验证 |
| `workers/C03-F02.md` | 已有 PATCH consumer |
| `workers/c03-f05-list-nodes.md` | 已有 HTTP / 真实 Dashboard 依赖 / 有效规划 |
| `workers/c03-f06-test-node-ssh.md` | 已有 HTTP / pool 与间接依赖 |
| `workers/c02-f08-handle-list-nodes.md` | 已合并与已修 catalog 待办 |
| `workers/c02-f13-handle-test-node-ssh.md` | 已合并、bodyless 与信任差距 |

其他全文：唯一启动链各文件、DELIVERY/GITHUB/ZCODE_COLLABORATION、STATUS、BATCH2、catalog/README、NODE_UPDATE_FIELD_RESEARCH，以及按冲突追溯的 `archive/2026-08-30_USER_DOCUMENT_GOVERNANCE_AND_SSH_HOST_KEY.md`。用户原文未修改；旧允许自动换 key 的原话不覆盖现行 PRODUCT 与本轮明确指示。

局部合同：PRODUCT 的 Node 修改和产品裁决；API_COMMANDS HTTP目标；FUNCTION_CONTRACTS 完整段 C02-F08/F11/F13/F71–F74、C03-F02/F05/F06、C04-F01/F02/F05/F08/F09、C05-F01/F02/F03，以及相应 CSV/edge。其余 catalog 不计全文。

以下代码路径均相对 `internal/controller/`。全文：`nodes/{host_key_provider,list,test_ssh,update}.go`、`store/nodes/host_key.go`、`credentials/{view,reader,list}.go`、`httpapi/router.go`、`dashboard/persisted_summary_reader.go`。局部：`app/controller.go:75–145`、`sshtransport/manager.go:85–207`、`httpapi/nodes/handler.go:220–380`、`httpapi/credentials/handler.go:160–311`、`credentials/create.go:65–114`、`credentials/update.go:58–114`。其余符号/测试名仅定位，不计全文。

GitHub fresh 查询 #973/#978/#996/#999/#1002/#1005/#1126/#1132 均 merged，只作已读代码/正文旁证；#38 正文及最后三条回执、#1303 正文、#1304 metadata 已核对。无新外部 Reference 源码研究；NODE_UPDATE_FIELD_RESEARCH 的外部链接未重新展开。本次不选择或实施新方案。

## 未读范围

本领域其余17份原文未全文重读，均在 `workers/`：`C04-F06-F07-secret-codec.md`、`c01-f06-node-repo-create-136.md`、`c01-f07-node-repo-get-190.md`、`c01-f08-node-repo-update-617.md`、`c01-f09-node-repo-delete-407.md`、`c01-f10-node-repo-list-178.md`、`c01-f57-credential-repo-create-75.md`、`c01-f58-credential-repo-get-81.md`、`c01-f59-credential-repo-update-112.md`、`c01-f60-list-94.md`、`c01-f61-credential-repo-delete-125.md`、`c01-f61-fk-conflict-145.md`、`c02-f09-handle-create-node-314.md`、`c02-f75-delete-credential-161.md`、`c03-f01-create-node-311.md`、`c04-f03-delete-credential-155.md`、`c04-f04-resolve-auth-84.md`。其他 PM、未列出的源码/测试/Reference 与历史索引目标未做全文审查；不声明全领域或全产品清零。

## 跨 owner 新发现

交 Supervisor/获授权 catalog owner，PM02 未修改共享文件：

- `docs/catalog/FUNCTION_CONTRACTS.md` C03-F02 Responsibility（基线2304行）及 `active_function_ownership.csv` C03-F02 `responsibility`（145行）仍写“更新别名、SSH、流量模式等”。与 PRODUCT“Node 修改合同”、C03-F02 task 和 `nodes/update.go` 的四字段范围冲突，应删除其中流量模式；TrafficPolicy 有效规划仍保留。
- 同文件 C04-F05 Result/debug（基线2518行）及 CSV `debug_event`（158行）仍把“只显示类型、名称、更新时间”和四字段目标并列。应去掉前三字段独占说法，保留含 id 的目标与本领域已记录的实现差距。

## 验证与交接

本次验证通过：35份领域 Markdown 的104个本地链接/31个锚点；README全部33份本地task入口；五组已修直接调用集合及 Dashboard 依赖分流；九项 CredentialView 的 API/CSV 目标；精确16份原文修改加本报告、全部位于PM02文档路径；`git diff --check`；`git diff --exit-code main -- . ':(exclude)docs/**'`（产品树字节不变）。这些结构检查不计为全文阅读或产品验收。上述两处共享 catalog 文字仍待其 owner 修订，不能据局部通过声称全局一致。exact commit/push 与 tracking 更新见 #38 / #1303 的本轮短回执；总 PR 的合并和任务收口由 Supervisor 继续。

仅使用当前用户自有环境与认证；实际任务元数据证明 assigned `/work/xui`、Astra/medium、full-access/never。App 任务查询接口失败，本轮以本机任务元数据和原任务实际恢复执行核对，不伪称获得 live 列表。串行执行，无新 Worker/任务、分支或 worktree；原保全 refs/旧 stack 未操作。

Zcode: none（本轮仅修文档，无新 DTO/Reference 交付；相关 #288 的场景包没有本轮独立投递任务，#287 未新增 Reference ID；未制造投递）。Reserve 已自然查询，具体回执见 tracking。
