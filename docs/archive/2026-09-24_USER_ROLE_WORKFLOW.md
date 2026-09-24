# 独立会话与工作树工作方式替换

## 用户原文

```text
本项目的role模型要求新建对话/工作树, 各角色分工合作, 目前遇到了一些问题, 你尝试一下新建角色, 在不同工作树用不同对话窗口工作. 具体你可以读文档
```

完成机制试验后，用户继续要求：

```text
不需要了,  只要摸索出一套可用的方式即可. 能完全顶替前面的工作方式&#x20;
接下来同步所有文档/规则到最新的工作方式, 请注意文档同步规矩(自己先读规矩, 再去动文档)
```

## 采用范围

用户接受可用的正式 Role 工作链并要求更新相关项目文档；不再为桌面表现继续创建试验任务。以现有
App Server、创建者预分配 Git 工作树、独立持久 thread、原会话通信/续跑和真实回执，替换对桌面创建
入口、App 自动工作树及界面权限按钮的依赖。职责/模型/并发仍只认 DELIVERY，文档同步仍按 GITHUB。
不修改产品合同、用户级配置/记忆、其他项目或历史原文，不把自动弹出系统窗口作为正式工作前提。

## 本次实际证据

- 协调任务 `01a0d17f-4794-7db0-8352-911e629097b3`。当时 CLI/daemon 均为 0.156.1，现有 daemon
  可通过当前用户自己的 Unix 控制 socket 上的 WebSocket 连接；使用 initialize/initialized 后调用
  thread/start、thread/name/set、turn/start，没有启动另一套后台服务。
- PM `01a0d182-3092-7eb3-a4a1-599161cef0a2`，标题“XUI PM：角色协作验证”，Sol/max；项目相对工作树
  `.worktrees/role-probe-pm-20260924`，分支 `codex/role-probe-pm-20260924`。
- 该 PM 创建唯一 Worker `01a0d184-49dd-7203-b193-e42491bb636a`，标题“XUI Worker：独立工作树验证”，
  Sol/high；工作树 `.worktrees/role-probe-worker-20260924`，分支 `codex/role-probe-worker-20260924`。
  两个试验分支仅演示目录隔离，没有产品提交；不作为普通产品任务建立两条实现分支的依据。
- 两者基线均为 `5db166056e437a763e89e65c398b59066f103cde`，实际完全访问/never；均沿当前用户自己的
  HOME/CODEX_HOME 运行且核实所需权限，没有借用他人认证。两会话出现在同一桌面主机的任务列表。
- PM 冻结任务文件，两份独立副本 SHA256 均为
  `52cd12510410bc34e34ecf19bcd743795363cd5b79fa865e3bb7935cd9920b69`；Worker 现场读取并回传此值。
  Worker 的结果文件只存在其自己的工作树，PM 验证目录隔离和实际 cwd/branch/HEAD/session。
- Worker 两轮 `01a0d184-9219-7c23-b32c-64729827b1b1`、`01a0d185-bc53-77f0-8423-1e35c6543699`
  均 completed/error=null；第二轮在同一 session、同一 cwd 的原结果中追加 `resumed=true`。这证明
  同一对话连续两轮工作，不单凭该字段宣称已测试重启 daemon 或跨机器恢复。
- PM turn `01a0d182-32e0-7900-99e2-b8e1a34d6d58` completed/error=null，返回最终验收包。桌面列表
  最终显示两者 idle；桌面 read/wait 曾停留在较早内容，而直接 App Server read 可取得最新完整结果。
  不把旧缓存判为卡死，不声称桌面原生创建错误或自动弹窗已修复。
- 本地原始证据在项目 `.local/role-probe-20260924/` 及 PM 试验工作树 `.local/role-probe/`，本记录
  保存可跨工作区读取的必要事实；这些临时目录不是启动规则来源，不需要未来 Role 依赖它们。两个
  试验工作树/会话保留，不重派产品任务；未来如需回收仍先核归属和未提交证据。

## 文档同步与收口

唯一任务 [#1405](https://github.com/wcyws/xui/issues/1405)，分支 `codex/supervisor-role-workflow-1405`。
修改前重读入口、当前要求、原文/历史索引、Role 路由、DELIVERY 的文档责任、GITHUB 的发布/取得/回执
与分支收口规则。相关条款全文核对，全仓关键词定位只用于发现引用，不冒称所有产品文档全文审查。

新操作说明统一在 [CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)；DELIVERY、入口、三条
Role 路由、requirements/reminder/status、原文索引和五份 Worker 入口同步适用措辞。领域合同和历史
运行证据保持。仓库 skill、GitHub 模板已引用 canonical，不复制另一份生命周期或模型矩阵。

既有 [#1403](https://github.com/wcyws/xui/issues/1403)/[#1404](https://github.com/wcyws/xui/pull/1404)
需取得本次精确版本并清理其待合并分支上的旧创建阻塞结论，历史用户原文及错误证据保留。该产品后继
没有因机制试验而完成，本次文档同步不启动产品实施。已结束的领域任务/历史分支不批量唤醒；仍在途
任务的实际取得/集成回执保存在文档 Issue 和对应原任务中。

本次验证覆盖18份变更文档、297个本地链接/锚点；文档中的最小 Python 客户端实际 model/list 和已完成
PM 的 thread/read 通过，未新建试验会话。所有差异限于 docs；五份领域任务仅替换工作区分配者措辞，
历史原始对话/实际模型/基线/验收证据不变。同期通过原 Supervisor 的 thread/resume + 显式 Astra/high
turn/start 发送文档通知，实际 turn_context 核 high、完全访问/never；恢复回执曾返回旧 medium，已在
操作说明要求以显式 turn 参数和实际 turn 为准。原任务的读取与分支集成回执在 #1405 收口记录核对。
