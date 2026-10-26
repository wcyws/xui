# Cloudflare DNS 的最小运行材料

从仓库根执行，使用 Go `/usr/local/go/bin`、Node/npm、Python3/OpenSSL 和 Chromium。构建直接复用 `web/build-production.sh`，运行的是原 `cmd/xpanel-controller`，包含生产 SPA、正常 Services/HTTP、同 SQLite/SecretCodec 和原 Task/Dispatcher。没有测试 provider 注入生产程序，也不启动任何 Node/SSH/证书操作。

## 本地完整证明

```sh
bash tools/proofs/cloudflare-dns/build.sh
bash tools/proofs/cloudflare-dns/run-local.sh "$PWD/.local/cloudflare-dns/NEW_RUN" 47812
node web/src/features/certificates/DNSRecordsManager.test.mjs
/usr/local/go/bin/go test ./internal/controller/app -run TestCloudflareDNSProductionChain -count=1
```

`NEW_RUN` 必须尚无 DB/key；每次生成独立 key，重开复用这一 key，不能替换。`run-local.sh` 使用单独 Chromium、新 DB/正常生产 Controller；仅给该 Controller 显式 HTTPS_PROXY/本地 CA，将 production URL 的 SDK 请求送到 `local-peer.py`，它不会连接外部 Cloudflare。fixture token/key 不进入 stdout/截图/报告；peer记录仅method/path/安全DNS body。所有本地结果只能说明SDK协议、页面、Task/SQLite链，不能冒真实CF云端。

浏览器在正常 Certificates 页保存 provider/hostname，选择已保存 Node/provider/hostname并读当前记录，再明确选择 New 或所选第二个 A 的 exact ID。覆盖独立 A/A/AAAA、非默认 exact ID 地址/TTL更新、AAAA更新、代理开/关、Cancel零POST、输入改后改回取消旧确认、真正SDK HTTP403和接收写请求后丢回包。原 Task 显示请求/before/mutation/observed/unknown，链接进入 `/tasks?task_id=...`。最后同DB/key新Controller及新浏览器回看旧终态；另一个旧runningDNS行保已记mutation只分类 unknown/process_interrupted，peer写计数不变。

运行原件为 `browser-proof.json`、`task-receipts.json`、`browser-trace.json`、`peer-events.jsonl`、`peer-state.json`、`independent-sdk-get.json`、`reopen-proof.json`，截图 `dns-page.png/tasks-page.png/reopen.png`，两进程日志 `controller-first.txt/controller-reopened.txt`。失败仍保原run和已有Task/IDs，不在同run盲重放。脚本EXIT沿TERM/wait交清原Controller/peer，DB/key及证据保留。

`DNSRecordsManager.test.mjs` 用明确组件fixture只证明迟到读取/接受隔离、API/target/input/unmount使旧确认失效、同一POST未settle禁止再次确认；没有进入生产SDK。Go集成测试实际BuildController/router/registry/runner/SQLite与官方SDK over HTTP，同时证明目标type不匹配和真实SQL保存失败在写前零mutation、403失败、408/5xx/丢回包未知以及已确认mutation但readback失败保mutation未知。历史证书行为仅复用基线定向测试。

## 最后依赖：已获准的 Worker 云端窗口

当前 decision3003 **尚未授权新hostname写入**，以上步骤不读取原资源token/profile。本段只能在 PM12-2192 明示原用户已授权并指定 Worker 单写窗口后执行。唯一目标为 `worker-dns-2192.frt.cc.cd`，fresh发现已有任何record则零写交PM。只建最多2A+1AAAA、exact own IDs更新/代理/独立读回，原frt与所有旧record保全；API成功不证明传播/Xray连通。PM用自己的不同Node/provider/输入/DB/key/process/browser独立亲验。

准备一个新的受限 ignored run目录，将非秘密模板复制为`input.json`。`controller-key`使用严格32-byte paddedBase64文件；`cf-token`由PM指定的受限来源提供，不输出、上传或提交。外部窗口不要配置本地peer、HTTPS_PROXY或SSL_CERT_FILE；自行检查进程实际环境。沿已有生产启动输入建立新DB/key：

```sh
bash tools/proofs/cloudflare-dns/start.sh "$PWD/.local/cloudflare-dns/REAL_RUN" 47812
```

另一个终端通过`seed.py`建立无SSH操作的独立saved Node，或在正常Nodes页保存PM指定Node，并将其确切ID/alias写入 `REAL_RUN/seed.json`。浏览器依赖安装在该run的`browser-deps`（与本地入口同版Playwright1.63.0）。操作入口：

```sh
python3 tools/proofs/cloudflare-dns/seed.py --base http://127.0.0.1:47812 --run "$PWD/.local/cloudflare-dns/REAL_RUN" --alias 'Tern DNS Worker'
node tools/proofs/cloudflare-dns/browser.mjs "$PWD/.local/cloudflare-dns/REAL_RUN" http://127.0.0.1:47812 external
```

此入口仅从run内`cf-token`读取秘密，正常页保存后清空token再截图。它首先official GET确认空，再明确创建第一个幸存A；明确重复同值New用真实CF拒绝证明failed，意外接受则当次断言失败、保原Task/创建收据并停止，不能继续新增。随后创建目标第二A/AAAA、精确更新/代理开关；无本地故障注入。每次Task读取立即保存`task-receipts.json`；已确认创建的IDs保存`own-record-ids.json`。写回丢失的unknown只读核原Task/官方记录交PM，不猜ID/新建替代/自动重试。

独立官方GET不导入XUI领域实现，只读SDK与安全投影；从同一个严格受限token-file取得Bearer，显式zero retries：

```sh
/usr/local/go/bin/go run ./tools/proofs/cloudflare-dns/get --token-file "$PWD/.local/cloudflare-dns/REAL_RUN/cf-token" --zone 243ef87eab295c54686e4682ac2e1639 --hostname worker-dns-2192.frt.cc.cd > .local/cloudflare-dns/REAL_RUN/independent-sdk-get.json
```

停止原Controller（TERM并wait其退出），同DB/key原`start.sh`重开，再用新浏览器到正常Certificates页重新选择/read和exact Tasks链接；原 Task保终态，旧未完只分类、不恢复admission。云段的正常重开不注入fixture row，也不重复运行`external`创建入口；用独立新浏览器纯回看入口（不重建provider/hostname或注入fixture）：

```sh
node tools/proofs/cloudflare-dns/browser.mjs "$PWD/.local/cloudflare-dns/REAL_RUN" http://127.0.0.1:47812 reopen > .local/cloudflare-dns/REAL_RUN/reopen-output.txt
```

此入口读取原Task和当前记录、打开exact Task页面，断言零POST。

单写窗口最后由Worker/PM明确清理自己新建且有creation receipt的exact IDs，清理入口不是产品DNS删除能力：

```sh
/usr/local/go/bin/go run ./tools/proofs/cloudflare-dns/cleanup --token-file "$PWD/.local/cloudflare-dns/REAL_RUN/cf-token" --own-ids-file "$PWD/.local/cloudflare-dns/REAL_RUN/own-record-ids.json" > .local/cloudflare-dns/REAL_RUN/cleanup-receipts.jsonl
```

该入口先GET核全部ID/name/A或AAAA，再逐个SDK Delete一次，保存已确认删除ID；失败/unknown停止，不重跑全部列表。随后独立GET证明测试hostname空、保原Task/请求/前态/运行原件，并交清Controller及CF窗口给PM。没有新增DNS传播/证书/Node/服务器矩阵。
