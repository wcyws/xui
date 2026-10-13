# 单次命令生产证明

在已集成本题产品提交的 checkout 中运行。只使用原 normalbuild、新嵌入 SPA Controller、同库 Task、真实 VM 与原 Tasks；运行目录须不存在，远端 `remote_directory` 须不存在。运行期间由操作者独占 VM 写入，结束后移交 PM。认证只在运行时读取原受限 profile，不复制到输入或证据。

```sh
export PATH=/usr/local/go/bin:$PATH
web/build-production.sh
python3 -m venv /work/xui/.local/pm13-custom-command-2041/worker/venv
/work/xui/.local/pm13-custom-command-2041/worker/venv/bin/pip install paramiko
npm install --prefix /work/xui/.local/pm13-custom-command-2041/worker/browser-deps playwright
/work/xui/.local/pm13-custom-command-2041/worker/venv/bin/python tools/pm13-custom-command/run.py \
  --manifest tools/pm13-custom-command/example-input.json \
  --run /work/xui/.local/pm13-custom-command-2041/worker/NEW-RUN \
  --binary web/xpanel-controller \
  --playwright /work/xui/.local/pm13-custom-command-2041/worker/browser-deps/node_modules/playwright/index.mjs \
  --chromium /home/capi/.cache/ms-playwright/chromium-1237/chrome-linux64/chrome
```

PM 可直接替换 `--manifest` 为其独立冻结输入。材料按 JSON 正常解析，将 `command` 原字符串填入 UI；不生成、重写或替换 expected。另一次运行需新远端目录及新 run；旧原件保持。`example-input.json` 为 Worker 输入，不能替代 PM oracle。

五个 case ID 为 `success/failure/disconnect/interrupted/queued`，各含完整 command 与 `exit_code`，并可给 `stdout/stderr` 精确文本或 `stdout_prefix/stderr_prefix`。manifest 含 `node_alias` 和 `remote_directory`。有意效果文件分别为 `once.txt/disconnect.txt/interrupted.txt/queued.txt`，前三各一行，queued 不产生效果。认证 profile 的空/0 SSH port 用实际默认 22。

入口准备 fresh DB 与随机持久 key、保存原 normalbuild binary，然后执行 review/Cancel 零 POST、Confirm 一次 202、exit0/23/断连，以及真实 running/queued 后强制停止 Controller。同 DB/key 新 Controller 和每个新 browser 从原 Tasks 回看；不重放命令。断连后原 SSH pool 可能保 dead transport，证明阶段正常重开 Controller 得到新 pool，不重试旧命令、不改 provider。运行结束或验证失败均停止 Controller/browser 与本目录匹配的远端命令及其子进程，并保存停止原件。Worker 示例在杀 SSH 子进程前留 0.2 秒发送窗口；立即杀父进程可能阻止前缀进入传输，未知结果只保证保留实际收到的输出。PM 原冻结输入保持独立。

原件包括 accepted envelope、POST 记录、review/Tasks HTML、Tasks DOM 日志、GET/SQL/SSE、逐流文本、远端效果、完整独立表/schema 快照、seed/build 及进程日志。脚本核 SQL=GET=SSE=DOM、输出与外部 expected、真实 exit/unknown、效果次数和 Task/log 之外的 DB 状态。`result.json` 保存 hash 和停止事实；不只输出 PASS。当前 VM 证明为 Debian12/root/bash；不宣称生产账号均 root、Core/配置/限额 ready 或二进制输出原件下载。非0 exit 的双流保留，因原 SSH API 无独立 EOF 证据，`output_complete=false`。

最小开发检查：

```sh
PATH=/usr/local/go/bin:$PATH go test ./internal/controller/systemops ./internal/controller/httpapi/systemops ./internal/controller/app ./internal/controller/httpapi
node web/tests/SystemPage.component.test.mjs
node web/tests/restApiClient.contract.test.mjs
```
