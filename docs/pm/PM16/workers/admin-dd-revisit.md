# 已有节点从 DD 恢复记录回访并应用仅密钥登录

[原任务 #2342](https://github.com/wcyws/xui/issues/2342#issuecomment-7365852536) · [交付 #2370](https://github.com/wcyws/xui/issues/2370)。C29-F02 NodesPage、C29-F17 TasksPage。以 3d866008 的现有节点清单与密码策略为入口。用户 12-02 要求凡已接入者统一关闭密码登录；12-01 的最终整站安装/发行归 #2357。沿 docs/README.md 唯一启动链、PM16 README 当前目标、PRODUCT 产品定义/Controller 运行与交付/Node 修改、ARCHITECTURE 的 DD 与 SSH、admin-node-onboarding 的已交合同。原话与主管确认见 #2342 的 7365852536、7339287452、#2330 的 7306582146。

唯一 W16-2370 直属 PM16-2342，在 /work/xui/.worktrees/w16-dd-revisit-2370 的 detached 合同提交工作，原产品分支及 PR 归 PM。Worker 交原中心完成 DD 的真实结果经现有「已有节点」GET、明确 POST、原 Task、重开读回的接线及能从真实接口准备/验证的最小运行材料。分别展示或保留可核对的成功 DD 任务、原根及显式继续、Node、实际管理安装 Task/Plan 与远端标记。只读访问不执行，不能通过端点或猜测认领；保留旧接入、手工安装、下载继续、旧数据和首次失败。复用已有源、服务及校验，正常来源独立密钥新连接、确认恢复通道、明确应用和新连接读回已仅密钥。跨来源陈旧结果不能授权错误的安装。回执/截图去除私料。按实际调用验证最不确定关系，记录复用文件、行或符号与结果。

仅本段所需 internal/controller/bootstrap 的已有密码策略及直接 service 输入、app/controller.go 的对应装配、dd 公开结果投影、web/src/features/nodes 的已有节点管理成员、web/src/api 的对应类型与 REST 校验、直接关联测试、本文实现/验证。需其他共享成员向 PM 说明具体位置和原因；原有业务删除遵守用户规定。PM 负责亲自独验双宽正常操作、自己的中心与配对、真实来宾、远端标记与独立恢复、合并还权。Worker 只使用自己的本地资料，不访问来宾、NAS、其他中心/旧私料或 PM 验证凭据。不得编造现场 Task 来作为真实 DD 证明。当前产品来源仅认首次接入/下载继续、手工安装；参考现有 DD root 与 restore/final verification 及生产 BuildReinstallPlan，确认真正落盘标记归属。

首轮用 Astra 6.2 medium，因为需核对 DD 跨域来源和安装归属。基线为本合同冻结提交。使用 capi 自有环境，原 /work/xui 项目 role-mailbox/state.sqlite3（.local/role-mailbox），启动核实际配置/turn/列表/cwd，status 报 PM；首次真实接线证据 checkpoint，交完整 commit 与可运行材料、真实限制、归还单写后 delivered，自然结束。本任即上述产品结果，来源/远端归属变更、共享路径、上下文压力或缺现场须核区间，仅停依赖项并向 PM 报告。无获准欠债。不开辅助 Role。

## 实现和本地验证

从节点清单打开该机的连接页，可打开成功的 DD 恢复任务，展开「核对 DD 安装来源」回看根任务、显式继续所依据的上一个任务、安装执行者及计划。「核验并关闭 SSH 密码登录」才提交操作。完成后重开这台机器，从本次策略任务读取密钥、恢复检查、密码策略及实际核对过的远端标记。

- `dd.PasswordPolicySource` 从该中心同一 Node 的公开 Task 读取成功 DD、最终系统、还原及最终观察，沿 previous 找回原根。按 `dd.execute` 相同的次序取普通安装、下载继续或已有 Core 确认的有效安装回执。实际计划取该次 bootstrap 结果。下载继续与确认可有各自的执行 Task；`ExecutePlan` 将原 bootstrap 步骤 ID 送给 `bootstrap-managed`，`ConfirmExistingCore` 核原 root 的标记。节点端 `install.BeginBootstrap` 在重试时保留原安装归属。
- `BuildController` 把上述只读投影接入既有 `PasswordPolicy`。服务选当前来源，策略历史按该来源 ID 关联；旧来源的策略 ID 不能提交到新安装。明确 POST 后，`HandlePasswordPolicy` 经受信主机的新 SSH 会话读取原 `bootstrap-input.json`，核 Node、实际安装 Task 和 Plan，再调用原 `applyPasswordPolicy` 检查恢复通道、按需收紧并从另一新连接核对。策略结果保存安全三字段。已有节点页继续使用 `SavedPasswordPolicy`、`ManagedReceipt` 和原 Task 详情。
- Worker 用自选 Node ID `w16-2370-local-only` 和 `127.0.0.1:10085` 实际调用生产 `BuildReinstallPlan` 与默认 GitHub resolver。配对 `v0.1.7-pm07.3 / Xray 26.11.9` 解析得到 release `464488889`、程序 `71905d50`、元数据 `91168670`、计划 `b82353ec48e2d256133905ace0ca68b1af02636316ca05a42fe5e1e3d1392707`。此为只读解析，本地计划不供现场代填。
- `TestRevisitManagedKeyOnlyNode` 使用独立临时 SQLite 的公开结果样本、生产路由、Node 安装标记实际写入器和 loopback SSH。手动来源及 DD 显式继续均通过；跨来源旧 POST 返回 409，错误远端标记使原策略任务停在 policy_state，收紧命令次数为零。正确标记经三次新公钥握手，返回 key=verified、recovery=verified、password=disabled。本地对端本已仅密钥，远端命令由测试服务处理。首次搭建隔离文件系统漏建 /run，安装锁报 ENOENT，在补齐临时目录后通过。需要旧私有 Source 或专用 Core overlay 的既有 DD 测试跳过，未作为本题证据。
- 本地生产 Web 构建、NodesPage、TasksPage、既有下载继续及并发策略测试通过。390px Chromium 实际点击一次，关闭页面后从新浏览器上下文重开同一节点、同一策略任务，核实持久结果及标记。本地使用测试 DD 历史。来宾正常 DD、实际 sshd 收紧、机外恢复与双宽实机结果归 PM。

## PM 正常入口与可运行材料

PM 在自有配对中心通过节点「运维」→「重装节点系统」，用本场已核的整盘、Debian 版本、Xray/Node 正式配对和 API 地址取得根 Task ID。若原任务要求确认新主机钥，从机外核对并在「节点」确认，再新测 SSH，从原 DD 任务显式继续。保留原失败。成功时在该 Task 的原始数据核同 Node、安装 ID、restore.installed、verification；从有效的管理安装回执取 plan_id，现场另核 /var/lib/xui/bootstrap-input.json 的 node_id/task_id/plan_id。根、成功任务及安装归属可分别核对。只有已实际完成恢复的本中心记录才能作本场输入。

在有 Node 和 Playwright 的客户端运行下面的浏览器材料。CENTER 为该中心 URL，PW_MODULE 是本机 Playwright 的 index.mjs 绝对路径，NODE、DD_SUCCESS、DD_ROOT 和 PLAN 来自本场已核事实，WIDTH 是本次视口宽度（如 1440 或 390）。**每次运行都会在该机明确提交一次密码策略。** 脚本先输出所接受的 Task ID，重开页面核对后输出结果。若中途停下，先在原页面或按该 ID 读取实际状态。

```sh
node web/tests/dd-password-policy.browser.mjs "$CENTER" "$PW_MODULE" "$NODE" "$DD_SUCCESS" "$DD_ROOT" "$PLAN" "$WIDTH"
```

本地可用同一脚本复查隔离样本。在当前工作树安装 Web 依赖并构建后运行：

```sh
npm --prefix web ci
npm --prefix web run build
XUI_RECOVERY_PLAYWRIGHT="$PW_MODULE" go test ./internal/controller/app -run 'TestRevisitManagedKeyOnlyNode/dd-resume$' -count=1
go test ./internal/controller/app -run 'TestRevisitManagedKeyOnlyNode|TestPasswordPolicyOriginalReceiptAndConcurrentAdmission|TestOnboardingDownloadRecovery' -count=1
```

本任交回点为提交此接线及浏览器材料，产品代码单写交回 PM16-2342。现场自有恢复、双宽独验、集成及验收由 PM 接续，最终同版安装和发行归 #2357。

## PM 独立实机验收

在新中心和新配对上，从现有节点清单选择本次接入的 Node `b177c4401a2e01b7c7669e1722dc2821`。原机外关机快照已实际还原、冷启和复连。以本次管理钥进行正式安装，安装 Task `827d4903b9672f34dd14f9605b002669`、远端标记与生产计划相符。新库首次 Push 缺节点额度策略，返回 NOT_FOUND；设置本场节点及成员策略后重新核对再提交，原 Push `a2f69653d2fadbaf4f49e31a3b4bf421` 已应用修订 `ef6e887cf0e198b4c7b08a100568d237`。[取件与原中心输入](https://github.com/wcyws/xui/issues/2370#issuecomment-7366156895)

在中文「DD 重装」核对唯一启动盘 /dev/vda、Debian 12、Xray 26.11.9 和节点发行 v0.1.7-pm07.3。取消产生零次提交；明确确认一次，根 Task `0d7c1d551372b4c384c9d8cf35ee57b0` 完成备份、最终冻结、准备和重启，因 SSH 主机身份变化实际停在 40%。保留原失败及安装器阶段的 409。机外在最终持久根读取 Debian 12.15、boot `2fbbc8f0-8987-4a1b-8f31-1519ec5aa7bc`、安装 ID `53b4f3a4e03320d35c561510f9c09dcd`、同 Node 和最终主机公钥。PM 独立固定公钥复连，从该节点页核对最终四字段并确认，再新建 SSH 测试成功。回到原根显式继续一次，得到 `cd59e5590e2b2e834d1119134d782dc2`，最终 complete/100；六阶段完成，恢复回执和独立运行观察对应原业务修订。[原 DD 实况](https://github.com/wcyws/xui/issues/2370#issuecomment-7366596359)

从节点清单点回这台机器，展开「核对 DD 安装来源」。成功来源为续 Task，远端实际安装标记的 Task 为原 DD 根，计划为 `27d20bc725fbf6f950134ba470d92419b24f67f7bba000595d637f864ff6df55`。1440px 明确执行一次，策略 Task `cce51d7da34424b427e7aed202eed552` 返回 succeeded/100，持久回执保存源续 Task 及实读的 Node/安装 Task/Plan，管理钥与恢复检查均 verified、密码 disabled。1440px 和 390px 新浏览器各从节点清单重开该机及原策略 Task，实际显示和 GET 回执一致，两次只读均为零策略提交。[桌面核对](admin-dd-revisit/desktop-source.png) · [手机重开](admin-dd-revisit/mobile-result.png)

本场安装器按管理公钥安装，最终系统原已仅允许公钥。产品完成已存管理钥和恢复会话检查、独立新连接读回。PM 另以该钥新连接为 UID 0，核 sshd 实际配置公钥 yes、密码和键盘交互 no；禁用公钥的独立连接被拒，服务器仅提供 publickey。已启用口令时的收紧沿用原策略执行器及既有验收。本场实际验证的行为是已仅密钥的 DD 节点回访。机外 VMM 与冷快照归主管，真实来宾验证于本次检查后交回。
