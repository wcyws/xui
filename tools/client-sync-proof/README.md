# Client B 最近成功登记尝试

从 assigned checkout 运行。`input.example.json` 是 Worker Tern 输入；独立亲验传入自己的 input，runner 在动作前仅由输入封存 oracle，绝不从产品结果生成预期。准备复用 `tools/node-a-cycle-proof`（原 `client-b-cycle-proof/run.py` 的 preparation）；原正常 Controller/嵌入 SPA、认证 SSH/CLI/UDS/Agent/官方 Xray 均是真实程序。私有 systemctl/busctl adapter 只控制本题真实 Core/Agent，不调用宿主服务，不代表宿主 systemd 验收。

需要本树 `npm ci --prefix web`、Go、Python venv 的 paramiko、外置 Playwright 模块/Chrome、官方 Xray 26.7.28（SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`）。不修改依赖 manifest。全部运行根与编译产物放本树 `.local/`。例：

```sh
TASK_ROOT="$PWD/.local/client-sync-worker-2168"
mkdir -p "$TASK_ROOT/assets"
go build -ldflags='-s -w' -o "$TASK_ROOT/assets/driver" ./tools/node-a-cycle-proof
go build -ldflags='-s -w' -o "$TASK_ROOT/assets/xnode" ./cmd/xnode
go build -ldflags='-s -w' -o "$TASK_ROOT/assets/xnode-agent" ./cmd/xnode-agent
npm --prefix web run build
cp -a web/dist/. internal/controller/app/spa/dist/
go build -ldflags='-s -w' -o "$TASK_ROOT/assets/xpanel-normal" ./cmd/xpanel-controller
python3 tools/client-observation-proof/observe.py "$TASK_ROOT/assets/overlay"
go build -ldflags='-s -w' -overlay "$TASK_ROOT/assets/overlay/overlay.json" -o "$TASK_ROOT/assets/xpanel-observed" ./cmd/xpanel-controller
node tools/client-sync-proof/browser.mjs --tests
npm --prefix web run typecheck
```

`xpanel-observed` 只复用原 append-only SQL/SSH stack/time observer，无替代 provider、scheduler 或业务行为。正常无 overlay binary 也会用同 DB/key 重开并由新 browser 消费。完整 schema、实际全部表/列/typed 值/BLOB 前后快照直接复用 `tools/client-observation-proof/db.py`，不排除新表、Task 或 raw。

原 preparation driver 的 VLESS probe 向本题 child 内 `127.0.0.1:traffic_port` 的受控 HTTP source 读取4096字节，产生真实官方 Core Client counter，供原30秒 default polling 自动走 F11→F12。无流量时 snapshot Clients 可以为空，不能据此要求 F12。source 进程继承已纳管 namespace/child，其内存计入160MiB过程估算；不写 counter/receipt fixture。

```sh
"$TASK_ROOT/venv/bin/python" tools/client-sync-proof/run.py \
  --input tools/client-sync-proof/input.example.json \
  --root "$TASK_ROOT/budget-new" --binaries "$TASK_ROOT/assets" \
  --core "$TASK_ROOT/assets/xray" \
  --browser "$TASK_ROOT/browser-deps/node_modules/playwright/index.mjs" \
  --mode budget
```

budget 不连接 VM。`--mode preflight` 只读 fresh 核查；`--mode run --serial-lease <PM实际交付标识>` 才可新写，运行根每次新建。资源仅 `.22` `/run/xui-client-sync-2168`、`/sys/fs/cgroup/xui-client-sync-2168` 与输入中的已授权候选端口。首 runtime 页前所有直接 writer/holder 入 child，核实际 cgroup/charge，再创建私有 tmpfs；生产 SSH/SFTP 后代继承 private sshd 的 child。预算保留 InitNode 的一次 Agent 副本峰值，删本题可再生副本/driver 后才启动正常进程。原正常 Core 配置必须从其实际 cmdline 解析并按 `/etc/xui/core/config.json` 的 mode/owner/字节/hash 前后核对。

现场覆盖正常 Clients 保存→原 F12/一真 complete 收据+一失联目标→GET；manual Task、自动 B cadence、default polling；普通后续不改原 Task/自动历史；精确 expiry 纳秒/目标变化、空与缺 policy、真实最终 SQL 失败的 unknown、真实存储解码失败/显式恢复、原身份/Binding/B 编辑保持、同 DB/key 新正常 PID/browser。跨独立 SQLite/F12 的 A/B 次序、登记/完成真实 SQL 失败与原 cause、安全解码/关联及前向迁移/重开由对应 `TestRecordedClientSync*`、`TestClientSync*` 覆盖；这些中心顺序试验明确不是 Node 验收。

每次 HTTP、命令和 browser 原件使用唯一名称，全部失败保留。检查 `oracle.json`、input seal、source/binary hashes、`executions.json`、原 stdout/stderr/exit、HTTP/browser PNG/JSON、完整 DB 快照、原 Node stdout/持久 raw、runtime trace 和后台来源分类。退出先排空本人 Controller/Agent/Core/private SSH/namespace，保留所有独有动态字节到本地 archive 并逐 hash 核对，才释放 holder、空 child/root；正常服务/实际 Core 配置保持。失败收集或排空不成立时保留精确身份和原件，沿 PM 原链处理，不能报告 lease 已交回。
