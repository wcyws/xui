# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本文件只提供
当前消费提示，不复制产品合同、交接流程或历史流水账：

- 稳定用户要求：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 当前状态、阻塞和下一步：[`../core/STATUS.md`](../core/STATUS.md)
- Supervisor 职责与换届：[`../routes/SUPERVISOR.md`](../routes/SUPERVISOR.md)
- 所有 Role 的文档整理与生命周期：[`../core/DELIVERY.md`](../core/DELIVERY.md)
- GitHub lifecycle：[`../core/GITHUB.md`](../core/GITHUB.md)

## 当前消费点

- 正式 Supervisor Session `01a052d9-ead5-7041-b8cf-3dab7c325819` 位于 `capi` host 的系统分配 worktree
  `/home/capi/.codex/worktrees/9bea/xui`，模型 `gpt-5.6-sol` / reasoning `medium`；使用当前用户自己的
  HOME/CODEX_HOME/认证/token并具备 sudo/root 级权限能力，`root` 不表示切换 Linux `root` 用户。前任
  Supervisor `01a0527b-6195-7480-a50b-cabdd1831b43` 已在本 Session fresh 接管确认后归档。原 Reviewer
  Session `01a0523d-4aee-7f50-97b4-afefaa3100e8` 在额度恢复后连续产生空回合，保持可见、不归档且不计
  Active；替代 Reviewer `01a05247-a5e6-7090-a90e-1ef14e6dc180` 已完成并归档。
- 近期主链已闭环：PM04 C09-F08 #845/#846/#847；C17 maps Review #849 与旧 Supervisor current #850；PM06
  C17-F08 #851–#853、C17-F04 #854–#856、C15-F01 #857–#859、C14-F05 #869–#871；PM05 C12-F08
  #860–#862、C12-F09 #863–#865、C12-F10 #866–#868、PM06 C14-F08 #873–#875、C14-F04 #878/#879、
  C14-F06 #882–#884、C14-F07 #889/#890、C15-F02 #893–#895、C15-F04 #897–#899、C15-F08 #901/#902、
  C16-F05 #906–#908、C13-F12 #910–#912、C13-F05 #915–#917、C13-F11 #920–#922、C16-F06
  #928–#930、C13-F07 #933–#935。
  对应 Role 已归档，
  相关产品分支与 clean 临时 worktree 已回收。
- C14-F04/F05/F06/F07/F08 各自只解除 C17-F02/F03 的 RAW/XHTTP/WebSocket/gRPC/Hysteria renderer 依赖。C11-F04
  仍等待 C13 outbound builders；C17-F02/F03 仍等待其他 C14/C15/C16 renderer，C17-F01 仍等待完整 NodeIR 与 compiler callees；C23-F09 继续等待
  C17-F01，N05-F01 继续等待 C23-F09 完整 build/apply/read 链。
- PM05 C13-F11 已完成 Blackhole outbound IR；#920 CLOSED、#921/#922 MERGED，product merge
  `f88bcb5350213ada92b87147ff850e88e3568122`，durable main
  `cd9b5eaddb503d54e1633ea250e34414b484d885`。唯一 Worker/PM 已归档，产品与 closeout 分支已回收；
  C11-F04 尚缺 C13-F06。C13-F06 relay 标识与 C15-F03 冲突仍未裁决；不直接启动 C11-F04、
  C17-F02/F03/F01、C23-F09 或 N05-F01。PM06 C16-F06 `RenderFinalMask` 已完整收口：#928 CLOSED、
  #929/#930 MERGED，product merge `2bf213f9d8495ca3602cb28447e62f1d44c42bb4`，durable main
  `269c07456656447cca3583f06a504ffb4b0eb202`。PM05 C13-F07 `BuildHysteria2OutboundIR` 也已完整收口：#933
  CLOSED、#934/#935 MERGED，product merge `23f15a3bcda4043fa7881744d93c5e6a1ccf28ba`，durable main
  `7cf2dade5499770d762f097ea81335985e48e5de`；对应 Worker/PM 已归档并回收。C13-F06/C15-F03 冲突继续保持
  未决，不预派后续链。
- PM05 C13-F08/F09/F10 已连续收口；PM06 C16-F09 `RenderMux` 也已完整收口：#948 CLOSED、#949 MERGED，
  product merge `14a90577752111f27c59d7f65567cd5af935a776`，durable main
  `0cec368cd83ca9ddd4a8977558410621ec7e2e92`。对应 Worker/PM/Reviewer 已归档并回收，当前无 Active
  Reviewer、PM 或 Worker。
- 一次性 Reviewer `01a052db-6c43-7af2-ab7f-5a105ae8c1b5` 已通过 #951 收敛 C16-F09 catalog caller edge，
  并选择 PM06 C16-F07；Reviewer 已归档。PM06 `01a052e4-a93c-7be1-93a6-c463f08a9d57` 已完成 C16-F07：
  #952 CLOSED、#953/#954 MERGED，product merge `ea8ebf2c806ec64cf626ba2202d7887ae1234150`，durable main
  `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75`；PM 与唯一 Worker 均已归档并回收。C16-F08 已解除依赖但未启动。
- 用户要求本轮自然停止后暂停；当前无 Active Reviewer、PM 或 Worker，不再创建下一任务。恢复时先 fresh
  查询 main、Role、GitHub、catalog 与 Zcode 公开接口。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 已启用：PM 只顺手投递已冻结、非下一步依赖、路径隔离且有净收益的任务；Supervisor 不找活、
  不等待，在 PM 返回或下一次派发等自然节点检查 `codex-review` 并交同领域 integrating PM 异步回收。
  Codex 主线绝对优先，冲突时 Zcode 让路；完整规则只读 `ZCODE_COLLABORATION.md`。
  本次自然收口点 fresh 查询没有 open `codex-review` 项。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报、接管确认或单个 PM/Function 完成都不代替持续执行；新 Supervisor 确认接管后立即自动续跑，
  只在重大产品裁决、真实故障/blocker 或正式换届时暂停。换届与文档整理使用各自 canonical，不在本文件
  维护第二套流程。
