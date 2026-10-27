# Cloudflare DNS 的最小运行材料

从仓库根执行，使用 Go `/usr/local/go/bin`、Node/npm、Python3/OpenSSL 和 Chromium。构建直接复用 `web/build-production.sh`，运行的是原 `cmd/xpanel-controller`，包含生产 SPA、正常 Services/HTTP、同 SQLite/SecretCodec 和原 Task/Dispatcher。没有测试 provider 注入生产程序，也不启动任何 Node/SSH/证书操作。

## 本地完整证明

```sh
bash tools/proofs/cloudflare-dns/build.sh
bash tools/proofs/cloudflare-dns/run-local.sh "$PWD/.local/cloudflare-dns/NEW_RUN" 47812
node web/src/features/certificates/DNSRecordsManager.test.mjs
node tools/proofs/cloudflare-dns/task-receipt.test.mjs
/usr/local/go/bin/go test ./internal/controller/app -run TestCloudflareDNSProductionChain -count=1
```

`NEW_RUN` 必须尚无 DB/key；每次生成独立 key，重开复用这一 key，不能替换。`run-local.sh` 使用单独 Chromium、新 DB/正常生产 Controller；仅给该 Controller 显式 HTTPS_PROXY/本地 CA，将 production URL 的 SDK 请求送到 `local-peer.py`，它不会连接外部 Cloudflare。fixture token/key 不进入 stdout/截图/报告；peer记录仅method/path/安全DNS body。所有本地结果只能说明SDK协议、页面、Task/SQLite链，不能冒真实CF云端。

已有非秘密 `NEW_RUN/input.json` 原样消费；否则使用 Worker 预封输入或模板。`node_alias` 实际传给 seed，独立官方 SDK GET 明确传同一 `role/hostname/zone_id`，按 exact ID 排序后核对全部七字段记录投影，输出 `independent-get-comparison.json`。PM亲验在自己的新目录只读复制其预封 `pm-input-plan.json`，不改输入/seal；其 Node alias 为 `Otter DNS PM`、provider 为 `Otter CF PM`。PM预封Controller47813与默认Worker peer47813分时；本次Worker材料验证另用47912/47913，已TERM/wait交清。

浏览器在正常 Certificates 页保存 provider/hostname，选择已保存 Node/provider/hostname并读当前记录，再明确选择 New 或所选第二个 A 的 exact ID。覆盖独立 A/A/AAAA、非默认 exact ID 地址/TTL更新、AAAA更新、代理开/关、Cancel零POST、输入改后改回取消旧确认、真正SDK HTTP403和接收写请求后丢回包。原 Task 显示请求/before/mutation/observed/unknown，链接进入 `/tasks?task_id=...`。最后同DB/key新Controller及新浏览器回看旧终态；另一个旧runningDNS行保已记mutation只分类 unknown/process_interrupted，peer写计数不变。

运行原件为 `browser-proof.json`、`task-receipts.json`、`own-record-ids.json`、`browser-trace.json`、`peer-events.jsonl`、`peer-state.json`、`independent-sdk-get.json`、`independent-get-comparison.json`、`reopen-proof.json`，截图 `dns-page.png/tasks-page.png/reopen.png`，两进程日志 `controller-first.txt/controller-reopened.txt`。失败仍保原run和已有Task/IDs，不在同run盲重放。脚本EXIT沿TERM/wait交清原Controller/peer，DB/key及证据保留。

`DNSRecordsManager.test.mjs` 用明确组件fixture只证明迟到读取/接受隔离、API/target/input/unmount使旧确认失效、同一POST未settle禁止再次确认；没有进入生产SDK。Go集成测试实际BuildController/router/registry/runner/SQLite与官方SDK over HTTP，同时证明目标type不匹配和真实SQL保存失败在写前零mutation、403失败、408/5xx/丢回包未知以及已确认mutation但readback失败保mutation未知。历史证书行为仅复用基线定向测试。

`task-receipt.test.mjs` 只核浏览器实际调用的收据落盘函数：confirmed create后读回unknown，以及预期duplicate失败却意外成功，两者均在outcome断言抛错前保存安全Task与新ID。该证据是材料局部测试，不能声称上述异常已在真实CF发生。

## 已完成的云端窗口与原运行入口

