# 单节点网络调优亲验入口

在包含本变更的 assigned 树先执行 `PATH=/usr/local/go/bin:$PATH web/build-production.sh`，立即把 `web/xpanel-controller` 保存到本次新目录。入口接受外部输入和指定正常 binary；不复用其他任务的 DB/key、binary 或结果。

```sh
/work/xui/.local/pm13-network-tuning-2044/venv/bin/python tools/pm13-network-tuning/run.py \
  --input tools/pm13-network-tuning/example-input.json \
  --run /work/xui/.local/pm13-network-tuning-2044/worker/run-UNIQUE \
  --binary /absolute/path/to/saved/xpanel-controller \
  --playwright /work/xui/.local/pm13-custom-command-2041/pm-browser-deps/node_modules/playwright/index.mjs \
  --chromium /home/capi/.cache/ms-playwright/chromium-1237/chrome-linux64/chrome
```

PM用自己的冻结 `pm-input.json` 与 `pm-run-*`。两组 baseline 的三个值都须与目标不同，且内核支持；输入 literal 不在脚本中替换为 Worker 值。私有 VM profile 只从本机受限文件读取，port 0 使用 22；唯一目标 10.1.2.22。运行期须独占 VM 写权限，默认 polling 保持；本轮 VM 的 `xnode` 真实不可用，这项前提直接核验，不注入 fake snapshot。

脚本独占创建新 run，保存 binary、随机持久 key、完整 schema/行/列/BLOB 原件、GET/SSE/Tasks DOM、每次真实远端退出与双流。Go seed 仅创建本题 Node、加密凭据，并用原 SSH manager 的 ObserveHostKey 实际观察与保存协商公钥；另建非空独立 Draft/Client/Binding/A-B/贡献/历史 revision-applied 与历史 Task。执行用正常 executable/嵌入 SPA/原认证 SSH。

依次证明完整 review/Cancel 零 POST、Confirm 一次原 202、三个运行值和 marked 文件准确回读；然后仅对本题文件暂设 immutable，使真实持久写入失败并保持 runtime matched/partial、原非零阶段退出。停止原 Controller 后 seed 七种历史 queued/running，同 DB/key 新 Controller/browser 回看原 Task/日志，不恢复执行授权。若 FS 不支持 immutable，保原失败并恢复现场，向 PM 给出实际退出及最短真实只读挂载建议，不伪造通过。

结束以 SIGTERM 正常退出本题 Controller/browser，清本题 immutable，恢复原三个运行值及本题文件的原内容/缺失、owner/mode。其他 sysctl 文件、当前 qdisc、boot、/etc/xui、/var/lib/xui 与当前 Core 配置的哈希保持，旧材料不改。`result.json` 给真实 Task ID/持久失败退出、重开/保全/清理事实；`sha256.json` 保存产物清单，失败原件同样保留。

applied 仅证明本次三项运行回读及标准 sysctl.d 输入字节；不证明重启后必然生效、现有连接/全部应用切换、加速或 Core/config/limit ready。该入口不重启、不加载全部 sysctl、不改 tc，也不自动重试或回滚业务操作；末尾恢复仅属本题测试现场清理。
