# PM/Worker 文档审核与清理（2026-09-12）

## 结论与实际范围

本辅助审查全文读取18 PM README（审前2806行）及非PM00/PM01/PM02的25份任务（审前2108行），另读原web/README.md 88行。大输出截断处已用更小范围补读。PM00/PM01/PM02的63份任务由主任务和其他agent读取，不能算成本agent全文覆盖。

18 PM的当前职责、领域产品合同、Function索引与调用导航已修订。按用户最新要求，删除错误/过时指令与无独有价值的重复文件；不再以历史标记保留污染内容。原先新建的11份冗余README快照全部删除。仅保留仍有效技术接口、必要验证及真实实现缺口。

本轮是文档审核/修订，不是对全部产品代码与测试的运行验收；未创建正式Role、实现业务、发布GitHub消息或恢复Zcode。

## 发现与处理

| 发现 | 精确定位与影响 | 已落实的修订 |
|---|---|---|
| PM完成定义缺少文档收口，领域入口容易只交付代码 | 18份README原“完成定义”；PM路由虽然有规则，但领域恢复点没体现 | 每份README加入文档责任、Worker任务/证据、跨owner交接、current/接口/索引收口；模型/合并职责只引用DELIVERY |
| 大量旧启动、账号、Session、Supervisor合并指令混在“当前状态” | PM00/01/02/03/06/08等原README的当前状态与任务正文 | README清除冗余流水，保留有效能力摘要；本agent负责的25任务删除过时治理文字，21份保留短技术说明、4份直接删除 |
| 部署职责仍以双Slot管理为目标 | PM07原README:11/37、PM08原README:10/37 | PM07中心显式Push，PM08单运行配置检查/应用/结果；Bundle唯一owner仍PM07；新版ID/数量随catalog同步 |
| 用户额度未落实跨节点账本owner | PM10原README:29/40等，PM04缺跨节点B交接 | PM10独占中心B账本、节点A/本地贡献与限制执行；PM04只供身份/关联，PM09只搬运观察；明确离线继续、恢复补账去重与限制同步 |
| 中心启动/HTTPS仍被旧blocker阻塞 | PM09原README:204、PM12原README:112 | current解除已解决的command/config及Controller HTTPS来源blocker；保留真实provider、reset离线边界和SSH host-key待决 |
| 纯leaf被旧文字包装成派遣或完整主链 | N04/N05/Bundle任务的旧Current/Ready状态 | 保留精确API与最小证据，明确哪些caller/应用/计数链尚未由leaf完成证明，不保留旧启动/等待命令 |
| Web说明在docs外、任务stream表述过度且报告链接失效 | 原web/README.md:70-71/88 | 正文迁PM16/WEB.md；production仅Dashboard真实REST，watchTask仍unavailable；修复证据链接，web/README只留导航 |
| 任务文档本地相对链接错误 | PM02/workers/c01-f61-fk-conflict-145.md的SQLite review引用 | ../../core修为../../../core；仅修导航，不改业务事实 |
| PM调用计数会随active图漂移 | 各README原主要调用方/被调用方计数 | 删除重复数字，直接链接active调用边按ID查询；Function清单与当前catalog核对 |

## 领域合同闭环

- PM00提供平台/Task/HTTP，PM17中心持久保存且保存不生效；PM05/06规范化与编译，PM07冻结本次内容并显式Push，PM03传输，PM08检查/应用并返回实际运行标识，PM09观测，PM16显示真实结果。
- Bundle检查通过前不提交有效配置/策略；实际运行与已知限制确认后才能成功；失败区分仍旧、已恢复与不可用，未知回执读取实际标识核对。
- Node A独立耗尽停全节点；Client B跨节点累计。PM10新增C23-F11贡献入账、C23-F12资格同步；不将新合同说成已实现代码。重复贡献不能重复入账，离线继续执行最近限制，恢复后补账同步，接受可能超额。
- PM11 Relay终端B以入口认证身份计，服务身份不冒充普通B；PM12续签、PM13操作、PM14恢复及PM08启动/重启均保持已知限制；PM15模板/复制不隐式Push，导出明确来源。
- 跨节点 reset 的离线迟报按中心收到时间计入新周期；SSH 首次接入自动记录 host-key，变化需 UI 确认。

## 删除与保留依据

删除 `PM07/workers/bundle-contract.md`：其Xray专名与A/B目标字段已被现存core-neutral接口和当前单配置合同覆盖；保留的core-neutral技术说明只描述仍有效API与明确迁移缺口。

删除 `PM16/workers/web-scaffold.md`、`web-production-honesty-623.md`、`web-production-build-653.md`：默认mock、临时binary成功即删除等旧阶段内容已被实际REST与保留生产产物的当前说明覆盖；仍有价值的布局/开发命令、真实接口和产物证明保留在WEB.md及两份技术说明。

