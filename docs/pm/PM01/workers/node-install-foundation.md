# N00 安装基础：布局、二进制与 systemd

N00-F05 DetectNodeEnvironment 检查 Linux/os-release、systemd、kernel/arch；N00-F04 CreateNodeDirectories 使用 XUI 布局 `/usr/local/bin`、`/etc/xui/agent`、`/var/lib/xui`、`/opt/xui`、`/run/xui`、`/var/log/xui`，可由 Layout.Root 定位临时根。N00-F03 渲染 xnode-agent.service 并调用可注入 daemon-reload；另提供指定 binary/config 的 [Xray 服务绑定](n00-f03-xray-service-1188.md)。不创建系统用户或 enable/start 服务。

N00-F02 InstallAgent 先写同目录 xnode-agent.install-new，再 chmod/原子 rename；src==dst 也通过 staging，不截断 live target，失败保留旧 target。安装后版本读取保持既有 best-effort 语义。

N00-F06 UpgradeNodePackage 使用同目录 xnode-agent.upgrade-new，经校验/chmod 后一次 Rename 覆盖 live target；不先移走 live target。swap 失败旧 target 存在且内容不变，RolledBack=false，staging cleanup error 返回。InitNode 后续完整身份/DB 编排见 [N00-F01](n00-f01-init-node-contract.md)，不再保留最初缺失 DB 步骤的旧编排合同。

原 `xnode upgrade -agent-binary` 的本地二进制操作保持。已纳管 1.14.5 的在役管理更新由简中中心明确确认，经 [#2308](../../PM07/workers/sing-box-managed-install-5734.md) 启动已验证候选。当前适用可信 .16 源。更新校验候选双程序和已加载 Agent 的实际归属，利用原同目录 staging/rename 更新 Agent，重启该服务并以实际 MainPID 和同 Node 健康核就绪，再发布 CLI。结果保存两程序版本、摘要和原 Core 实际运行状态。

Reference 来源：XTLS/Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的 install-release.sh，采用 FHS/systemd 检测与基本 unit 字段，不复制 Xray 安装/模板实例或包管理。

验证来源：PR #31 的 2026-08-08 修正覆盖升级 rename failure、安装 src==dst、copy/chmod/rename failure、opt 路径、默认/自定义 Root。`go test -count=1 ./internal/node/install ./cmd/xnode`、当次全量测试和只读 xnode version/detect 通过；没有修改宿主关键安装目录。

交付来源：[PR #31](https://github.com/wcyws/xui/pull/31)。
