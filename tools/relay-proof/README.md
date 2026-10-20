# 正常单层 REALITY Relay 证明材料

本材料对应 [PM11 唯一合同](../../docs/pm/PM11/workers/normal-reality-relay.md)。
当前脚本准备了首链、计量与在线限制检查，**尚未完成完整产品证明**。run-01
在准备阶段失败并误停源机正常服务，不能作为 Relay 成功证据。原件保存在
assigned `.local/normal-reality-relay/run-01/`，不覆盖或清理。

当前远端执行权属于 PM11-2143。正常源机恢复、修正后的隔离路径实际核验、
PM 明确交出独占实验时段以前，不运行下方双机命令。

## 来源和执行边界

`proof.py` 直接调用 `tools/verification/controller-recovery.py` 的 HTTP、
Task、SSH/SFTP、进程与结果保存方法；service bridge 取自
`tools/client-observation-proof/node_runtime.go`，Agent 扩展取自
`tools/verification/node-recovery.py`。只适配本题首启动观察、失败输入和隔离前置，
不重写配置生成、账本、Apply、连续 owner 或旧恢复矩阵。

所有远端 shell 失败即停止。namespace 必须具有已记录的 keeper
PID/starttime/mount inode，并与宿主不同；canonical `/etc/xui`、
`/var/lib/xui`、`/etc/systemd/system` 必须分别绑定本次私有目录。
每次运行命令核对 bridge 文件摘要，bridge 自身也拒绝宿主 namespace。
二进制和 bootstrap 的重复 binary 只放私有 `bin` tmpfs；
配置、DB、日志和失败原件保存在本次磁盘目录。根盘无可用空间时准备立即失败，
不会清理任何旧原件或更改保留策略。

当前实现的写入去向如下，不能只按二进制容量判断可运行：

| 写入 | 实际位置 |
|---|---|
| Core/Agent/CLI、压缩传输及 bootstrap Agent 副本 | 私有 `bin` tmpfs，包括 `bin/init` |
| Agent DB/WAL、active config、Apply 收件临时文件 | 本次磁盘目录 `var`；Apply 临时文件与状态 DB 同目录 |
| canonical Push inbox | `/var/lib/xui/inbox`，绑定本次磁盘目录 `node-state/inbox` |
| config、units、bridge 状态、SSH key/日志、marker 原件 | 本次磁盘目录的对应子目录 |
| Node 通用临时文件 | 环境 `TMPDIR` 指向本次磁盘目录 `tmp` |
| Node 完整包 capture/preview/安装临时文件 | 原 provider 使用 DB 或目标文件的同目录，仍是本次磁盘目录 |
| Controller Bundle 临时文件、浏览器、编译辅助材料 | 本地 `--out`；原进程 helper 显式设置该进程 `TMPDIR` |

PM 已报告正常源机恢复，但 ordinary available 仍为 0；上述磁盘前置目前会
拒绝该主机。正常服务恢复不代表本材料存储前置已满足。未获原链明确存储安排前，
不改用 root 保留块、不清旧文件、不把完整实验数据转入另一个未授权位置。

清理不调用 systemctl/busctl，也不按 PID 文件直接发信号。它复用原材料的
私有 namespace 排空方法，先让实际 Agent 退出，再排空同 namespace 其余进程，
以 pidfd 固定信号目标；只有 keeper 身份仍匹配才终止 keeper，并等待其实际退出。
正常服务状态、配置摘要、任务端口及剩余进程分别核对；失败不输出成功交清。
这是一套实际进程的隔离 service bridge，不能称为宿主 systemd 验收。

## 无远端操作的失败验证

使用已有 Python 3、Paramiko 依赖（设置 `PYTHONPATH` 指向已准备的本地依赖目录）：

```sh
PYTHONDONTWRITEBYTECODE=1 python3 tools/relay-proof/proof.py \
  check-local-isolation \
  --out .local/normal-reality-relay/isolation-new
```

输出目录必须不存在。实际测试损坏 gzip、摘要不符、`/dev/full` 写入失败、
宿主 namespace、失效 keeper 及清理拒绝。假的 host-service 命令仅写本次
sentinel，必须零调用；另一个实际存活进程必须不被清理信号影响。
该结果不证明成功挂载、真实 Agent/Core、网络或双机结果。

