# Bootstrap首次CLI权限纠偏（#1815）

冻结v1，2026-10-03，基线 `4e4091bd4b79dac3c6cc468406756e93c2e9a1ac`。原能力[#1813](https://github.com/wcyws/xui/issues/1813)，纠偏[#1815](https://github.com/wcyws/xui/issues/1815)，tracking #269；原未accepted integrating PM03-1813/thread `01a100ae-4e18-70e3-9403-830eecf1a3d9`继续管理，父Supervisor。

Supervisor `sup1813-permission-correction-01`明确补授一个纠偏PR/新分支 `codex/pm03-bootstrap-cli-mode-1815`，以及一个新正式Worker；旧WORKER-PM03-1813已经accepted/archive，禁止恢复。新Worker `WORKER-PM03-1815`，assigned `/work/xui/.worktrees/worker-pm03-bootstrap-cli-mode-1815`，detached本冻结提交；独立启动回执由PM写Issue/tracking。初始 `gpt-6.1-sol/high`、never/full：已知umask根因、两个代码路径、一个公开接缝的普通技术修复，使用默认Worker档即可。PM仍Astra/medium，assigned原PM工作树；不得建立替代PM/额外Worker/辅助agent。

先按[docs/README](../../../README.md)唯一链完整USER_REQUIREMENTS/DELIVERY及本task，动作按GITHUB/CODEX_ROLE_WORKFLOW。本题继承[原Bootstrap task v2](bootstrap-managed-node.md)的公开请求、公共发行H/R、安装归属/真实systemd、counter、重试、未知及Task合同；无需泛读历史。读现core_bootstrap.go及其测试、实际download.go的umask、PM03当前边界即可沿冻结反证定位。

## 缺陷与最小行为

公开下载脚本设置umask077，installVerifiedCLI使用OpenFile0755但无显式chmod，导致新建 `/usr/local/bin/xnode` 实际0700。PM先前真实Bootstrap及显式Push成功，但在merge/Workeraccept之后才读完权限日志，未满足冻结0755；该遗漏保留，不以成功终态掩盖。旧v0.1.2及更早tag/assets不可覆盖。

对本次已校验且获准新建的CLI显式建立0755，写入/chmod/close失败返回真实错误。不得改未知已有安装拒覆盖或对已有相同文件自动修权限，不扩升级/接管。原Core/Agent/canonical0600/counter/Task/Push/兼容语义不变，无业务删除授权。

## 唯一允许范围（6）与写入分工

- `cmd/xnode/core_bootstrap.go`：Worker最小修复。
- `cmd/xnode/core_bootstrap_test.go`：Worker一条公开安装接缝umask077回归。
- `docs/pm/PM03/workers/bootstrap-cli-mode.md`：Worker追加RED/GREEN固定提交证据；PM先冻结及后验收证据，顺序写入。
- `docs/pm/PM03/workers/bootstrap-managed-node.md`：PM原目标纠偏入口/最终发行事实。
- `docs/pm/PM03/README.md`：PM当前边界。
- `docs/core/STATUS.md`：PM只Bootstrap事实；协作/保全段不动。

catalog已含0755，无需改字段/边。范围外先向PM给出具体路径/依赖影响，不自主扩范围。不改共享根、旧accepted角色、保全ref/bundle或其他领域。

## 预先确认的测试接缝与执行顺序

按用户明确指定的**公开生产安装接缝**：真实 `xnode bootstrap-managed --json` / 现公开CLI入口在umask077下执行新建安装，直接观察其目标CLI权限必须0755；不用私有installVerifiedCLI镜像测试或调用计数。先记录旧代码RED=0700，再只改必要生产代码使GREEN=0755。使用最小既有隔离方式，禁止操作宿主现有服务、不建测试平台；真实systemd仍由PM原单个Debian实例持有。若公共入口隔离所需依赖不能在两代码路径内完成，先报告具体事实，不发明生产路径覆盖配置。

Worker只代码/最小构建测试，不创建repo/发布/PR；每片验证提交，给fixed head及原始RED/GREEN证据，自然final。仅用 `/work/xui/tools/role-mailbox/role-mailbox`、共享DB `/work/xui/.local/role-mailbox/state.sqlite3`，本人WORKER-PM03-1815/父PM03-1813；不启动父turn。首次核root自有环境/CLI-AppServer/thread-turn/model-effort/assigned detached HEAD后status，不输出secret。

PM独立固定新H，沿已验发布脚本在PUBLIC xui-releases发布全新版本（预计v0.1.3）。匿名真实HTTP Bootstrap在同次验收中直接断言：CLI/Agent/Core均0755，canonical Agent/Core config均0600，真实Task succeeded/managed。必须在merge/accept**之前**读回断言结果。原有效Push证明可复用，不重跑历史全矩阵。验后原新资产转正式、纠偏PR合并、两Issue关闭/current同步、新Worker自然final/accept/archive读回/干净资源收口，再由原PM整体delivered。旧资源证据保留；源码继续PRIVATE，公共仅二进制和发行元数据。
