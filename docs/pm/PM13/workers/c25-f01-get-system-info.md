# C25-F01 — GetSystemInfo

- 目标：通过已交付的 PM03 C05-F04 authenticated SSH `Run` 读取真实 Debian 节点系统信息；本 Function
  只交付内部 read-side，不宣称用户可达。
- Function / GitHub：C25-F01；PM tracking
  [#1076](https://github.com/wcyws/xui/issues/1076)；Function Issue
  [#1077](https://github.com/wcyws/xui/issues/1077)。
- branch / baseline：`pm13/c25-f01-get-system-info`，基于 fresh `origin/main`
  `c281950bfa1c654e0be639b124b10ce010fe26a0` 加本任务冻结提交。
- 输入：exact non-empty `nodeID`。
- 输出：最小 typed `SystemInfo`：`/etc/os-release` 的 `ID`/`VERSION_ID`、`uname -r`、`uname -m`、
  `dpkg-query` 的 package name/version 列表、`systemctl list-units --type=service --all` 的
  unit/load/active/sub 列表。
- direct provider：C05-F04 `Run`；直接 consumer 仅后续 PM13 HTTP/task adapter，最终 PM16 C29-F13；
  本任务不实现 consumer。
- 失败语义：任一必需命令、解析或取消失败均返回零 `SystemInfo` 和保留 phase/cause 的 typed error；不返回
  partial，不新增 fallback、retry、缓存、Snapshot 第二数据源或额外校验。
- 允许代码路径：`internal/controller/systemops/**`。
- 允许文档路径：仅本文件。
- 禁止路径：`internal/controller/sshtransport/**`、`internal/controller/httpapi/**`、`internal/node/**`、
  `web/**`、migration、shared contracts、catalog、core 文档、PM README 和其他 PM 路径。
- 最小验证：fake Run provider 验证调用、固定顺序和确定性解析；覆盖 OS/kernel/arch/package/service 正常
  fixture；必需命令、解析、取消失败的零输出与 phase/cause；执行
  `go test -count=1 ./internal/controller/systemops`。不扩测试工程。
- 修改链路与数据流：`GetSystemInfo(nodeID)` 按固定命令序列调用窄 `Run` seam，逐项解析到本包 typed
  `SystemInfo`；首个失败立即返回零值 typed error；无其他写副作用。
- Reference：无默认外部项目；现有产品合同与 C05-F04 代码足够。
- 明确允许但未完成的技术债：无。
- 文档整理：Ready handoff 前只把最终实现路径、commit、验证和真实遗留写入本文件；删除启动提示、
  Session、branch、Ready handoff、待 merge 或 Zcode 调度文字，不把 lifecycle 流水堆进 final evidence。
- 上下文规则：从 `docs/README.md` 开始，严格执行唯一启动链；普通 Worker 不读取或管理 Zcode；历史无。
- 冲突上报：发现 current/catalog/代码冲突时立即报告 PM13，写明精确路径、影响与 owning Role，不自行
  改产品含义或越界修改；链路为 Worker → PM13 → Supervisor。
