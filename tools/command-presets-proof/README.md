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

## 已分配 Node 的真实远端证明

已有明确的唯一 writer、固定 host pin 和专用 key 时，在上述命令增加 `--ssh-profile /path/to/restricted-profile.json`，使用独立输入和新 run 目录。该 profile 只在运行时提供 `host`、`ssh_port`、`username`、`ssh_identity_file` 和 `known_hosts_file`。SSH 严格校验已固定 host key；正常 Controller 用 private_key Credential API、保存的 Node 与原 test-ssh 路径建立连接，执行前将新库持久的 Node trust 与固定指纹比对。响应证据不含私钥。

输入的 `remote` 对象声明 `directory`（本题已分配且空缺的 `/tmp/xui-pm13-2235-*`）、`marker_file`、一次标记的完整 `marker`、完整 `stdout`、`stderr` 及 `exit_code: 0`。独立 `edited_command` 是从原编辑框显式提交的完整 shell 文本。命令应只对该标记追加一次并输出预期双流。运行器创建独占空目录，在实际 Cancel 前后检查标记不存在，再在正常浏览器重新载入、编辑、取消及重新核对后显式 Confirm 一次。只有该次匹配请求可通过浏览器路由，重复和错误请求会被拦下并留证。

- `accepted-http.json` 保存原 POST/202 请求与响应；`submit-intent.json` 保存 Confirm 前的 DOM 文本与 Cancel 计数。运行器只对原 Task ID 发 GET，交叉比较原 SSE、正常 Tasks DOM、SQLite Task/日志、两流原始字节与预先输入。
- 使用同 DB/key 再开正常 Controller、Chromium，回读原库、删除明确的另一条保存记录并回看同 Task/日志。两次观察的标记字节均须等于声明的一次效果，SQLite 仅有一个 Task。
- Controller 正常退出且完整留存证据后，只清理本次目录中内容与身份均匹配的标记和该空目录。失败或 unknown 时，原请求、run 目录和远端现场留存供同一 Task 的只读核查。运行者按原单写归属完成 VM 前后态对照和写入权交回。
