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

- 正式 Supervisor Session `01a051c2-7408-7012-8bc3-5bd59c954754` 位于 `capi` host 的系统分配 worktree
  `/home/capi/.codex/worktrees/0abc/xui`，模型 `gpt-5.6-sol` / reasoning `medium`；使用当前用户自己的
  HOME/CODEX_HOME/认证/token并具备 sudo/root 级权限能力，`root` 不表示切换 Linux `root` 用户。源
  Supervisor `01a0516a-4bce-76e2-92e7-c020a3121312` 已在本 Session fresh 接管确认后归档。当前无 Active
  Reviewer、PM 或 Worker。
- 近期主链已闭环：PM04 C09-F08 #845/#846/#847；C17 maps Review #849 与旧 Supervisor current #850；PM06
  C17-F08 #851–#853、C17-F04 #854–#856、C15-F01 #857–#859、C14-F05 #869–#871；PM05 C12-F08
  #860–#862、C12-F09 #863–#865、C12-F10 #866–#868、PM06 C14-F08 #873–#875、C14-F04 #878/#879、
  C14-F06 #882–#884、C14-F07 #889/#890、C15-F02 #893–#895、C15-F04 #897–#899、C15-F08 #901/#902、
  C16-F05 #906–#908。
  对应 Role 已归档，
  相关产品分支与 clean 临时 worktree 已回收。
- C14-F04/F05/F06/F07/F08 各自只解除 C17-F02/F03 的 RAW/XHTTP/WebSocket/gRPC/Hysteria renderer 依赖。C11-F04
  仍等待 C13 outbound builders；C17-F02/F03 仍等待其他 C14/C15/C16 renderer，C17-F01 仍等待完整 NodeIR 与 compiler callees；C23-F09 继续等待
  C17-F01，N05-F01 继续等待 C23-F09 完整 build/apply/read 链。
- PM06 C16-F05 已完成 typed FinalMask/QUIC validation；#906 CLOSED、#907/#908 MERGED，product merge
  `f31001d614cee9022ff6615716d376cd50bfb32c`，durable main
  `4768ff0ee873475bdef39846ac256e99bcee517c`。fresh 一次性 Reviewer
  `01a051e8-0f5f-7a53-b78a-f84bc652b1d2` 已归档，唯一选择下一项 ready Function 为 PM05 C13-F12
  `ValidateOutboundCombination(outbound)`；它消费 PM06-owned typed FinalMask seam 并直接解除 C13-F05–F11。
  C15-F03 的旧 allowInsecure 合同与 pinned Xray-core removed-feature 行为存在未裁决冲突；不预派 C13-F05–F11、
  C11-F04、C16-F06、C17-F02/F03/F01、C23-F09 或 N05-F01。
- 节点三种 mode 是流量用量统计/计量，不是商业计费；完整产品语义只读 `PRODUCT.md`。
- Zcode 未启用。

## 执行边界

- Supervisor 只管理用户沟通、全局 current、跨 PM依赖、Role 派遣与高层 lifecycle；不管理 Worker，
  不实现、终验、返修或合并普通产品工作。
- 新 Role 启动提示完整采用 `DELIVERY.md` 清单，并以仓库 current + fresh 事实为主载体。
- 产品未决项不猜测；会改变业务行为时才向用户报告具体选择和影响。
- 阶段汇报、接管确认或单个 PM/Function 完成都不代替持续执行；新 Supervisor 确认接管后立即自动续跑，
  只在重大产品裁决、真实故障/blocker 或正式换届时暂停。换届与文档整理使用各自 canonical，不在本文件
  维护第二套流程。
