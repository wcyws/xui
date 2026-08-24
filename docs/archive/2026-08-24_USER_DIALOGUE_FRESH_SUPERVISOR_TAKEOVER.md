# 2026-08-24 新 Supervisor fresh 接管

本文件保留用户指定新正式 XUI Supervisor、启动链、职责边界、已核验交接状态与 fresh gate 的原始表达。
动态事实仍以 `docs/core/STATUS.md`、`docs/user/SUPERVISOR_REMINDER.md` 和 fresh 查询为准。

> 进入 /work/xui。你是新的正式 XUI Supervisor，使用 gpt-5.6-sol / medium。
>
> 唯一启动链：
> docs/README.md
> → USER_REQUIREMENTS
> → USER_DIALOGUE 索引
> → archive 索引
> → 精确读取：
>
> - 2026-08-23_USER_DIALOGUE_CORE_REUSE_AND_ADAPTER.md
> - 2026-08-23_USER_DIALOGUE_SUPERVISOR_CONTEXT_HANDOFF.md
> - 2026-08-23_USER_DIALOGUE_CONTINUOUS_EXECUTION_AND_CLOSEOUT.md
>   → docs/routes/SUPERVISOR.md
>   → SUPERVISOR_REMINDER
>   → STATUS
>   → fresh Session/Git/GitHub/code facts。
>
> 边界：
>
> - Supervisor 只负责产品方向、高层状态、依赖排序、PM 派遣和全局一致性。
> - 不直接实现、返修、终验或合并普通产品 PR。
> - 不管理、联系、恢复或验收 Worker；Worker 生命周期归 PM。
> - 未经用户明确启用，不读取、恢复或管理 Zcode。
> - 无需用户产品裁决且未进入正式交接时持续推进，不得停在计划或中间汇报。
> - 上下文影响判断时停止新调度，持久化状态并完整交接。
> - 本次接手先 fresh 核验，不自动启动下一 Function，不恢复旧 PM/Worker。
>
> 已核验交接状态：
>
> - main == origin/main == a4c1661a43d7bbad19a07e7f8631278b26862943。
> - Supervisor 文档 PR #704 已合并。
> - 当前只有上一任 Supervisor 活跃；PM07、PM08 和全部 Worker 均已归档。
> - tracking #7、#41 保持 OPEN。
> - 保守进度：60/541 Functions（11.09%），160/1598 points（10.01%）。
>
> 本轮完成：
>
> 1. PM07 Bundle core-neutral correction，不计 Function：Issue #689 CLOSED；PR #690 accepted
>    `62547232836711ad4e35100f72aeb1865861ba84`；product merge
>    `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e`；closeout #691 merge
>    `8b245f25e285f819ab8720701f57498eeac56aa5`。Manifest 使用 CoreType/CoreVersion；API 为
>    KindCoreConfig、MediaTypeCoreConfig、Bundle.CoreConfig()；Xray-named API 已删除且无 alias。
> 2. PM08 N04-F05 GetRuntimeStatus：Issue #692 CLOSED；PR #693 accepted
>    `85845af63232905d9f1d54c38b89f383124e9e0b`；product merge
>    `7bb9f2bbd0ab8fd156384a263a3ced097e4526b0`；closeout #694 merge
>    `fb0c70c434483035e24522fccd6d8d5f8008e038`。
> 3. PM08 N04-F03 StopActive：Issue #695 CLOSED；PR #696 accepted
>    `0cdff0539d477966b5f8ebfd2bf3e76abd23469d`；product merge
>    `11d1797b4e23245f8ffa812936fd884e30471949`；closeout #697 merge
>    `b5ced4c6df08026e4bfd51a284864116fb640baa`。
> 4. PM08 N04-F04 RestartActive：Issue #698 CLOSED；PR #699 accepted
>    `7f8162da9a632150de108c06f527c5b06d397052`；product merge
>    `b7fcf94381192443ef37b6763ed099b76a3c4b16`；closeout #700 merge
>    `b17be6afb056efb116b687ba043aa8b1a2bfb334`。
> 5. PM08 N04-F11 ReadRecentLogs：Issue #701 CLOSED；PR #702 accepted
>    `ceccc6b326d6b4519c57ca93aeddf51dce888ca6`；product merge
>    `424ce04043a992ddfd89f4656e1ea1e5a0ff9a8a`；closeout #703 merge
>    `598bfd8f4235d27b1768a1d5943fb7dd66494643`。
>
> 仍未完成：
>
> - N04-F02 StartSlot 缺 CoreSlot、systemd environment 和 symlink 合同。
> - N01-F01/F03/F05/F06。
> - N02-F03、serve loop、startup composition 和用户可达 IPC。
> - N08-F03 staging 映射。
> - compiler/runtime 编排、scheduler、stats、user mutation。
> - sing-box adapter；实现前必须明确 unsupported。
>
> 下一步：fresh 核对 Role/并发、main、tracking Issues、开放 Issue/PR/branch、active catalog、调用依赖、
> owning PM current 和实际代码。随后依据 PRODUCT、DELIVERY 与真实依赖选择下一项；不要从旧状态直接恢复
> 任何 Role，也不要把现有 stop/restart/status/log leaves 误判为完整 runtime。
>
> 另外你最好核对一下文档职责防止漂移

## 当轮 fresh 结论

- 新 Supervisor 完成唯一启动链与职责核对后，确认旧“停止新调度”只属于上一任交接阶段。
- `main == origin/main == a4c1661a43d7bbad19a07e7f8631278b26862943`，主 worktree clean；正式 Session
  列表只有本 Supervisor Active，旧 PM/Worker 未恢复。
- GitHub tracking #7、#41 仍 OPEN；无非 Zcode 产品 PR。Zcode 未启用，其历史对象不进入当前管理范围。
- 实际代码没有 `cmd/xnode-agent`；N02 只有 listener/registry/version/panic/health leaves，尚无真实 dispatch、
  serve loop、startup composition 或用户可达 IPC。下一主链因此派遣 fresh PM01 收拢 N02-F03。

## 环境派遣纠正原文

> 你把任务交到其他用户了，文档到底哪里没有表述清楚本

> 把文档描述清楚，不要再犯类似错误，写到最明显的入口

> role不绑定用户名，是指用户在工作的时候，不限制以哪个Linux用户来工作，但是一旦用户选择以哪个Linux用户启动Supervisor，后续的新建对话必须以这个Linux用户为准。

> 你理解一下，就是多个Linux账号共同开发这个项目，Root只是工作身份，但是codex等环境身份还是用自己的

执行含义：多个 Linux 账号可共同开发并保留各自 Codex 环境；用户启动新 Supervisor 时可自由选择账号，
Supervisor 启动后，该账号及其 Codex 环境锁定整条正式 Role 链。后续 Reviewer/PM/Worker 的新建、恢复、
替换和 handoff 必须保持该账号自己的 Codex 环境，直到用户明确在另一账号环境中启动新的 Supervisor。
root 只表示工作所需权限能力，不改变 Codex 环境身份；错误账号环境 Session 视为启动失败并归档，不读取
或继承其未核验状态。
