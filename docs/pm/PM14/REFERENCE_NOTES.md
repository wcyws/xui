# PM14 Reference 采用依据

## #2237 已保存 Draft JSON

首冻结依据为 XUI `8b9eeb65df5a626f7d281a61e3d593fd7a84f110`，唯一任务为 [draft-json-export](workers/draft-json-export.md)。本节只记录本能力，未读取旧 accepted 验收 input/key/oracle。

固定共享 checkout `/work/xui/reference_projects/MHSanaei__3x-ui` 的实际完整 HEAD 为 `2730e4d071ae7d05225d44930463fccfa89b630e`。本任只读 `git show`，未切换或修改共享 checkout。实际 `git ls-remote https://github.com/MHSanaei/3x-ui.git HEAD` 得到 fresh `e535df03745c5ad003ae48e812024eb5fdc2124d`，exit 0，与 SUP 给定 fresh 相同。三个 SUP 副本又与该 SHA 的 upstream raw HTTP 200 原字节逐一核 SHA256，相同。

| 实际单元 | 固定与 fresh 比较 | 本题采用与必要差异 |
|---|---|---|
| `frontend/src/pages/xray/outbounds/OutboundsTab.tsx` 的 `exportOutbounds` | 单元相同，先 `JSON.stringify(outbounds,null,2)`，打开本地导出内容 | 其来源是当前未保存局部列表。本题来源是已持久完整 typed Draft，且必须保大整数，故不移植这条 stringify/local-export 业务链 |
| `frontend/src/utils/index.ts` 的 `FileManager.downloadTextFile` | ObjectURL/隐藏 anchor/click/revoke/remove 相同；固定默认 MIME 为 text/plain，fresh 改为 application/octet-stream 并说明 Android 的 .txt 行为 | 采用附件下载机制。本题已有响应 Blob，不再从 JS JSON/string 新建 Blob；HTTP 明确 application/json 与 .json 附件名，无需新 FileManager |
| `internal/web/controller/server.go` 的 `getDb` | 单元相同，设置 application/octet-stream 与 attachment 文件名后写附件字节 | 采用既有附件头模式。本题不是整个 SQLite 包，改为 JSON 字节；不移植 DB backup、重启或 import 业务 |

SUP 元信息记录上述三单元相对旧 fresh `b54325dcc9d1dd640d5d11482e0a121c698c54a3` 未变；本任独立核的是固定与当前 fresh，未把该旧比较冒充本任实测。

本题实现优先直接调用 XUI：`storedrafts.Repository.GetTx`、原 `storecore.Transactor.WithTx`、已有 `drafts.TxRunner/DraftReader`、`encoding/json`；不从 Reference 重写存储或配置生成器。前端复用 `restApiClient.backupController/backupNode` 的 fetch/error/response.blob 与 `ControllerRecoveryPanel/NodeRecoveryPanel` 的原 Blob→ObjectURL→anchor 下载片段，以及已有 `useSystemNodes` 的 source-tagged list 和页面 source/key 隔离。恢复/Task/upload/确认等无关支线不复制。

XUI 的 `httpapi/recovery/controller.go`、`node.go` 及 recovery panels 已保留 3x-ui 固定 SHA、单元和 GNU GPL v3 来源。本题实际 `httpapi/recovery/draft.go`、`web/src/features/xray/DraftExport.tsx` 已保留所复用 XUI 附件片段的固定 SHA/单元/GPL 来源，PM 已读实际源码与对应 Reference 单元；已有 GPL 文本取 `internal/contracts/trafficpolicy/LICENSE.3x-ui`。实现沿原 XUI provider/Blob 链，没有移植局部未保存列表 stringify、DB backup 或 import，也没有新增许可体系。正常关键路径证明与源码来源审查分别取本题任务及原 Issue。

全部本任原件在 assigned `.local/draft-json-export/reference/`：`metadata.json` 含各 argv/exit/固定及 fresh SHA/原文件 SHA256/HTTP 状态和 copy equality；`ls-remote.stdout.txt` 保原远端输出，`fixed-*`/`fresh-*`/`upstream-fresh-*` 保三组完整源码，`units.json` 与 `*.unit.diff` 保精确单元及实际差异。它们是本题 public 首冻结材料，不是未来 PM 独立验收私料。共享 Reference 保持原址。