PR2198 / current USER_REQUIREMENTS及原用户答复授权下述两固定名字，PR2200发布通用资源自主使用原则，decision3003/blocked3020缺输入已解除；以上local证明保当时零CF写的历史。原Worker先单写/交清、再PM独立窗口已实际完成，各8 Task/7完整成功及1真实duplicate拒绝，六个confirmed IDs已清理、原frt保持、四个Controller均已退出；继任按署名原件复用，不为接续重跑。真实token只原受限入口到进程stdin，run cf-token可为/dev/stdin链接，get/cleanup使用--token-file /dev/stdin；不复制原token/key或认证。以下保留原运行材料入口，仅限定固定zone `243ef87eab295c54686e4682ac2e1639` 的两对测试输入，正常产品不设测试白名单。

| actor（input.role / --actor） | hostname |
| --- | --- |
| W12-2194 | worker-dns-2192.frt.cc.cd |
| PM12-2192 | pm-dns-2192.frt.cc.cd |

fresh发现该actor的固定名字已有任何record则零写交PM。每人只建最多2A+1AAAA、exact own IDs更新/代理/独立读回，原frt与所有旧record保全；API成功不证明传播/Xray连通。PM用自己的不同Node/provider/输入/DB/key/process/browser独立亲验。以下命令示范Worker；PM使用其预封 `input.json`、`Otter DNS PM` alias，以及表内配对的 `--actor PM12-2192 --hostname pm-dns-2192.frt.cc.cd`，不另造工具或换zone/新名字。

本现场默认把 `api.cloudflare.com` 解析到 `198.18.1.158`，cloud-run-01 的官方读取在取得 HTTP 前失败。PM已用真实公网DNS实答 `104.19.192.177` 与正常TLS核恢复，只解包 `libnss-wrapper 1.1.15-2` 于其 ignored `network/`；手册及包保留在该目录。需要CF连接的Controller、官方probe/get/cleanup子进程使用以下同一进程环境，正常生产API URL/SNI/证书校验保持；未设用户/组wrapper，不改系统DNS，不启动本地peer/HTTP代理或增加CA：

```sh
export LD_PRELOAD=/work/xui/.worktrees/pm12-cloudflare-dns-2192/.local/cloudflare-dns/network/nss-wrapper/usr/lib/x86_64-linux-gnu/libnss_wrapper.so
export NSS_WRAPPER_HOSTS=/work/xui/.worktrees/pm12-cloudflare-dns-2192/.local/cloudflare-dns/network/hosts
export GODEBUG=netdns=cgo
```

hosts只含localhost及上述公开地址的api.cloudflare.com。CGO正常动态链接的原Controller binary直接复用；先在自身相同环境做官方Zone/原frt/固定名全list，失败零写交事实。Worker cloud-run-02 的 `run-cloud.py` 仅在既有运行材料中设置这三项子进程环境、换新run并直接读取已知token入口到stdin；cloud-run-01全部失败原件保持，不重跑local矩阵。

准备一个新的受限 ignored run目录，将非秘密模板复制为`input.json`。`controller-key`使用严格32-byte paddedBase64文件；`cf-token`由PM指定的受限来源提供，不输出、上传或提交。外部窗口不要配置本地peer、HTTPS_PROXY或SSL_CERT_FILE；自行检查进程实际环境。沿已有生产启动输入建立新DB/key：

```sh
bash tools/proofs/cloudflare-dns/start.sh "$PWD/.local/cloudflare-dns/REAL_RUN" 47812
```

另一个终端通过`seed.py`建立无SSH操作的独立saved Node，或在正常Nodes页保存PM指定Node，并将其确切ID/alias写入 `REAL_RUN/seed.json`。浏览器依赖安装在该run的`browser-deps`（与本地入口同版Playwright1.63.0）。操作入口：

```sh
python3 tools/proofs/cloudflare-dns/seed.py --base http://127.0.0.1:47812 --run "$PWD/.local/cloudflare-dns/REAL_RUN" --alias 'Tern DNS Worker'
node tools/proofs/cloudflare-dns/browser.mjs "$PWD/.local/cloudflare-dns/REAL_RUN" http://127.0.0.1:47812 external
```

