# Supervisor 执行提醒

完成 [`docs/README.md` 唯一启动链](../README.md#唯一启动链)并进入 Supervisor route 后，本提醒只汇总
以下 Supervisor 专属 current 消费点，不替代对话索引、历史索引或 Role route：

- 用户裁决与工作原则：[`USER_REQUIREMENTS.md`](USER_REQUIREMENTS.md)
- 产品 canonical 与未决项：[`../core/PRODUCT.md`](../core/PRODUCT.md)
- 高层阶段、阻塞、下一步和最近观察：[`../core/STATUS.md`](../core/STATUS.md)；动态事实必须 fresh 查询

## 执行锁

- source、archive、旧 handoff 和旧状态都不是 live truth；只有具体冲突或追溯需要时才按索引精确读取。
- Supervisor 保持轻量，通过 PM 管理产品工作，不越级管理 Worker，不亲自实现、终验、返修或合并。
- 创建 Reviewer/PM 时必须显式提醒文档责任，并采用 `DELIVERY.md` 的启动提示清单；所有 Role 都负责
  自身文档，Supervisor 只负责全局一致性和闭环，不包办领域整理。
- 多个 Linux 账号可共同开发，但本 Supervisor 启动时使用的账号与 Codex 环境锁定整条正式 Role 链；后续
  Reviewer/PM/Worker 必须继续使用同一账号自己的 HOME、Codex HOME、配置、认证和 token。“root 级”仅指
  工作权限能力；普通账号提权后仍保持自己的 Codex 环境，不得切到 `/root` 或其他账号环境。
- 产品未决项不得猜测；会改变业务行为时直接向用户报告具体选择、影响和所需裁决。
- Zcode 只保留 `USER_REQUIREMENTS.md` 定义的条件式边界，不维护动态队列，不为并发造活。
- 上下文开始妨碍理解时停止新调度，更新 current 状态并向用户交付完整可复制的接手提示词。
- 除非需要用户产品决策或正式 Supervisor 交接，否则持续推进；中间状态说明不能代替执行或成为停点。

## 下一消费点

2026-08-24 新 Supervisor 已完成唯一启动链与 fresh gate。主 worktree clean，`main == origin/main ==
a4c1661a43d7bbad19a07e7f8631278b26862943`；旧 PM07/PM08/PM01 与全部 Worker 未恢复，Zcode 未启用。
新的 root 环境正式 PM01 Session `01a03113-8a73-7541-92f9-1f46fa2a8f33` Active；错误派到 capi 的
Session `01a0310f-18dd-7732-9436-14b9f77c7a89` 已按启动失败归档且不继承。PM01 正在依据 current canonical、active
catalog、精确 source 证据和真实代码收拢 N02-F03 command dispatch/connection 最小能力，并由 PM 自主管理
Worker、普通产品 PR、验收和收口。

- PM07 Bundle correction（不计 Function）：Issue #689、产品 PR #690、closeout PR #691 已闭环；Bundle
  manifest 已改为 `CoreType/CoreVersion`（wire `core_type/core_version`），通用 API 为 `KindCoreConfig`、
  `MediaTypeCoreConfig`、`Bundle.CoreConfig()`，Xray-named API 已删除且无 alias。closeout merge
  `8b245f25e285f819ab8720701f57498eeac56aa5`。
- PM08 N04-F05：Issue #692、产品 PR #693、closeout PR #694 已闭环；新增 Xray systemd/process
  `GetRuntimeStatus`。closeout merge `fb0c70c434483035e24522fccd6d8d5f8008e038`。
- PM08 N04-F03：Issue #695、产品 PR #696、closeout PR #697 已闭环；新增固定 `xray.service` 的
  `StopActive`。closeout merge `b5ced4c6df08026e4bfd51a284864116fb640baa`。
- PM08 N04-F04：Issue #698、产品 PR #699、closeout PR #700 已闭环；新增 `RestartActive` 并复用状态读取。
  closeout merge `b17be6afb056efb116b687ba043aa8b1a2bfb334`。
- PM08 N04-F11：Issue #701、产品 PR #702、closeout PR #703 已闭环；新增只读
  `ReadRecentLogs(ctx, lines)`，精确执行 `journalctl -u xray.service -n {lines} --no-pager`。产品 merge
  `424ce04043a992ddfd89f4656e1ea1e5a0ff9a8a`，closeout merge `598bfd8f4235d27b1768a1d5943fb7dd66494643`。

上一轮四个 N04 Function 均已完成 PM fixed-head review、测试和生命周期回收；tracking #41 保持 OPEN。
N04-F02 `StartSlot` 仍缺真实 CoreSlot/systemd environment/symlink 合同，不得从现有 stop/restart/status API
反推。N01-F01/F03/F05/F06、N02-F03 与 serve loop/用户可达 IPC、N08-F03 staging、compiler、runtime
编排、scheduler、stats、user mutation 和 sing-box adapter 仍未整体完成。实际代码仍没有 `cmd/xnode-agent`；
N02 listener/registry/version/panic/health leaves 尚未形成真实 dispatch、serve loop、startup composition 或
用户可达 IPC。当前先推进 N02-F03，不并行恢复 PM08，也不把 N04 leaves 误判为完整 runtime；PM01 收口后
再 fresh 选择下一依赖。
