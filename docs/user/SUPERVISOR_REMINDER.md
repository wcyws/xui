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

- 正式 Supervisor Session `01a050c2-ee58-7eb0-9088-7087ce62f2f4` 位于 `capi` host 的系统分配 worktree
  `/home/capi/.codex/worktrees/1db7/xui`，使用当前用户自己的 HOME/CODEX_HOME/认证/token并具备 sudo/root 级
  权限能力；`root` 不表示切换 Linux `root` 用户。因上下文增长和一次误归档中断，本 Session 已冻结新 PM
  派发并准备正式换届。最近 Supervisor current baseline 为
  `82ff72cd9a5b5f224423fa5b09d4fc0fd40d202f`。当前无 Active Reviewer、PM 或 Worker。
- 近期主链已闭环：PM04 C09-F08 #845/#846/#847；C17 maps Review #849 与旧 Supervisor current #850；PM06
  C17-F08 #851–#853、C17-F04 #854–#856、C15-F01 #857–#859、C14-F05 #869–#871；PM05 C12-F08
  #860–#862、C12-F09 #863–#865、C12-F10 #866–#868、PM06 C14-F08 #873–#875。对应 Role 已归档，
  相关产品分支与 clean 临时 worktree 已回收。
- C14-F05/F08 各自只解除 C17-F02/F03 的 XHTTP/Hysteria renderer 依赖。C11-F04 仍等待 C13 outbound builders；C17-F02/F03
  仍等待其他 C14/C15/C16 renderer，C17-F01 仍等待完整 NodeIR 与 compiler callees；C23-F09 继续等待
  C17-F01，N05-F01 继续等待 C23-F09 完整 build/apply/read 链。
- 一次性 Reviewer `01a050de-4001-7de2-8932-c944a6410e3f` 已选择 PM06 C14-F04
  `RenderRawSettings(config)` 并归档：现有 C14-F01 typed RAW arm 与 C14-F03 validator 足够，输出 typed
  `RawSettingsJSON{}`，成功 JSON 精确为 `{}`；只解除 C17-F02/F03 的 RAW renderer edge。继任 Supervisor
  fresh 接管后创建唯一 PM06，由 PM 管理 Worker 完整 lifecycle；不得预派其他 renderer 或直接启动
  C17-F02/F03/F01、C23-F09、N05-F01。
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
