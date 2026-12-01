# System TCP 线路调优验证

使用本提交的常规生产构建，先把 SPA 嵌入 Controller。需要项目支持的 Go、Node.js、npm，以及本机 Playwright 和 Chromium。

```sh
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
web/build-production.sh
```

在本次独立中心工作目录创建数据目录和新密钥。重启读回时使用同一套数据和密钥。以下监听只对本机开放，经过固定 Compose 部署时使用分配的中心地址和 HTTP 端口。

```sh
mkdir -m 700 "$ROUTE_DATA"
(umask 077 && openssl rand -base64 32 > "$ROUTE_DATA/controller.key")
XUI_CONTROLLER_DB_PATH="$ROUTE_DATA/controller.db" \
XUI_CONTROLLER_SECRET_KEY_FILE="$ROUTE_DATA/controller.key" \
XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1 \
XUI_CONTROLLER_HTTP_PORT=28428 \
XUI_CONTROLLER_HTTPS_ENABLED=false \
web/xpanel-controller
```

在中心正常节点页面保存资料。应用和恢复需要对所选节点完成 SSH 测试和适用的身份确认。选用获授权且可以通过独立途径恢复的 Linux 节点，执行账号需能写九项运行值及 `/etc/sysctl.d/99-xui-route-tuning.conf`。执行前从独立 SSH 读出以下九项及文件类型和字节，保存为外部期望。记录原文件缺失，或另存已有 XUI 专用普通文件的准确字节。第一行为 `# XUI route TCP tuning (managed)`。后续分别从节点直接读回应用后的现值和恢复后的原值。

```sh
LC_ALL=C sysctl net.core.default_qdisc net.ipv4.tcp_congestion_control \
  net.ipv4.tcp_wmem net.ipv4.tcp_rmem net.core.wmem_max net.core.rmem_max \
  net.ipv4.tcp_notsent_lowat net.ipv4.tcp_mtu_probing net.ipv4.tcp_slow_start_after_idle
```

## 预览与取消

用测试节点 ID 替换 [样例](route-example.json) 的占位符，`expected` 使用同一 ID。带宽用 Mbps，RTT 用 ms，丢包用百分数，内存用 MiB。接收窗选项为 `small`、`large`、`unlimited`、`unknown`，或 `exact` 加 `bytes`。直连用 `mode=direct`，省略 `relay` 和 `second_hop`。程序中转用 `mode=proxy`。DNAT 用 `mode=dnat`，中转在 `settings_by_node` 的预期为 `null`。逐端九值放入 `expected.settings_by_node`。可加 `links`、`window_max_mbps` 与 `endpoint_directions`，对照测量段、收发对象和推导。

```sh
export NETWORK_TUNING_PLAYWRIGHT=/path/to/playwright/index.mjs
export NETWORK_TUNING_CHROMIUM=/path/to/chrome
node tools/pm13-network-tuning/route-browser.mjs \
  /path/to/new-preview-evidence http://127.0.0.1:28428 preview /path/to/preview-input.json
```

脚本通过正常 System 预览两次，分别取消和更改输入后改回，保存原 HTTP 请求与响应、已显示文本和页面、前后 Task 列表。若需证明预览零 SSH，同时保存两个节点的入站连接记录。System 的原 BBR/FQ/TFO 入口仍可单独核对。

## 逐端应用

在上述预览输入的顶层增加一个 `target_node_id`，一次指定一个可应用端点。使用下列字段扩展 `expected`。所有九值字段为固定名称到字符串的映射，缺项可用 `null` 记录失败证据。文件状态示例为 `{"state":"absent","content_base64":null}` 或 `{"state":"owned","content_base64":"<原文件完整 Base64>"}`。

- `outcome` 和可选 `status`。成功使用 `applied` 和 `succeeded`。负控用预先确定的终态。
- `before_values`、`after_values`、`before_file`、`after_file`。成功应用的 `after_file` 是标记首行后按上列键顺序写出的 `key = value` 九行与最后的 LF。文件写入成功仍需做实际字节回读。

```sh
node tools/pm13-network-tuning/route-browser.mjs \
  /path/to/new-apply-evidence http://127.0.0.1:28428 apply /path/to/apply-input.json
```

脚本先打开确认并取消，再打开该端点确认并单击一次。202 中原 Task ID 保存在 `apply-response.json`。脚本点任务链接，从正常 Tasks 读该 ID 的结果和真实日志，保存 `task-response.json` 与 `tasks-display.json`。应用后一旦 Task 结果或现态未确认，先回看原 Task 并核节点。另一端用另一份明确输入与结果目录执行。

## 从原 Task 恢复

从本次原应用的 `apply-response.json` 取 `body.data.id`。为这个节点保存恢复输入，使用同一份独立记录中的九个原值和文件原态。

```json
{
  "target_node_id": "<该节点 ID>",
  "original_task_id": "<原应用 Task ID>",
  "expected": {
    "original_values": { "<九项键>": "<原值>" },
    "original_file": { "state": "absent", "content_base64": null },
    "outcome": "restored",
    "status": "succeeded",
    "after_values": { "<九项键>": "<原值>" },
    "after_file": { "state": "absent", "content_base64": null }
  }
}
```

```sh
node tools/pm13-network-tuning/route-browser.mjs \
  /path/to/new-restore-evidence http://127.0.0.1:28428 restore /path/to/restore-input.json
```

脚本先打开恢复核对并取消，再从同节点和原 ID 单独确认。保存确认框的九个原值和文件原态、新恢复 Task 及日志、原 Task 前后读回。向量按字段比较，文件按实际字节比较。测试节点现态若不属于已保存的前态或本次应用已观察到的写入，页面显示冲突和对应任务证据。恢复完成后从节点独立读九项和文件，再用同库同密钥重开中心，在 `/tasks?task_id=<原 ID>` 回看应用与恢复。

## 计算来源

XUI 直接移植 MIT tcpfit 固定提交 `38fbf5af30daf87735f2ffbc5e0905033ee2b86e` 的 `calc_bdp`、`calc_buf_max`。Omnitt V6 的公开 UI 提供拓扑、实测输入与提示参考，原九键生成请求由该站服务端处理。Linux 参数和 qdisc 支持判定按内核定义。 [tcpfit 固定源码](https://github.com/Kylin010/tcpfit/blob/38fbf5af30daf87735f2ffbc5e0905033ee2b86e/tcpfit.sh#L709-L752) · [Omnitt 固定脚本](https://omnitt.com/_next/static/chunks/3015c52a62ebab9a.js) · [内核 sysctl 文档](https://docs.kernel.org/networking/ip-sysctl.html)
