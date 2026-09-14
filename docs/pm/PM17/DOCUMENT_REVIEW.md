# PM17 文档复查

[本次任务 #1306](https://github.com/wcyws/xui/issues/1306) / [总任务 #1303](https://github.com/wcyws/xui/issues/1303) / [领域 tracking #1253](https://github.com/wcyws/xui/issues/1253)。基线 `4fe503f2d6766d3b5bb7c873f14911e813565163`，2026-09-14。仅修改 PM17 文档，没有产品开发或 Worker。

## 逐份全文范围与修订

下表为修改前完整行范围，合计 10 份、807 行；不是抽样或仅扫描标题。保留接口、Reference 实读取舍、最小验证和固定验收证据，直接删除已结束启动/等待/提交/停止指令，没有搬入历史快照。

| 文件 | 全文范围 | 修订 |
|---|---:|---|
| [README](README.md) | 1–218 | 修正 GET 已实际消费，更新本次文档任务与 tracking、复查索引，删除过期 Zcode 原因 |
| [F21](workers/c01-f21-persistent-draft.md) | 1–112 | 删除旧启动/当前执行快照；修正 RawPatch 初始 JSON null 和已实现 F06 消费；保留六级 exact heads/base、保全包与生产 migration 特许证据 |
| [F22](workers/c01-f22-save-draft.md) | 1–56 | 删除派遣/待提交指令；更新同事务编译消费状态；保留 Save/版本/错误/保全合同 |
| [F17](workers/c02-f17-get-draft-http.md) | 1–45 | 删除旧恢复/待提交及已解决 decoder 边修复指令；纠正注入测试被称真实 F21/F08 的范围，补独立验收及 #1296 生产证据 |
| [F18](workers/c02-f18-patch-draft-http.md) | 1–65 | 删除启动/待验收指令；修正 #1280 真实 router/app 消费；保留四组 presence/版本/HTTP 验证 |
| [F20](workers/c02-f20-compile-draft-http.md) | 1–64 | 删除旧派遣及允许路径清单；修正 #1286 生产消费；区分 Reference 实读 commit 与 manifest null pin |
| [F01](workers/c10-f01-get-or-create-draft.md) | 1–50 | 删除启动/停止指令；改为 F17/#1296 已消费，保留非原子初始化边界 |
| [F02](workers/c10-f02-patch-draft.md) | 1–65 | 删除旧启动/提交指令；明确 F18/#1280 已消费，其余规划 caller 不冒充实现 |
| [F03](workers/c10-f03-replace-draft.md) | 1–55 | 删除旧启动/收口待办；保留 caller 显式目标/版本及尚未接入的三条规划 |
| [F06](workers/c10-f06-compile-preview.md) | 1–77 | 删除旧停止、#291/#1265 待验收及派遣段；更新 F20/#1286 和 F01/F02/F03 已交付状态；保留原子冻结/身份投影/Profile 缺口 |

## 事实对照与验证边界

- 全文读取本领域生产实现：domain drafts 的 types/document/get/patch/replace/preview，store drafts 的 repository/save/get，HTTP drafts 的 get/handler/compile，以及 migration drafts/migrations.go。实际 Get→F21/F08、Patch→F21/F22、Replace→F22、Preview 同 tx→BuildNodeIR→CompileNode 与文档一致。
- 局部读取 `app/controller.go` 的 BuildController 装配和 `httpapi/router.go` 三条 Draft 注册，核对 #1280/#1286/#1296 fresh MERGED metadata；GET/PATCH/compile 已在真实 Controller 使用同库 repository/transactor。F03 的生产符号搜索仅命中其定义，保留三个未接入 caller 的规划。
- 产品合同按 USER_REQUIREMENTS 全文及 PRODUCT 的高级配置身份、中心保存与节点应用段对照。没有以当前无实现为由删除 Revision、Push、Agent writer 或其他编辑规划。
- catalog 仅定向读取九个已交付 Function 的完整合同段、相关 API 段、CSV 行及直接调用边，读取 catalog 导航与 3x-ui manifest 段；没有声称全 catalog 或全产品审查。F17 Calls/edges 已无 DecodeJSON；3x-ui pinned_commit 仍为 null，2730e4d 是实读证据。
- 旧 Reference 源码与历史测试本轮未重新执行；保留其固定 commit、读取位置、采用/拒绝理由及验收链接，不把旧 PASS 当本轮运行结果。文档验证采用全文 diff、自有链接/锚点、纯文档路径及保全 ref 检查，不重跑无关产品测试。

## 跨域交接与剩余边界

发现 `docs/catalog/FUNCTION_CONTRACTS.md` 基线行 1397（F18）、1429（F20）、3446（F02）、3509（F06）仍称生产装配留后继；应分别与 #1280、#1286 的实际消费一致，仍未实现的其他 caller/Push/Revision/Agent writer 继续保留。已报 Supervisor，由 Reviewer [#1307](https://github.com/wcyws/xui/issues/1307) 修正，并核对 CSV 对应 state_contract；不在本 PR 越权修改。

领域尚存的真实产品缺口见 README；本轮不开发产品、不重接已验收 mirror、不新建 Reference。六个 `refs/pm17-preserve/pr-*`、`/tmp/xui-pm17-f21-preservation` 与旧 stack 保持保全，不作恢复、rebase 或清理。

本次本地检查：PM17 出入站相对链接及锚点 54 项通过，`git diff --check` 通过；所有变更均在 `docs/pm/PM17/**`。六个保全 refs 与启动 exact heads 一致。最终 PR head、merge、分支与工作区终态由本次 Issue/领域 tracking 的最终回执记录。