此入口仅从run内`cf-token`读取秘密，正常页保存后清空token再截图。它首先official GET确认空，再明确创建第一个幸存A；明确重复同值New用真实CF拒绝证明failed，意外接受则当次断言失败、保原Task/创建收据并停止，不能继续新增。随后创建目标第二A/AAAA、精确更新/代理开关；无本地故障注入。每次取得安全Task立即保存`task-receipts.json`，所有本run create且有confirmed mutation.id的IDs在outcome断言前持久到`own-record-ids.json`，包括读回unknown与duplicate意外创建。异常停止后续写，保原件，不retry/自动rollback或猜未知ID。

独立官方GET不导入XUI领域实现，只读SDK与安全投影；从同一个严格受限token-file取得Bearer，显式zero retries：

```sh
/usr/local/go/bin/go run ./tools/proofs/cloudflare-dns/get --token-file "$PWD/.local/cloudflare-dns/REAL_RUN/cf-token" --zone 243ef87eab295c54686e4682ac2e1639 --actor W12-2194 --hostname worker-dns-2192.frt.cc.cd > .local/cloudflare-dns/REAL_RUN/independent-sdk-get.json
```

停止原Controller（TERM并wait其退出），同DB/key原`start.sh`重开，再用新浏览器到正常Certificates页重新选择/read和exact Tasks链接；原 Task保终态，旧未完只分类、不恢复admission。云段的正常重开不注入fixture row，也不重复运行`external`创建入口；用独立新浏览器纯回看入口（不重建provider/hostname或注入fixture）：

```sh
node tools/proofs/cloudflare-dns/browser.mjs "$PWD/.local/cloudflare-dns/REAL_RUN" http://127.0.0.1:47812 reopen > .local/cloudflare-dns/REAL_RUN/reopen-output.txt
```

此入口读取原Task和当前记录、打开exact Task页面，断言零POST。

单写窗口最后由Worker/PM明确清理自己新建且有creation receipt的exact IDs，清理入口不是产品DNS删除能力：

```sh
/usr/local/go/bin/go run ./tools/proofs/cloudflare-dns/cleanup --token-file "$PWD/.local/cloudflare-dns/REAL_RUN/cf-token" --own-ids-file "$PWD/.local/cloudflare-dns/REAL_RUN/own-record-ids.json" --zone 243ef87eab295c54686e4682ac2e1639 --actor W12-2194 --hostname worker-dns-2192.frt.cc.cd > .local/cloudflare-dns/REAL_RUN/cleanup-receipts.jsonl
```

该入口只取本run即时持久的own IDs，至多三个不同exact ID；先GET核全部ID/该actor配对name/A或AAAA，再逐个SDK Delete一次，保存已确认删除ID；失败/unknown停止，不重跑全部列表。随后独立GET证明该测试hostname空、保原Task/请求/前态/运行原件，并交清Controller及CF窗口给PM。没有新增DNS传播/证书/Node/服务器矩阵。

本次Worker真实运行原件为assigned `.local/cloudflare-dns/cloud-run-02/`，详见Task末尾“Worker真实Cloudflare结果与控制交清”：8正常POST/原Task中7个完整mutation/Get success，1个明确duplicate真实HTTP400/CF81058拒绝；七字段独立GET一致，同DB-key新process/browser原8 Task保留且零POST，三个confirmed IDs逐项Get/Delete后官方同名空、原frt前后保持、两Controller TERM/wait exit0/端口交清。`cloud-evidence-audit.json`回指实际Task/SQLite/GET/删除原件，DB/key及三截图保留。此为真实API产品链证据，不说明DNS传播或Xray连通；cloud-run-01网络失败、本地peer的403/丢包/旧running分类原件保持各自限制，不覆盖或冒真云段。

PM独立不同封存input/新DB-key/本人binary/browser的真实原件为PM assigned `.local/cloudflare-dns/pm-cloud-run-01/`，同样8 Task、7完整成功及1真实HTTP400/CF81058拒绝、全七字段独立GET/同key回看、Cancel/reopen0POST、三own IDs清理和两进程exit0。原额外SQL直接等式未通过，差异仅七条DB status=success/HTTP=succeeded；继任`successor-status-mapping-verification.json`独立核原源码mapper及其它八个JSON字段保持，不把audit的nine_fields_exact冒作直接SQL相等。准确结论及原件保全取唯一Task。
