# System 自存快捷命令本地生产证明

使用正常嵌入 SPA 的 Controller、SQLite 和 Chromium。需要 Go、npm、Node、Python 3.11 及已有的 Playwright 和 Chromium。执行下面的命令，给出独立 JSON 输入以及尚不存在的运行目录。

```sh
export PATH=/usr/local/go/bin:$PATH
GIT_DIR="$(git rev-parse --absolute-git-dir)" \
GIT_WORK_TREE="$(git rev-parse --show-toplevel)" \
  bash web/build-production.sh
python3 tools/command-presets-proof/run.py \
  --manifest tools/command-presets-proof/example-input.json \
  --run "$PWD/.local/command-presets/local-example" \
  --binary web/xpanel-controller \
  --playwright /path/to/playwright/index.mjs \
  --chromium /path/to/chrome
```

构建时将 Git 环境指向当前工作树，避免 Go 1.25 在嵌套 linked worktree 使用外层仓库的版本。运行器用 `go version -m` 核对 clean HEAD。

输入里的 `create`、`update` 和 `other` 均含完整 `name` 和 `command`。前两组由网页 textarea 输入，用 LF。第三组经真实 POST 保存，可包含 CRLF，用于检查原值载入与精确删除。三个保存文本与 `edited_command` 可分别声明。主记录先于本地 Node 注册完成保存及更新。`other.name` 须与更新后的名称精确不同。样例保留空白、单双引号、UTF-8、Tab、多行和无末 LF。

- `*-http.json` 保存实际请求、状态、响应头和快捷库的原响应文本。库以外的原浏览器 GET 分列记录路由和状态。本地 Node 的临时凭据仅经正常 API 注册，证据只含其安全响应。
- `*-sqlite.json` 保存各阶段五字段行、名称和命令十六进制、真实 migration 元数据以及 Task/日志行数。同 DB/key 新进程重开时，对照首进程逐条比较 migration 元数据。
- `*-dom.json` 与 `*-dom.html` 保存表单和列表值、实际 Node/原命令确认文本、同值载入消除旧确认、Cancel 请求计数以及精确删除前后观察。Chromium 将 textarea 的 CRLF 显示值归为 LF，核对区的原始文本仍取实际执行编辑器状态中的字符串。
- `controller-*.log`、`go-build-metadata.txt`、`build-identity.json` 和 `result.json` 分别记录正常启动/停止、所用二进制与本地结果。运行目录含私有 DB/key，单独保管。

运行使用本机环回的已绑定无监听端口作为 Node 目标。原 Node 读取和轮询照常运行，连接拒绝可在 Controller 日志观察。浏览器记录任何命令提交尝试，并在本地证明时阻断该路径。通过条件是尝试为零、Task 和日志行均为零。真实 Confirm/Task/认证 SSH 双流、退出和唯一效果属于后续资源区间，沿原 #2041 入口继续验证。
