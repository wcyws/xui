# 正常单层 REALITY Relay 证明材料

本材料对应 [PM11 唯一合同](../../docs/pm/PM11/workers/normal-reality-relay.md)。
当前脚本覆盖完整目标，Worker 原输入的 run-10 已通过完整真实序列并保全排空；
PM 不同输入亲验及产品接受另由 PM 执行。run-01
在准备阶段失败并误停源机正常服务，不能作为 Relay 成功证据。原件保存在
assigned `.local/normal-reality-relay/run-01/`，不覆盖或清理。

远端执行权取 PM 的实时资源记录和明确 handover。`pm11-isolated-runtime-slot-02`
已授 Worker 本题隔离时段；单次 run 排空不等于整个 slot 交回，PM 须在 Worker
显式交回后才运行不同输入。正常实例恢复权不随隔离时段授出。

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
bridge 内原 Agent/Core 停止操作也以 pidfd 固定信号目标，先核该进程确属
本次 namespace 且 executable 是本次 Agent/Core；私有 PID 文件本身不构成授权。
按 PM 的 `pm11-storage-private-tmpfs-scope` 决定，整个新 run 放在私有 tmpfs：
挂载锚点是原授权 `.../worker/` 或 `.../pm/`，新 run 是其中的子目录。
宿主旧 run-01 被私有挂载遮盖，材料不读取、搬迁或修改它。已有锚点无宿主写入；
缺失锚点只在其实际父文件系统 ordinary available 足够时创建。宿主根盘
available=0 原样记入基线，不能当作实验存储充足。

keeper 由原 `unshare` 方法启动，其 PID/starttime/namespace 和原始命令输出
从第一条命令起通过 SSH 存本地，不创建宿主 pid/log。`nohup` 保持 keeper 在
传输失败后可供原执行者接续保全；不会因取回失败释放唯一内存镜像。
所有新 run 的唯一持久原件位置为本地 assigned
`.local/normal-reality-relay/<new-run>/`（目录0700、文件0600），启动前登记。

当前实现的写入去向如下，不能只按二进制容量判断可运行：

| 写入 | 实际位置 |
|---|---|
| Core/Agent/CLI、压缩传输及 bootstrap Agent 副本 | 私有 run 的 `bin`，包括 `bin/init`，均在同一 tmpfs |
| Agent DB/WAL、active config、Apply 收件临时文件 | 私有 run 的 `var`；Apply 临时文件与状态 DB 同目录 |
| canonical Push inbox | `/var/lib/xui/inbox`，绑定私有 run 的 `node-state/inbox` |
| config、units、bridge 状态、SSH key/日志、marker 原件 | 私有 run 的对应子目录 |
| Node 通用临时文件 | 环境 `TMPDIR` 指向私有 run 的 `tmp` |
| Node 完整包 capture/preview/安装临时文件 | 原 provider 使用 DB 或目标文件的同目录，仍在同一 tmpfs |
| Controller Bundle 临时文件、浏览器、编译辅助材料 | 本地 `--out`；原进程 helper 显式设置该进程 `TMPDIR` |

输入显式给出 tmpfs 总容量、runtime/包暂存预算和进程物理内存预算。
总容量取 `max(2×三个 binary 总量, binary 总量+Agent bootstrap 副本+runtime预算+package预算)`，另留1MiB。压缩传输逐件解压、核hash后删除，故不与后续包峰值叠加。挂载前检查
实际 MemAvailable，挂载后与每次上传/服务命令再次核实际 tmpfs 可用字节和
物理内存。包的实际三倍工作集在每次 backup/preview/restore admission 前单独核 tmpfs 和物理内存；普通 SSH status/cleanup 只保留 runtime/process 预算，不能把已占用的包暂存再次当作待分配容量。不能以 tmpfs 上限或宿主 root free 代替可用容量。预算不足即失败，
不改 reserved、不清 cache/log/旧原件。

清理不调用 systemctl/busctl，也不按 PID 文件直接发信号。它复用原材料的
私有 namespace 排空方法，先让实际 Agent 退出，再排空同 namespace 其余进程，
以 pidfd 固定信号目标。运行进程退出后保留 keeper，沿原 tar 输出方法只取本次
run：远端 manifest 记录每个普通文件的长度/摘要/原 mode、符号链接目标；本地
逐成员比对、读取全部字节、检查所有 SQLite DB，重读远端 manifest 确认未变。
只有完整取回并核验后才按 PID/starttime/namespace 终止 keeper并等待实际退出。
可再生的三个 binary、其压缩传输和 bootstrap Agent 副本不重复打包，保本地
构建输入路径/长度/hash；bridge 脚本、bootstrap 配置和其它动态文件全部保留。
取回或校验失败时 `execution-retention.json` 保留 keeper 与未交回事实，
不输出成功 release，不自动重新执行或清理。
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
另以真实本地文件/SQLite DB验证完整取回可读，以及容量不足、内存不足、
manifest 缺件/摘要不符均阻断；host keeper 释放亦必须拒绝。
该结果不证明成功挂载、真实 Agent/Core、网络或双机结果。

## 双机输入和命令

所有输入放本题 `.local/normal-reality-relay/`，不提交秘密或原始配置。
JSON 输入包含：

