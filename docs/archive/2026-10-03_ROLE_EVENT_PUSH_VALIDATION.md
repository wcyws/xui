# 2026-10-03 Role事件推送验证

本页记录[#1818](https://github.com/wcyws/xui/issues/1818)的实现证据与限制，不规定执行规则。职责返回[DELIVERY](../core/DELIVERY.md)，操作返回[CODEX_ROLE_WORKFLOW](../core/CODEX_ROLE_WORKFLOW.md)。基线为`e9ca20103e674147741fa311792ea1e2f02e1679`；精确验收head、PR/merge和资源收口只在任务终包记录。

## 实现与验证范围

重要report先持久保存，原生通知账本记录请求ID/目标thread/队列ID/原turn/结果；同一待执行提醒合并，结果未明只核原请求。两层Role共享此路径。暂停与验收使用同库门槛及跨进程锁，队列提交、必要resume和接班清理按当前绑定执行；业务消息/处理/验收仍各自独立。没有另建工作执行队列。

38项隔离SQLite与公共CLI行为测试通过：status/ack静默；两层checkpoint/decision/delivery；原生丢响应及未知输入不盲重发；阻塞恢复后复发为新事件；暂停继承和用户输入保留；当前接班身份、归档旧绑定失败保留；accepted门槛；运行异常去重；正常管理者idle；旧库记录保留且全部旧Role先paused；安装只维护一条项目cron并保留其他作业。既有创建、send/steer、回执、accept与手动wait测试继续通过。

复现入口：

```sh
/work/xui/.local/role-mailbox/venv/bin/python -m unittest discover -s tools/role-mailbox -p 'test_*.py'
/work/xui/.local/role-mailbox/venv/bin/python tools/role-mailbox/live_test.py \
  --run /absolute/new/TEST-directory --model gpt-6.1-sol --effort high
```

第二条只用于明确测试；TEST模型不更改正式Role矩阵。默认真实等待600秒。结果未明保留原ID，不另建替代会话。

## 当前宿主原生证据

CLI及App Server均为`0.160.0`。先读取[官方App Server文档](https://learn.chatgpt.com/docs/app-server)，再生成当前实验schema；queue语义来自本机实测，不能冒充官方稳定保证。未覆盖系统/开发者提示来制造静默。

| 场景 | 观察 |
|---|---|
| 完整正常检查间隔 | 600.56秒内两位管理者turn列表未变，无新增token-count事件；两次`check --quiet`均无输出。各自初始累计20079 tokens未在区间内增长，只证明这个有界观察 |
| Worker→PM、PM→Supervisor | 忙碌期间checkpoint和decision合成一个native pending；重复同一事件保留原消息ID。当前turn自然结束后自动执行提醒，上级实际attention/handle |
| idle、notLoaded、发送方退出 | loaded-idle原生queue自动开始；notLoaded先queue再同ID resume后执行。报告CLI已退出，上级仍完成，model/effort保持Sol6.1/high |
| 真实下级回传 | 原PM TEST收到原thread send，明确ack，写入并读回`{"marker":7}`，主动delivered；当前绑定的Supervisor处理，旧thread无新turn |
| 暂停继承 | 清理本集成pending，用户测试输入保留；暂停期间新报告持久保存，attention held；takeover保留暂停，解除后显式push才释放 |
| 排队中接班、验收 | 忙碌旧上级的pending被删除，当前新绑定实际处理，旧上级自然结束后没有额外turn；PM accepted时其pending被删除，之后子角色报告只保留，无新PM turn |
| 手动停止与归档 | interrupt保留pending且停止自动消费；archive也保留pending，已归档queue接口拒绝。unarchive不启动；delete确认true才证明删除 |
| 已消费竞态 | loaded-idle add响应后约1ms发delete仍返回false，update报not found；已经开始的turn不能撤回。archive活跃turn会隐式interrupt，因此统一入口拒绝注册Role的活跃归档 |
| 停止后显式继续 | 同一TEST原生interrupt后删除pending，再显式turn/start；运行期间加入的新queue在当前turn结束后自动消费，无需queue/start绕过停令 |

静默主测起初通过600秒观察，后续脚本直接turn/start遇原生自动卸载而被拒绝。修正显式测试加载步骤后，沿同四个TEST ID继续功能验证；没有重建替代会话。`--continue-after-quiet`只允许该已验证静默、尚未完成事件练习的原测试阶段，不是任意重跑失败任务的机制。

证据保存在指定工作树`/work/xui/.worktrees/role-event-push-20261003/.local/role-framework-handoff/`：`live-events/{results.json,quiet-token-verification.json,lifecycle-supplement.json,cleanup-verification.json}`与`native-lifecycle/{RESULTS.md,results.jsonl,checks.json}`。两组原生验证通过，全部已知TEST均清空pending并归档。补验重复读取先前已归档Worker曾返回no rollout，随后按精确cwd的archived列表逐个确认全部五个集成TEST；没有恢复该已accepted Worker。精确收口见Issue终包。

原生生命周期探针TEST：`01a101e8-3a33-70d3-a7ec-c3e7c04ea72e`。
主集成TEST：S `01a101f2-2869-7a40-933c-6fdaa6853fc7`、P `01a101f2-2a4c-7250-af70-0c484369b4b7`、W `01a101f2-2c1b-79a0-ace2-cde45f19f043`、继任S `01a101f2-2e2e-7712-bcd7-3b22a5a82fb3`。它们均是测试fixture，不是生产Role。
排队验收补验在同一测试目标内新建一个子fixture `01a10203-d603-7ab2-a246-e073c10e3138`，没有重开已accepted任务。

## 可兑现边界与启用范围

- 门槛保证本集成的后续queue/resume受暂停、accepted、归档和当前绑定控制；清理只操作账本对应的native条目。已消费输入或原生桌面并发操作不能获得跨系统原子撤回保证。提醒执行时再次attention核身份/暂停；既有执行不自动中断。
- 旧thread已归档且留有待核通知时，先显式unarchive而不resume，再清理和接班；清理失败不更换绑定。不将unknown当失败重发，不把cancelled/retired当验收。
- 正常600秒检查不启动模型；无报告且运行正常的语义偏移仍靠能力checkpoint、反证和验收。原生失败/丢响应故障路径使用隔离协议行为测试，不冒报实际生产故障验证。
- 未重启共享daemon；daemon重启和任意外部并发竞态未实测。原生探针发现read-only权限不必随无override resume保留；正式Role只按既定never/full执行，本次不扩大为通用权限保存机制。
- 现场PID1为supervisord，用户systemd offline，已有cron运行。提供一个项目级cron安装入口；本轮没有安装生产检查项、迁移生产库或改变生产SUPERVISOR绑定。当前产品Role继续暂停，仓库合并和TEST通过不表示生产已启用或复工。
