# PM03 第二轮文档修复 #1303

本批基线 `582551d032cde6062cb5a96be2ee1e8ffc2a2e98`；[总任务 #1303](https://github.com/wcyws/xui/issues/1303) / [唯一草稿 PR #1304](https://github.com/wcyws/xui/pull/1304)。只修改 PM03 文档及[原 tracking #269](https://github.com/wcyws/xui/issues/269)，不开发产品；总任务仍由 Supervisor 集成收口。返回 [PM03 current](README.md#当前状态)。

## 实际全文与处理

基线 PM03 目录共 README 与 10 份 task，以下 11 份均逐份全文阅读；修订其中 9 份，另新增本报告。不以扫描、链接或旧报告代替正文审核。

| 文件 | 本次处理 |
|---|---|
| [README](README.md) | 修订：补全全部本地 task/tracking/报告入口，删除已完成函数的建议起步，区分已接 consumer、有效目标与产品缺口。 |
| [C05-F01](workers/C05-F01-SSH-DIAL-184.md) | 全文未改：Dial/错误与原 PR 固定验证证据有效。 |
| [C05-F02](workers/C05-F02-CONNECTION-POOL.md) | 修订：真实 Run/RunStream/SFTP 与 HTTP consumer；保留健康复用/重连目标差距；删除旧派遣/路径禁令，保留接口与原验证。 |
| [C05-F03](workers/C05-F03-CLOSE-CONNECTION-270.md) | 全文未改：精确 eviction/Close 接口及原版本验证有效。 |
| [C05-F04](workers/C05-F04-RUN.md) | 修订：真实上层与原 leaf 范围分开；删除旧派遣禁令/无关 Issue 状态，保留错误/取消/结果与验证。 |
| [C05-F05](workers/C05-F05-RUN-STREAM.md) | 修订：layout/state 已调用；其余 catalog/Task UI 仍是目标；原 sink 并发、失败与取消验证保留。 |
| [C05-F06](workers/C05-F06-UPLOAD.md) | 修订：删除 C07-F03 Upload 错误消费说明和旧派遣；保留通用 SFTP、partial/error、依赖、固定验收及历史无关测试失败证据。 |
| [C05-F07](workers/C05-F07-DOWNLOAD.md) | 修订：收窄“无产品缺口”为该 leaf；明确连接获取阶段 cancellation 包装，保留 local-close 无独立注入 fixture 的限制。 |
| [C07-F02](workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) | 修订：五命令实际范围与磁盘/内存/端口目标分开，识别架构不等于发布支持；删已解决 C03-F06 假边待办和旧指令，保留原真实 SSH 验证。 |
| [C07-F04](workers/C07-F04-INSTALL-NODE-LAYOUT.md) | 修订：#990 已合并，删待 merge/派遣与无关禁令；保留 layout 命令、重复执行及原 fixed-head 验收。 |
| [C07-F06](workers/C07-F06-INITIALIZE-NODE-STATE.md) | 修订：#993 已合并；输入按节点本地已校验产物目标描述，明确 leaf 不下载/校验；删除已解决 unit 阻塞与旧派遣，保留 Core/API/writer 缺口、实际命令/副作用/验证，厘清调用与返回方向。 |

## 阅读证据与边界

- 启动链 current：全文读 docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive 索引、PM_INDEX、PM03 README、STATUS；DELIVERY/GITHUB/ZCODE_COLLABORATION 全文读。实际会话元数据确认 Astra/medium、full access/never，当前 Linux 用户自有 HOME/CODEX_HOME/config/auth/GH，sudo 可用，未输出凭据；实际 assigned cwd 保持 detached，没有创建第二分支。
- BATCH2 只定向读 PM03 全文清单、相关代码范围和三条 owner 待办（原 108–118、134–150 行），不是本批重读整份跨域报告。PRODUCT 定向读节点自下载/双架构/执行前校验与 host-key 裁决；PM01 README 只读 config-only 与 writer/Agent 缺口。没有新产品裁决冲突，未展开原始对话全文或其他历史报告。
- 代码全文：`internal/controller/bootstrap/environment.go`、`layout.go`、`node_state.go`。代码局部：`sshtransport/manager.go:60–210`、`run.go:1–95`、`run_stream.go:1–145`、`upload.go:1–160`、`download.go:1–150`；`app/controller.go:65–150`、`httpapi/router.go:45–95`；`internal/node/install/bootstrap.go:1–240`、`templates.go:40–95`。Node 更新 CloseConnection 仅定位调用；其他 consumer/未实现函数以符号定位辅助，不计整包审查。
- Catalog 定向全文读 C03-F06、C05-F02…F07、C07-F01…F09；定向核对相关 active call edges。C07-F03→C05-F04 和 Upload 的三个规划 consumer 已正确；C03-F06 只直接调用 Run，旧 catalog 修订请求删除。
- GitHub fresh 核对 #269/#1303 与 #1304，#990/#993/#1021/#1039 的 merged SHA；旧 tracking 评论只作原版本证据，没有把其 Active/等待状态恢复为当前工作。原评论未全部全文复审，本批更新的是 current body 和本批短回执。
- 未读：其他 PM task、全部 catalog/API、其余源码/测试全文、外部 Reference 源码与历史索引目标；没有新 Reference 研究或产品验收声明。仅按相关性维护本领域入口，没有新增用户原文需要改写/搬移。

## 结果与剩余项

BATCH2 三条 PM03 文档待办均已处理；原产品接口与独有固定版本验证保留，失效状态/派遣指令直接删除，没有转存旧快照。产品缺口仍是：节点自下载/校验、同源 Core/API 传递与 PM01 writer、C07-F09 及相关 Bootstrap/恢复入口；健康复用/重连、五命令以外环境探测与 Task 页面流式接入目标也未冒充完成。

新增精确发现：`internal/controller/bootstrap/node_state.go:31–33` 的源码注释仍写 already-uploaded；本轮产品路径不授权修改，交 Supervisor 登记后续 PM03 注释修订。实际 plan/命令不承担下载或校验，文档已按 PRODUCT 校正；不是新增业务裁决或已完成的产品修复。

Reviewer 已定向核实 `cb261384` 的三项修订并同步 [BATCH2 处理结果](../../core/REVIEW_2026-09-14_ROUND2_BATCH2.md#pm03-发现处理结果)；Supervisor 已登记领域结果及索引，总任务最终状态仍由 Supervisor 收口。上述源码注释建议和产品缺口保留；本 PM 未修改全局 current/catalog/索引或其他 PM。

## 验证

本批 12 份 PM03 文档的 43 个本地链接（含 7 个锚点）、12 个外部文档指向 PM03 的引用、README 全部 10 个 task 入口均通过；明确代码路径已核对，未创建的 HTTP 路径标为规划。10 个修改/新增文件全部在允许路径；原交付 SHA 均保留，目标/调用说明逐项自审及 `git diff --check` 通过。原测试结果仍限定在所列交付版本；本轮未运行产品测试，未变更代码、Function 数或实现完成率。最终检查数量与 exact commit 留在 #269/#1303 回执，避免报告自引用提交。

Zcode: none（fresh 查询相关 Reserve，无 PM03 独立候选；本批未新增 Function、稳定 DTO 或 Reference，未触发既有条件，且用户禁止额外任务/投递）。