| 字段 | 要求 |
|---|---|
| `owner`, `run_name` | 实际独占执行者；新的字母数字/短横线名称，禁止复用旧目录 |
| `remote_prefix` | 仅原 `/var/tmp/xui-normal-reality-relay/pm11-2143/worker/` 或 `/pm/`；PM 在 Worker 明确交回整个 slot 后可用已存在 worker anchor 的全新 PM run |
| `http_port`, `socks_port` | 本地空闲端口；由显式 `owner` 决定：WORKER-PM11-2144 为32400–32499，PM11-2143 为32500–32599，与 prefix 后缀无关 |
| `source`, `landing` | 各含真实 `host`、`alias`、空闲 `ssh_port/api_port/inbound_port/marker_port`、明确 `mode`、`direct_tag` |
| `client_id`, `client_uuid`, `client_stat_identity` | 本次普通入口身份；不得复用内部 service credential |
| `source_inbound_id`, `source_inbound_tag` | 本次正常保存的普通入口 |
| `a_quota_bytes`, `b_quota_bytes` | 正常 A/B 初始值，不以默认值替代缺失输入 |
| `connection` | `landing_address/landing_listen/landing_port/reality_target/server_name/fingerprint/flow`；flow 空或 vision；广告地址与管理地址分别明确 |
| `maintenance_fingerprint` | 与初始 fingerprint 不同的显式维护值 |
| `marker`, `request_bytes`, `response_bytes` | 本次独立 marker 和实际请求/响应大小 |
| `tmpfs_bytes`, `runtime_budget_bytes`, `package_budget_bytes`, `process_memory_bytes` | 正整数；按实际 binary、运行数据和本次包暂存确定，物理内存前置不得跳过 |

source 和 landing 使用两个不同主机、独立 NodeID/DB/API/Core。
本题保存的正常 raw patch 只设 info 日志，原始运行日志留在私有证据中。A 恢复后单次检查 source→本题 landing 入口及 landing→本题 marker TCP 可达性；该检查不算认证/代理成功，仍须真实 marker。
固定官方 Core 的 VLESS→Freedom 默认拒绝 private/loopback，不能为测试修改受管 Relay 出口。
marker 绑定输入中的 landing 地址及已登记端口，只接受 peer 等于该 landing 地址；
source 直连必须得到真实 HTTP403，代理请求必须得到精确 marker/body 和 landing peer header，
原始 marker 日志保留 peer。source 同端口仍须空闲，用以区分入口直连与经落地的真实代理。
两机均需已经有可用的 Python 3、OpenSSH、
unshare/nsenter、mount、gzip、tar、sha256sum，及足够的私有 tmpfs/进程内存；
本地需足够保存逐文件原件与传输归档。成功隔离前置必须先在授权环境实核。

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
run-07 已实际通过上述首链、在线、计量去重及限制阶段；其后失败方向请求被空
POST body 拒绝，材料已按原 API 修正为 `{}`。run-08 进一步通过真实失败方向、
两端完整包、UI 修改/重开/旧包拒绝、当前 B0 受限重建与离线拒绝、UI 解除引用/删除
及已删包拒绝；最后 landing 普通 Push 因 F05 拒绝零业务计划而恢复旧运行配置，
故没有完整 `result.json`。两次原件分别保留在 assigned `.local/normal-reality-relay/`
对应 run 目录。原授权 F05 修复 `efdb14da`/`2319f50a` 后，run-10 已通过完整序列：
最后两端正常 Push 的 requested/running revision 一致且均 applied，landing active 配置
和固定官方 Core `lsi` 实际 handler 均仅 `xui-api`。原 run-08 失败仍保留，不改写为成功。

run-10 的唯一持久原件为 assigned `.local/normal-reality-relay/worker-20261020-10/`：
`result.json` 记录完整产品断言，`execution-release.json` 记录零实例/端口与正常基线保持，
`source-retention.json` / `landing-retention.json` 关联已核摘要、完整 manifest 和 SQLite；
构建实际源码、命令、三 binary 大小/hash及输入预算取同级 `build-successor-10/provenance.json`。
产品源码为 `2319f50a`，后续仅同步 PM 文档；不能拿 Go worktree 的父仓 VCS metadata
代替实际构建来源。整个 slot 的显式交回另取原 role-mailbox 交付报告及同级
`worker-slot-handback.json`，单次 run release 不代交权。

在线阶段保持一条实际 Relay 请求，直接读取固定官方 Core 的
`statsgetallonlineusers`：source 是普通 stat key，landing 是内部 service key；
同时原 owner snapshot 只把 source 普通 ID 投影到 Client 在线列表。
部署失败阶段仅让本次私有 bridge 的下一次 Core start 返回失败，检查落地失败时
source Apply 命令零新增、source 失败时 landing 原 applied Task 保持；恢复采用
脚本明确的新 Deploy 请求，不冒充产品自动重试。UI 更新/显式解除引用/删除的
浏览器操作与完整包、受限重建组合已接入：两端正常下载/预览完整包，UI 修改后旧版本包拒绝；新版 source 包在当前 B0 下走原 restore Task，核首次启动拒绝、当前计数/规则/source 保留及中心离线拒绝。最后 UI 显式解除引用再删除，两端旧包拒绝，正常单 Node Push 移除已删除 service。包暂存容量在每次调用前按实际输入大小核验，不能跳过不足前置。

`checkpoint.json` 只证明实际完成的首链；所有新增场景均须
获独占时段后实际执行。仅全部断言通过才写 `result.json` 的 `complete:true`；还必须核对独立的原件取回和执行权交还结果。没有 `complete:true`
不得称完整交付；PM 的不同输入亲验由 PM 本人执行。
