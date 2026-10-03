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

## Worker RED 证据（2026-10-03）

启动核验：实际root（uid0），自有HOME `/root`、CODEX_HOME `/root/.codex`，配置/认证文件uid0、0600，仅核归属不读取secret。CLI/App Server均0.160.0；本人thread `01a10108-3474-7212-8c11-1e6f2c0f8205`、turn `01a10108-3593-7663-abf6-878e1624f82a`，inProgress/error=null、`gpt-6.1-sol/high`，执行权限never/full。assigned干净detached `0bb4d76e20b6dd2578c43b261c2af5579405acee`，消息箱已向原PM报告启动状态。fresh #1815 OPEN，指定分支尚无PR；已fetch但不移动冻结HEAD。

新增唯一回归 `TestManagedBootstrapCLIUmask077`：沿已有CLI测试的临时chroot方式构建真实CLI及Agent，从shell子进程设置umask077后调用真实 `xnode bootstrap-managed --json`，直接stat其生产目标 `/usr/local/bin/xnode`。仅systemctl的停止态/无unit读侧是隔离fixture，不允许任何服务mutation；三个文件digest由实际字节生成，CLI/Agent版本为真实dev构建。Core archive故意无效，真实Core installer在CLI完成之后失败，因此本证据只证明CLI新建安装权限，不冒managed/systemd/HTTP完成。未挂载宿主proc或服务socket，未接触PM独占VM。首次fixture缺 `/dev/null` 的失败已补齐私有chroot设备，不计产品RED。

命令：`go test -mod=readonly -count=1 ./cmd/xnode -run '^TestManagedBootstrapCLIUmask077$' -v`。原生产代码未变，原始输出保存在本Worker `.local/bootstrap-cli-mode/red.log`：

```text
=== RUN   TestManagedBootstrapCLIUmask077
    core_bootstrap_test.go:116: xnode bootstrap-managed --json: umask=077 target=/usr/local/bin/xnode mode=0700 phase=install outcome=failed actions=[verified-assets installed-cli]
    core_bootstrap_test.go:118: installed CLI mode=0700, want 0755 under umask 077
--- FAIL: TestManagedBootstrapCLIUmask077 (1.99s)
FAIL
FAIL    github.com/wcyws/xui/cmd/xnode    1.996s
FAIL
```

实现参考实际读取固定Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` [install_file](https://github.com/XTLS/Xray-install/blob/e741a4f56d368afbb9e5be3361b40c4552d3710d/install-release.sh#L455) 的 `install -m 755`；采用显式权限的安装语义，保持现Go独占创建与安装归属流程。实际本机Go1.25.0 `os.OpenFile`文档明确perm在umask之前，`File.Write`短写已返回error；无需新增短写检查/安装抽象。

## Worker GREEN 固定提交与交付边界

RED固定提交 `08d2442f57edd6cd83ef57a4b29034d6dfcefd0b`；GREEN生产提交 `bd4e5c0e4bd6bac7a9c0bdc493fa08499f7d00ce`，同一测试字节未改。生产仅在新建CLI的 `f.Write(data)` 成功之后增加 `f.Chmod(0755)`，继续 `errors.Join(err, f.Close())`；write失败跳过chmod，chmod和close真实错误均保留。已存在同digest文件原样返回，未知/不同文件拒覆盖和所有其他Bootstrap行为不改，无业务删除。

同一回归命令通过，原始输出在本Worker `.local/bootstrap-cli-mode/green.log`：

```text
=== RUN   TestManagedBootstrapCLIUmask077
    core_bootstrap_test.go:116: xnode bootstrap-managed --json: umask=077 target=/usr/local/bin/xnode mode=0755 phase=install outcome=failed actions=[verified-assets installed-cli]
--- PASS: TestManagedBootstrapCLIUmask077 (2.03s)
PASS
ok      github.com/wcyws/xui/cmd/xnode    2.043s
```

现有最小相关包检查 `go test -mod=readonly -count=1 ./cmd/xnode ./internal/node/install` 通过，日志 `.local/bootstrap-cli-mode/checks.log`：

```text
ok      github.com/wcyws/xui/cmd/xnode    7.143s
ok      github.com/wcyws/xui/internal/node/install    0.252s
```

累计只有两代码路径及本task追加证据；`git diff --check`通过。最终证据提交仅改本task，产品树等于上述GREEN生产提交，不因文档重复测试。Worker返回顺序提交及终包exact HEAD到原PM消息箱后自然final，不创建PR/repo/发行、不操作宿主服务或原Debian VM。此结果只交付权限修复；新公共H/R/版本、真实HTTP同次权限断言和完整能力收口仍由PM独立完成。


## PM独立固定H与真实发行验收

PM在clean H `618a49fb915d917a04466f7c380045154acd5490`独立复跑cmd/xnode和internal/node/install成功，公开CLI077回归实际mode0755；只3行生产差异，无原行为删除。相同脚本构建amd64/arm64四资产并发布公共v0.1.3，R `6cddcf42c74fa64a3ae4d9ce4bc6100a621cbeb3`，release402432315；匿名API/manifest摘要与按R读取metadata原字节已核。

2026-10-03实际Debian12 amd64/systemd HTTP Bootstrap Task `5d61e4d1f116d11828c5b322b8309f9e`得到succeeded/completed/15/managed。同次验收脚本直接读取且断言三个二进制0755、两个配置0600/root、Core/Agent enabled/active、两个v0.1.3版本即时退出，并读fresh health/snapshot；管理listener19813，running_config null。PM在merge/accept之前逐项读取全部权限结果。原v0.1.2有效后续显式Push证据复用；没有声称arm64真实运行。

新候选通过后同六asset ID/URL/size/digest转正式，旧tag/assets不变、源码fresh PRIVATE。纠偏PR1816；后续文档提交不改变H产品树。本地独立证据 `.local/pm03-1813/correction1815/{fixed-tests.log,public-prerelease-proof.json,http-bootstrap-proof.log,installed-permissions.log,bootstrap-terminal.json,public-final.json}`。前次遗漏记录保留，合并/新Worker自然final-accept-archive及资源实际收口由Issue终包记录，不预写。
