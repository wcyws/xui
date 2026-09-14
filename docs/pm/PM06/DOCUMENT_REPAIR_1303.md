# PM06 第二轮文档补漏

2026-09-14；总 [Issue #1303](https://github.com/wcyws/xui/issues/1303) / [PR #1304](https://github.com/wcyws/xui/pull/1304)。基线 `384a1c6a1b0bf27955ec205e5754f585479a5457`；按本次授权在 `/work/xui` 的 `codex/docs-repair-1303` 串行修改，仅涉及 `docs/pm/PM06/**`。

## 修订与证据

- [C17-F03](workers/C17-F03.md#wireguard-neutral-and-output-boundary) 补齐 WireGuard 字段映射：neutral `Interface`/`Workers` 保留，renderer 不输出。删除笼统的无已知缺口结论；说明原七协议测试没有为这两个字段赋值，不能作为其输出支持证明。同步 [C17-F01](workers/c17-f01-compile-node.md) 和 [README](README.md) 引用。
- [C17-F04](workers/c17-f04-compile-minimal-routing.md) 删除旧 docs-only 分支收口句，改为已核对的 PR #855 合并提交；保留初始 head 和独有验证。
- [C14-F04](workers/C14-F04.md) 和 [C14-F05](workers/c14-f05-render-xhttp-settings-869.md) 删除免读 Reference 的旧指令，引用现行 Reference 规则；保留实际接口与交付验证。
- PM17 的持久 `WireGuard` carrier → BuildNodeIR → BuildWireGuardOutboundIR → CompileNode → CompileOutbounds 链确已存在。字段保留不等于输出支持；本轮没有删除字段、指定新业务行为或补产品实现。

## 本次实际阅读范围

- 启动链全文：docs/README、USER_REQUIREMENTS、USER_DIALOGUE 索引、archive 索引、PM_INDEX、PM06 README；完整读取 DELIVERY、GITHUB、ZCODE_COLLABORATION。另全文读第二轮用户原文 `archive/2026-09-14_USER_DOCUMENT_REPAIR_ROUND2.md`；PRODUCT 仅定向读第 28–100 行的 P0、高级配置、中心保存/应用和 Core 边界。
- PM06 全文复读 README 与 13 份任务：现存全部 9 份 C17 任务（F01–F08、F10），以及 C16-F01、C16-F03、C14-F04、C14-F05。搜索其余任务的消费/等待/启动措辞仅用于定位，不算全文审查。
- PM05 全文读 [C13-F08](../PM05/workers/c13-f08-build-wireguard-outbound-ir-939.md) 与 [第二轮报告](../PM05/DOCUMENT_REVIEW_1305.md)。其余 PM05 任务、本轮其他 PM 文档未全文复读。
- 当前源码全文读：`internal/xraymodel/outbound/wireguard.go`、`internal/xraymodel/compiler/outbounds.go`、`internal/xraymodel/node.go`、`internal/xraymodel/compiler/compile_node.go`、`internal/controller/drafts/preview.go`。局部读：`outbound/freedom.go:20–65` typed carrier；`drafts/types.go:45–70` 持久 carrier；`compiler/outbounds_test.go:120–160,275–315,390–430` WireGuard 映射、隔离与 fixture。未审查整个 compiler 或全部测试。
- Reference 本次从官方固定 commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 全文读取 `infra/conf/wireguard.go`、`proxy/wireguard/config.proto`，确认均无 `Interface`/`Workers`，不将 `noKernelTun` 当替代映射。历史 Workers 删除提交及旧验证沿用 PM05 已记录证据，本次未重新考证；没有新增 Reference manifest ID。

## 沿用、未读与剩余

上一轮 [#1299 / #1301](https://github.com/wcyws/xui/pull/1301) 的 32 任务加 README 全文阅读和 30 文件修订记录，沿用 [tracking 回执](https://github.com/wcyws/xui/issues/298#issuecomment-5661177398)，不重复交付。本轮现存 31 份任务中另 18 份未重新全文阅读；既有 Reference、产品验收及 GET/PATCH/HTTP 装配证据未重跑。当前复读范围未发现需继续删除的旧 Role 停止/等待指令，不代表全领域或全仓再次清理完成。

PM05 已保留相同字段边界，其报告中的 PM06 consumer 文档遗漏由本次补齐；没有新增跨域文档修改请求。若未来要求两个 neutral hint 影响目标 Core，须另有明确产品合同和实现，不能从本次文档修订推导。真实 Profile、Agent 同源传写、资格、revision/Bundle/Push/Apply 与中心确认缺口仍按 [下游交接](README.md#下游交接)保留；这些能力不在本次修复范围。

## 验证与执行边界

修订内容按上述源码、固定 Reference 和原 PR 事实人工核对；PM06 共 72 个本地链接（含 12 个锚点）通过，README 索引覆盖现存 31 份任务；无旧交接链接，diff-check 和本次 7 条文档路径允许范围通过。未修改产品代码，未运行产品测试；既有测试 PASS 均仍指其原交付。提交与推送回执写在 #1303，总 PR 的合并由 Supervisor 收口。

当前环境核验：用户 `capi`，自有 `/home/capi`、`/home/capi/.codex`、config/auth；GH `wcyws`，sudo 可用；实际 `gpt-6-astra / medium / danger-full-access / never`，provider `xingyun`。本次未创建 Worker、subagent、Issue、branch 或 PR。

Zcode: none（本次仅修既有文档，未新增已接受 Reference manifest ID，#287 Reserve 未触发；#291 / #1265 已验收关闭/合并，不重复接管，也无新 Function 投递）。
