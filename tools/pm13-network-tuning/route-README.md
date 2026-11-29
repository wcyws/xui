# System TCP 线路调优验证

在本提交的工作树，用常规生产构建将 SPA 嵌入 Controller。需要项目支持的 Go、Node.js、npm，以及本机 Playwright 和 Chromium。

```sh
web/build-production.sh
```

用独立数据目录启动该二进制。以下变量分别指向本次中心的新数据库、持久密钥文件和可访问的监听地址。密钥文件由部署者保管，可用 `openssl rand -base64 32` 生成。

```sh
XUI_CONTROLLER_DB_PATH="$ROUTE_DATA/controller.db" \
XUI_CONTROLLER_SECRET_KEY_FILE="$ROUTE_DATA/controller.key" \
XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1 \
XUI_CONTROLLER_HTTP_PORT=28428 \
XUI_CONTROLLER_HTTPS_ENABLED=false \
web/xpanel-controller
```

在中心正常节点页面添加两条已保存节点。线路预览读取这些记录，可以使用独立的可观测测试地址。System → TCP 线路调优填写线路并预览，原三键入口仍在 System 的网络调优区。用自己的测试节点 ID 替换 [样例](route-example.json) 中的占位符，`expected.settings_by_node` 的索引使用同一 ID。样例为程序中转。直连使用 `mode=direct` 并省略 `relay` 和 `second_hop`。DNAT 使用 `mode=dnat`，中转的预期设置为 `null`。接收窗选项为 `small`、`large`、`unlimited`、`unknown` 或带字节实值的 `exact`。带宽是 Mbps，RTT 是 ms，丢包是百分数，内存是 MiB。

```sh
NETWORK_TUNING_PLAYWRIGHT=/path/to/playwright/index.mjs \
NETWORK_TUNING_CHROMIUM=/path/to/chrome \
node tools/pm13-network-tuning/route-browser.mjs \
  /path/to/new-evidence-dir http://127.0.0.1:28428 preview /path/to/input.json
```

脚本通过正常 System 页面预览两次，分别取消与改变后改回输入，保存原 HTTP 请求与响应、已显示的页面及前后 Task 列表。根据外部输入的 `expected` 比较逐端九值，可提供 `links` 和 `window_max_mbps` 再核计算明细。使用新结果目录重跑。要独立证明预览期间无 SSH，请同时保存各测试端点的入站连接记录。只读预览 POST 从已保存 Node 读取信息并在中心计算。

XUI 直接移植 MIT tcpfit 固定提交 `38fbf5af30daf87735f2ffbc5e0905033ee2b86e` 的 `calc_bdp` 与 `calc_buf_max`，算法以 Controller 实现为准。Omnitt V6 的公开 UI 提供拓扑与输入参考，计算请求发往其同站服务。Linux 参数按内核定义。 [tcpfit 固定源码](https://github.com/Kylin010/tcpfit/blob/38fbf5af30daf87735f2ffbc5e0905033ee2b86e/tcpfit.sh#L709-L752) · [Omnitt 固定脚本](https://omnitt.com/_next/static/chunks/3015c52a62ebab9a.js) · [内核 sysctl 文档](https://docs.kernel.org/networking/ip-sysctl.html)