其他21份只保留有效签名、行为、owner、直接依赖、必要Reference和交付验证锚点，删除旧Role/账号/启动/等待/合并/过时blocker段。技术说明仍引用交付时验证，不伪称本轮重跑。88任务中其他63份的最终删除/精简由对应负责agent汇总。

## 逐文件全文阅读清单

行数为本轮修改前正文；它用于记录实际读过的范围，不作为当前文件长度或覆盖测试。

| README | 审前行数 | 处理 |
|---|---:|---|
| `docs/pm/PM00/README.md` | 336 | 全文读取并修订 |
| `docs/pm/PM01/README.md` | 205 | 全文读取并修订 |
| `docs/pm/PM02/README.md` | 298 | 全文读取并修订 |
| `docs/pm/PM03/README.md` | 219 | 全文读取并修订 |
| `docs/pm/PM04/README.md` | 99 | 全文读取并修订 |
| `docs/pm/PM05/README.md` | 109 | 全文读取并修订 |
| `docs/pm/PM06/README.md` | 112 | 全文读取并修订 |
| `docs/pm/PM07/README.md` | 131 | 全文读取并修订 |
| `docs/pm/PM08/README.md` | 182 | 全文读取并修订 |
| `docs/pm/PM09/README.md` | 225 | 全文读取并修订 |
| `docs/pm/PM10/README.md` | 130 | 全文读取并修订 |
| `docs/pm/PM11/README.md` | 101 | 全文读取并修订 |
| `docs/pm/PM12/README.md` | 115 | 全文读取并修订 |
| `docs/pm/PM13/README.md` | 97 | 全文读取并修订 |
| `docs/pm/PM14/README.md` | 100 | 全文读取并修订 |
| `docs/pm/PM15/README.md` | 103 | 全文读取并修订 |
| `docs/pm/PM16/README.md` | 141 | 全文读取并修订 |
| `docs/pm/PM17/README.md` | 103 | 全文读取并修订 |

| 任务正文 | 审前行数 | 最终处理 |
|---|---:|---|
| `docs/pm/PM03/workers/C05-F01-SSH-DIAL-184.md` | 116 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM03/workers/C05-F03-CLOSE-CONNECTION-270.md` | 61 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM05/workers/neutral-ir-foundation.md` | 138 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM06/workers/c14-f01-create-transport-299.md` | 36 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM06/workers/c14-f03-validate-transport-337.md` | 88 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM06/workers/c15-f06-generate-reality-short-id-305.md` | 33 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM07/workers/bundle-contract.md` | 91 | 删除：被current覆盖 |
| `docs/pm/PM07/workers/bundle-core-neutral-correction.md` | 98 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/N04-F01-test-config.md` | 157 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n04-f03-stop-active.md` | 88 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n04-f04-restart-active.md` | 85 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n04-f05-get-runtime-status.md` | 80 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n04-f10-get-xray-boot-id.md` | 110 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n04-f11-read-recent-logs.md` | 97 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n08-f01-inspect-bundle.md` | 113 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM08/workers/n08-f02-validate-bundle-target.md` | 117 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM09/workers/dashboard-summary-read-contract-625.md` | 52 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM10/workers/n05-f02-parse-xray-stat-name.md` | 58 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM10/workers/n05-f03-compute-delta.md` | 51 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM10/workers/n05-f05-compute-node-usage.md` | 56 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM16/workers/dashboard-rest-consumer-629.md` | 76 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM16/workers/web-production-artifact-656.md` | 92 | 保留有效接口与必要证明，删除过时内容 |
| `docs/pm/PM16/workers/web-production-build-653.md` | 98 | 删除：被current覆盖 |
| `docs/pm/PM16/workers/web-production-honesty-623.md` | 59 | 删除：被current覆盖 |
| `docs/pm/PM16/workers/web-scaffold.md` | 58 | 删除：被current覆盖 |

辅助依据：docs/README.md、USER_REQUIREMENTS、PM_INDEX、REVIEW_PROGRESS；DELIVERY相关职责章节；Reference Manifest说明。active function/edges/module-map用于字段、PM/ID/路径映射结构核对，不把程序解析或映射核对说成再次逐个审完全部函数算法。原web/README.md全文88行已迁移修正。

## 验证与余项

- 18 PM Function索引、数量/点数与当前active ownership逐ID核对；最终active为530 Function、1562 points，PM07 18/66、PM08 29/97、PM05 28/71、PM10 42/124；主任务收尾已重核18PM完全一致。
- 当前PM/技术说明/WEB/catalog导航的本地Markdown目标检查；删除对象的current引用同步清理。历史原文中Go泛型 `](` 不是Markdown链接。
- PM与Web文档范围 `git diff --check`通过；全仓最终检查由主任务在并行修改完成后统一运行。
- 原始用户表达由主任务按对话索引保全；本agent不改用户原话，不删业务代码。