## 双机输入和命令

所有输入放本题 `.local/normal-reality-relay/`，不提交秘密或原始配置。
JSON 输入包含：

| 字段 | 要求 |
|---|---|
| `owner`, `run_name` | 实际独占执行者；新的字母数字/短横线名称，禁止复用旧目录 |
| `remote_prefix` | Worker `/var/tmp/xui-normal-reality-relay/pm11-2143/worker/`；PM 独立输入用同题 `/pm/` |
| `http_port`, `socks_port` | 本地空闲端口；Worker 32400–32499，PM 32500–32599 |
| `source`, `landing` | 各含真实 `host`、`alias`、空闲 `ssh_port/api_port/inbound_port/marker_port`、明确 `mode`、`direct_tag` |
| `client_id`, `client_uuid`, `client_stat_identity` | 本次普通入口身份；不得复用内部 service credential |
| `source_inbound_id`, `source_inbound_tag` | 本次正常保存的普通入口 |
| `a_quota_bytes`, `b_quota_bytes` | 正常 A/B 初始值，不以默认值替代缺失输入 |
| `connection` | `landing_address/landing_listen/landing_port/reality_target/server_name/fingerprint/flow`；flow 空或 vision；广告地址与管理地址分别明确 |
| `marker`, `request_bytes`, `response_bytes` | 本次独立 marker 和实际请求/响应大小 |

source 和 landing 使用两个不同主机、独立 NodeID/DB/API/Core。
marker 只在 landing loopback 提供；source 同端口必须空闲，从而区分
入口直连与经落地的真实代理。两机均需已经有可用的 Python 3、OpenSSH、
unshare/nsenter、mount、gzip、sha256sum，及足够存放静态原件的磁盘空间和
私有二进制 tmpfs 内存。成功隔离前置必须先在授权环境实核。

```sh
PYTHONDONTWRITEBYTECODE=1 python3 tools/relay-proof/proof.py \
  --input /absolute/path/to/new-input.json \
  --out /absolute/path/to/new-output \
  --binary /absolute/path/to/xpanel-controller \
  --agent /absolute/path/to/xnode-agent \
  --xnode /absolute/path/to/xnode \
  --core /absolute/path/to/official-xray \
  --node-profile /authorized/source-profile.json \
  --landing-authorization /authorized/landing-profile.json \
  --playwright-module /absolute/path/to/playwright/index.mjs \
  --chrome /absolute/path/to/chrome
```

Controller 必须来自当前产品源码和正常嵌入 SPA 构建；Core 固定官方
26.7.28。source profile 使用已有 `host/ssh_port/username/password`，
landing authorization 使用已有 `ssh_host/ssh_user/ssh_private_key`，
只从获授权受限文件读取，不复制到报告。脚本新建本次 DB/key 和测试 SSH key，
经正常 API 建 Node/普通 Client/Binding/A/B/保存 Draft，浏览器创建 Relay，
同 DB/key 重开，原 Compile/显式双端 Task、A0 首安装和真实 marker。

首链后材料继续检查普通身份不能认证 service 入口、正常 probe 入账、原
`node-recovery.py` 的 F11 同份 wire 重读零增量、landing 零普通贡献；
两端 A 记录各自 mode/实际累计，B 精确等于 source 普通 client 方向累计，
无 landing watermark。`max_in_out` 是逐采集 max 的累加，材料只按真实累计
上下界核验，不把 lifetime max 当作其精确值。随后正常 A/F12 API 分别施加
source A0、landing A0、入口 B0/expiry，并用新连接验证；中心离线 B0 亦检查。
这些新增阶段尚未获授权实跑；静态语法检查不是其结果。

`checkpoint.json` 只证明实际完成的首链；`result.json.remaining` 继续列出
未完项目。完整维护 UI、受限重建、在线精确排除、两端完整包兼容及双向部署
失败还须补齐并实际执行。没有 `complete:true`
不得称完整交付；PM 的不同输入亲验由 PM 本人执行。
