# PM05 文档复查 #1305

日期：2026-09-14；基线 `4fe503f2d6766d3b5bb7c873f14911e813565163`。领域 [Issue #1305](https://github.com/wcyws/xui/issues/1305) / [PR #1309](https://github.com/wcyws/xui/pull/1309)，父任务 [#1303](https://github.com/wcyws/xui/issues/1303)，[tracking #22](https://github.com/wcyws/xui/issues/22)。本轮仅修改 `docs/pm/PM05/**`，功能增量为零。

## 实际全文范围与修订

下表每份均在基线版本逐行阅读全文；修订后再全文回读。行数用于界定实际范围，不表示产品覆盖率。扫描只用于定位。

| 文档 | 基线实际阅读 | 修订/保留 |
|---|---|---|
| [README.md](README.md) | 全文1–134 | 修正持久预览、身份冻结、metadata与compiler消费；删除旧起步/Session状态；Reference规则引用requirements；补全任务索引。 |
| [workers/C11-F04.md](workers/C11-F04.md) | 全文1–72 | 删除独立旧启动/权限段；保留完整聚合合同、Reference与固定head验证，确认持久预览consumer。 |
| [workers/C11-F07.md](workers/C11-F07.md) | 全文1–54 | 删除旧启动/权限/生命周期和重复验证指令；修正C17-F07真实生产调用，保留RFC7396与UseNumber合同。 |
| [workers/c12-f08-validate-inbound-combination-860.md](workers/c12-f08-validate-inbound-combination-860.md) | 全文1–126 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c12-f09-build-vless-inbound-ir-863.md](workers/c12-f09-build-vless-inbound-ir-863.md) | 全文1–142 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c12-f10-build-hysteria2-inbound-ir-866.md](workers/c12-f10-build-hysteria2-inbound-ir-866.md) | 全文1–134 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f05-build-freedom-outbound-ir-915.md](workers/c13-f05-build-freedom-outbound-ir-915.md) | 全文1–171 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f06-build-vless-outbound-ir-1016.md](workers/c13-f06-build-vless-outbound-ir-1016.md) | 全文1–74 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 同步后续Encryption/Flow合同，删除强制root及/root；保留内部service UUID边界。 |
| [workers/c13-f07-build-hysteria2-outbound-ir-933.md](workers/c13-f07-build-hysteria2-outbound-ir-933.md) | 全文1–177 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f08-build-wireguard-outbound-ir-939.md](workers/c13-f08-build-wireguard-outbound-ir-939.md) | 全文1–190 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 保留Interface/Workers，精确记录当前compiler不输出的边界并上报。 |
| [workers/c13-f09-build-socks-outbound-ir-942.md](workers/c13-f09-build-socks-outbound-ir-942.md) | 全文1–96 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f10-build-http-outbound-ir-945.md](workers/c13-f10-build-http-outbound-ir-945.md) | 全文1–122 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f11-build-blackhole-outbound-ir-920.md](workers/c13-f11-build-blackhole-outbound-ir-920.md) | 全文1–182 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/c13-f12-validate-outbound-combination-910.md](workers/c13-f12-validate-outbound-combination-910.md) | 全文1–183 | 删除旧启动、环境、等待、过时状态与重复执行段；保留具体协议/字段/错误、Reference与固定提交验证。 |
| [workers/inbound-advanced-stream-carrier-1071.md](workers/inbound-advanced-stream-carrier-1071.md) | 全文1–23 | 未来C11-F04/F02替换为已接入；保留advanced carrier与nil/empty证据。 |
| [workers/neutral-ir-foundation.md](workers/neutral-ir-foundation.md) | 全文1–14 | 全文核对；有效neutral合同与必要验证保留，无需修改。 |
| [workers/outbound-typed-carrier-1087.md](workers/outbound-typed-carrier-1087.md) | 全文1–24 | 删除下游等待rebase指令，确认F04/F03/F01消费；保留Encryption/Flow及advanced字段。 |

## 对照证据与边界

- 启动current全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE索引、archive索引、PM_INDEX、DELIVERY、GITHUB、ZCODE_COLLABORATION、STATUS、PRODUCT与catalog/README。未通读archive原文；本轮不改用户裁决。
- 领域源码全文：`internal/xraymodel/node.go`，`inbound/{inbound,vless,hysteria2}.go`，`outbound/{outbound,freedom,vless,hysteria2,wireguard,socks,http,blackhole}.go`，`ir/merge_raw_patch.go`。实际确认两入站/七出站builder与validator链、KindNone、VLESS内部身份和后续Encryption/Flow；未对全产品或全部测试作代码审核。
- 生产consumer全文：`internal/controller/drafts/preview.go`、`internal/xraymodel/compiler/compile_node.go`。局部读：`app/controller.go:90–122` 的真实repository/transactor装配；`compiler/apply_raw_patch.go:32–88` 的merge与最终检查入口；`compiler/outbounds.go:101–164,398–423` 的VLESS及WireGuard映射。其他compiler函数仅定位调用；不冒称compiler全包全文审查。
- Neutral基础源码仅按接口/函数定位及 `fingerprint.go:308–335` 的UseNumber局部核对；既有测试证据保留原提交来源，未重跑旧测试矩阵或重新校验外部Reference源码。Reference commit/文件与采用边界是保留的交付证据，不是本轮新增Reference调查。
- Catalog局部：PM05的28个Function完整合同段、CSV对应的input/output/calls/called_by/implementation_rule字段、相关C10-F06/C17调用边；API_COMMANDS的draft compile路由及106–110附近合同。未实现的C11-F06/C12-F01–F06/C13-F01–F04仍保留规划，不凭源码缺失删除。
- 真实链为持久Draft/PM04同tx读取→协议身份与独立统计身份投影→BuildNodeIR→CompileNode；patch存在时→ApplyRawPatch→MergeRawPatch→最终身份/API/统计检查。预览不保存、不Push。#1264/#1286为独立交付来源，不将helper验证冒充端到端验收。

## 跨域精确交接

Supervisor已确认接管；本领域不越权修改：

1. `docs/catalog/FUNCTION_CONTRACTS.md:3509` C10-F06 State/side effect 与 `active_function_ownership.csv:220` state_contract 仍写preview生产装配留后继；应按真实 `app/controller.go:110`、API_COMMANDS:110和PR #1286删除该过时状态，保留Push/Revision/Agent writer缺口。已由PM17交Reviewer #1307处理。
2. `docs/pm/PM06/workers/C17-F03.md`（全文已读）未列WireGuard的中性字段限制；当前 `compiler/outbounds.go:398–423` 不输出Interface/Workers。PM05继续保留typed字段与原Reference证据，建议consumer文档明确不输出边界；不以文档修复决定新产品行为。Supervisor已纳入后续PM06领域复核。

本领域全部原有17份文档已处理；本报告为新增实际覆盖记录。跨域事项由Supervisor接管，不计作已修改或全局清理完成；真实Profile来源、Agent同源配置与Push/Apply缺口保留。

## 本轮验证

人工对照全文与真实调用、检查删除内容不含用户原文或独有必要Reference/验证证据；本地63个Markdown链接/锚点通过，README索引覆盖16份任务；`git diff --check`和纯文档路径检查通过。产品未修改，不运行无关产品测试。正式review、merge及分支/工作区终态以本任务Issue/PR和tracking最终回执为准。
