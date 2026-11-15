# 正常 System 参数化受控命令模板 — #2250

## 完整能力目标与 owner

管理员在正常 System 选择明确模板及当前 Node、填写参数，核对最终命令（secret 除外）和实际影响，显式确认后单次执行；原 Tasks 显示真实输出、退出或 unknown，同 DB/key 重开可以回看但不重放。实现、接线、必要可运行材料、PM 独立亲验及文档共同构成完整结果，不以 renderer/helper 或自存文本库代替能力。

唯一 integrating PM 为新 `PM13-2250`，直属稳定 `SUPERVISOR`（实际 `01a1dde8-f89b-7402-8eba-fb03b5975d61`）；PM 对产品实现委任、终验、合并和唯一 Worker 管理负责。全局优先级与跨 owner 范围归 SUP。 [任务 #2250](https://github.com/wcyws/xui/issues/2250) · [领域 #1076](https://github.com/wcyws/xui/issues/1076) · [SUP #1403](https://github.com/wcyws/xui/issues/1403)

assigned `/work/xui/.worktrees/pm13-command-templates-2250`，唯一分支 `codex/pm13-command-templates-2250`，产品基线 `da4532e722b2c494681972da6e52f35eed3fd9e4`。本文件及 README 的派前提交是启动冻结版本，实际 SHA、请求/result、首 turn 与配置在 #2250 和 SUP 原材料登记，不从文件内预填创建事实。新 PM 配置 `gpt-6.1-sol/max`、never/full，使用 capi 自有 HOME/CODEX_HOME；既有主链明确，首段为领域合同/接口核查，采用默认配置。无 helper/Reviewer。

## 本任首有限区间

**范围：** 完整冻结本能力的用户行为、输入输出、直接依赖、实现/文档逐文件候选路径与最小正常证明；先实际调用最不确定的参数渲染/消费接口，核真实运行条件。首段仅做合同与接口核查，不是产品实施授权。

**结束条件：** 交回首份完整冻结与实际接口结果 checkpoint（或首个真实反证/必需依赖），说明已证、未证、剩余 owner、下一有限区间建议；SUP 在处理 turn 高层核并明确同能力下一段或唯一同任务接续。目标未完成，不 report delivered，不自动进入 Worker 实现或正常运行。

**提前反思：** 范围/权限/资源扩大、完整合同或 ownership 冲突、重要反证、证明材料明显增长、理解漂移/上下文承压。按 DELIVERY 三项依据反思；当前段无冲突的独立工作继续，不能用旧验收或父任务未完无限延长本任。

## 本 Role 用户要求摘要与必读来源

复用是实现选择最高优先：先理解现 XUI/Reference 源码并直接调用或必要移植，只做需求要求的差异；禁止第二执行平台、空 schema/fake provider 和无需求兜底。普通技术自主择优；合同未列每行实现不构成用户审批门槛。真正改变业务、未授权业务删除或跨 owner 冲突才以具体来源/差异/影响交 SUP。保留失败，不能改变封存期望或从输出反造期望。

按 `docs/README.md` 唯一链、USER_REQUIREMENTS、DELIVERY、PM_INDEX→本 PM README 与本文件启动；消息与生命周期取 WORKFLOW 的报告、管理者、创建/交接适用章节，Git 取 GITHUB。首次状态确认原任务、实际 cwd/branch/HEAD、配置、允许路径及本任区间。

完整适用产品正文：PRODUCT 的产品定义、Controller 运行、P0、Task 列表 API ownership、Agent 配置、两层限制/清零、非目标和不可违反边界；ARCHITECTURE 总体（含完整 System 装配单元）、垂直领域/共享内核/适配注册及依赖方向。Function 正文按 catalog 导航核 `C25-F10`、`C25-F11`、`C29-F13`、`C02-F01/F53`、`C05-F04/F05`、`N02-F19/N11-F09/N12-F01` 与实际 Task/Node 注册的直接依赖；API_COMMANDS 的 command-templates 路由、system.command 和原 Task/commands 语义。只取必要完整单元，不递归全 PM 或历史。

现有 #2235 的中心状态/正常 System/直接调用章节、#2041 的完整产品输入执行结果及直接依赖按版本复用；不恢复 accepted PM/W。上级完整选题/源码读取与保全依据为 `/work/xui/.local/supervisor-independent-capability-20261106/manual-resume-20261115/sup4142-closeout/capability-decision.md`，最新有效比较的旧前提已逐项说明，无需再全局重选。

## 必须冻结的完整合同及真实接点

1. `C25-F10 RunCommandTemplate(nodeID, templateID, params)` 的明确受控模板来源、可供用户选择的完整最小有用范围、参数定义/值、渲染及 secret 除外的最终显示。不得把 #2235 任意自存文本记录改名冒参数化 provider，也不能把本地测试 printf 示例冒正式产品目录。先按既定 System 需求和成熟模式核具体范围，原位说明采用/不采用的实际原因；本首合同须回答清楚，不能留给 Worker 猜业务。
2. 输入从正常页面经明确模板 ID/params、当前 Node/原认证到一次 Task 的真实生产调用链。选择、参数编辑、重新读取、Cancel、source/Node 换代需和原 System 的明确确认/共享 pending 相容；Cancel 零执行，202 仅接受。只核本新增的关键行为，不重做原八操作全部矩阵。
3. `API_COMMANDS` 规定中心解析模板后复用 `system.command`，当前 `N02-F19/N11-F09` 没有实际实现；C25-F10 当前 calls 又指向共享 C05-F05。必须核该约定的适用来源与真实依赖，不把缺实现说成已接，不静默删约定。若需必要 Node 适配/注册，它属于完整结果的候选路径与同一 PM 集成责任；任何实际跨域冲突先交 SUP，首段不改生产源。
4. 原 `CustomCommandService` 实际将完整 command 写入 Task payload，再经一次性 admission/单 Dispatcher/共享 RunStream/原 UTF-8 双流持久日志。secret 模板不能直接套该明文持久路径。按完整合同确定执行原值、可显示/可存的结果、必要输出边界和失败语义；不套通用秘密平台，不新增与本次参数无关的安全专项，不隐式缩减原 F11 行为。
5. Task 接受、真实执行/退出、输出完整性、持久结果与未知各自有来源；旧未完授权不重放，网页关闭不伪称取消后台。模板执行不改独立 Draft/Binding/A-B/history/host trust，可能影响实际系统的命令必须有准确目标和影响确认。最终行为、状态保全及同库重开的证明由完整产品链交付，不从原接口 PASS 推断。

原 XUI 直接复用候选：`systemops/custom_command.go`/`custom_command_output.go`、原 Task/Dispatcher/Feedback、共享 sshtransport、`httpapi/systemops/custom_command.go`/common、`app/controller.go`、`httpapi/router.go`、`SystemPage.tsx`/`CustomCommandPanel.tsx` 与 REST/Tasks。所有调用必须实际核到定义、注册和 consumer，不能只列路径。

## 首实际接口与后续最小证明

PM 在自己的 `.local/command-templates/` 用新的普通公开 literal 和事先独立预期，实际调用所选成熟渲染接口、真实本地 shell 或必要原 SQLite 接口，证明参数进入命令/实际消费及显示边界；按最不确定处择最小调用。原样记录第一个结果/反证，source-only、局部接口、完整 normal 分开。可以自行准备假名/公开 dummy secret 测试值，不读任何历史私料或凭据；不得用 fake/no-op 执行器替代实际消费。

首次明确反证保原交 checkpoint；不要反复改输入/期望凑通过。必要本地依赖允许，版本/pin和实际来源记录；若必须增加环境/运行规模，先交所缺接口/owner/下一动作，不在首段擅自扩成远端或正常 UI 运行。

首 checkpoint 同时交：未来精确产品/可运行材料/文档路径和 catalog 字段候选、W 一体化结果与 PM 预先不同输入独立亲验安排。最终最小正常证明必须含正常嵌入 SPA 选择模板/参数/安全显示、Cancel 零执行、明确 Confirm 一次原 Task→真实 Node 消费、原日志/真实退出或 unknown、同 DB/key 新 Controller/browser 回看不重放及必要状态保持。材料随实现/接线交付；不另建测试专项，不复制旧全部业务矩阵。

## 首段允许路径、单写者与保全

PM 可写本 task、`docs/pm/PM13/README.md` 本题 current/索引、`docs/pm/PM13/REFERENCE_NOTES.md` 本题来源，以及 assigned `.local/command-templates/`；可在本分支提交/推送这些文档并更新 #2250/#1076 本题段。首段产品代码、shared current/catalog、依赖清单均只读；未来路径必须逐文件核实际存在/新增及用途，由首 checkpoint 交 SUP 定界。原 accepted 任务文件不修改。

不创建 Worker/Reviewer/helper，不产品 PR/merge，不运行 Controller/browser/normal/SSH/VM/NAS。本段没有远端 writer 转移；VM23 仍稳定 SUP custody、writer=null；VM22/NAS及已有服务不动。全部旧新树/ref/bundle/cache/正常失败根、原 seals/author/oracle/DB-WAL-key-config/原截图原址保留，旧个人私料例外不继承。每条 Git 关闭 `gc.auto` 和 `maintenance.auto`，无 prune/clean/gc/ref修删/目录回收。

初始模板未实现、未终验，尚无 Worker/PR；无获准未完成债。首结果用 checkpoint 保完整目标和下一段建议，事项按原 role-mailbox 处理，不拿普通准备或父级回执当产品验收。
