# PM16 第二轮文档修复（#1303）

## 范围与依据

原 PM16 按用户复用授权在已分配共享工作区串行执行，仅修领域文档；无 Worker、产品实现、产品测试或浏览器验收。原总分支 `codex/docs-repair-1303`，总 Issue [#1303](https://github.com/wcyws/xui/issues/1303) / PR [#1304](https://github.com/wcyws/xui/pull/1304)，不新建或合并总任务。起始 head `523f7034fbb9872ce5906086aee116f886170a75`，fresh main/origin/main `7a6bf1ec37a0d43e42075abb4585bda02c20e251`。

完整读取唯一启动链、DELIVERY/GITHUB/ZCODE_COLLABORATION、PM_INDEX、下列七份现有文档及 tracking [#5](https://github.com/wcyws/xui/issues/5)。BATCH2 仅定向读取 PM16 逐文件覆盖、PM16-A/B 全部待办及范围段，不声称全文读取全局报告或全仓源码。

| 文件 | 本轮阅读/修订 |
|---|---|
| [README](README.md) | 全文；修 current、本地交付入口、四 GET 概述、剩余目标；删除过时起步列表，链接本报告。 |
| [WEB](WEB.md) | 全文；修四 GET、页面布局、TaskRecord/rich Task 区分与未接通目标。 |
| [Dashboard task](workers/dashboard-rest-consumer-629.md) | 全文；删除全局仅 Dashboard 旧断言，保留 #630 原浏览器三态证明。 |
| [Nodes task](workers/c29-f02-nodes-page.md) | 全文；修已合并状态，删旧派遣步骤；保留合同、实际路径、固定验收 head、Chrome/真实 Controller 证明及传输层重试边界。 |
| [System task](workers/c29-f13-system-page.md) | 全文；修已合并状态，删旧派遣步骤；保留固定 source/task/implementation/handoff 版本，明确 SSR 非浏览器事件证明。 |
| [Tasks task](workers/c29-f17-tasks-page.md) | 全文；修已交付状态和 rich provider 边界，删旧派遣步骤；保留 RED→GREEN、空 phase 返修、public Refresh、61 modules 构建及固定验收 head。 |
| [生产产物 task](workers/web-production-artifact-656.md) | 全文，未改；构建脚本静态核对相符，保留 #657 独有产物/HTTP/退出证明。 |

本报告新增；总计原七份全文读取、六份修订、一份未改，另新增一份报告。

## 内容核验与结论

- 对照 `web/src/api/ApiClient.ts`、`restApiClient.ts` 的路径常量/四个 GET/五个 unavailable 方法、`context.tsx`、hooks、App 路由与 Nodes/System/Tasks 页面；对照 Controller router 四 GET 注册。这里只核实相关定义与调用，不是全代码验收。
- 静态读取 `web/build-production.sh` 与 System component 测试；后者使用 SSR、不执行 useEffect。原未选 Node 零请求断言不能扩大为真实浏览器交互证明，未补做测试。
- PRODUCT 定向核对 P0、中心应用、节点自下载目标；catalog 定向核对 C29-F02/F13/F17。Node 新增/SSH 测试/复制/Bootstrap、System 安装/更新/升级/优化/重启/命令、rich Task 阶段/日志与 stream 均保留为未完成 UI 目标。普通 TaskRecord 列表不等于 rich Task；后端存在 Node 写/Task GET 路由不等于这些 UI 已接通。
- fresh GitHub：#1009 MERGED `c5b0afe9af1c690a1e16e074e95e01e3e6368cc1`；#1095 MERGED `a96f911e4d42df0331f0e1a5d91b3b5c6d228037`；#1140 MERGED `f357e0e69997d10935886ff9e29ac3d8934e36bb`。已消除旧待合并状态，历史验证仅属于所列交付版本。
- 静态检查本领域 Markdown 本地链接/锚点、源路径引用、四 GET 目标、账号中性表述、允许路径和 `git diff --check`。不执行 npm/Go/组件/浏览器测试，不以文档核对冒充产品验收。

## 跨 owner 残留与回执

- Supervisor 已在 STATUS 登记 PM16 返回；Reviewer 已核实 `acd43555` 并同步 [BATCH2 PM16-A/B 处理结果](../../core/REVIEW_2026-09-14_ROUND2_BATCH2.md#pm081016-发现处理结果)，本领域未改全局报告。
- Supervisor 已修正 #1303 / PR #1304 正文的总分支集成规则，Reviewer live 核对不再要求各 PM 新建 Issue/PR；总任务最终状态仍由 Supervisor 收口。
- `web/src/api/restApiClient.ts:4–6` 顶部注释遗漏已接通的 TaskRecord GET；产品/源码不在本轮允许修改范围，仅报告，不改代码。
- 原 tracking #5 同步 current、四 GET 与剩余目标；#1303 返回 exact commit 和本报告链接。无新产品 finding 需要本轮实现；上述已有产品缺口保留，不阻塞本次文档修复。
- Zcode published：**none**。fresh #288 仍 Reserve：虽相关 DTO 已交付，本轮没有具体离线 corpus 消费需求或完整冻结包，不制造工作；#289 仍 Reserve：没有已接受的非关键 asset brief。#291 已 CLOSED，不恢复旧等待或重复投递；未触碰旧 stack/保全 refs。

本批已提交推送并最终返回，Supervisor 已登记原 PM 归档；总任务仍由 Supervisor 收敛，本报告不宣称 #1303/#1304 已完成。
