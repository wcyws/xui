# Controller Docker 镜像与外部节点控制 — #2032

## 唯一结果、职责与版本

交付从本题源码构建、可 save/load/run 的真实 `linux/amd64` Controller Docker 镜像：同一原 Controller/API/生产嵌入 SPA、SQLite、加密凭据和共享出站 SSH，通过正常 LAN UI 控制用户外部 Node；保同一外置整目录 DB/key 更换容器后正常 UI 回读、真实解密/继续控制且原 Task 不重放。保留直接 Linux executable。Dockerfile/build-only、静态 SPA 或宿主旧 binary 不构成镜像可用证明，无获准未完成债。

能力 [#2032](https://github.com/wcyws/xui/issues/2032)，唯一 Worker 结果 [#2033](https://github.com/wcyws/xui/issues/2033)，tracking [PM00 #17](https://github.com/wcyws/xui/issues/17)，关联 [PM16 #5](https://github.com/wcyws/xui/issues/5)、[Supervisor #1403](https://github.com/wcyws/xui/issues/1403)。Integrating `PM00-2032` 直属稳定 `SUPERVISOR`，thread `01a130a6-f720-71a2-902d-867ec0a34ea5`；本次 turn `01a132f7-2c84-7352-8571-fdae8e614fdb` 实际 `gpt-6.1-sol/max`、never/full、自有 capi。PM 唯一管理 `WORKER-PM00-2033`，负责冻结、返修、独立亲验、唯一产品 PR/同 PR 文档与合并收口；永久 ownership 不变，无辅助 agent。

PM assigned `/work/xui/.worktrees/pm00-controller-docker-2032`，唯一产品分支 `codex/pm00-controller-docker-2032`，源码基线 `14ad92b37b979c1e6115ceadfcf9fdc587e44c78`。宿主权限文档已 commit/push `b82ac2fc5f7d718ff4dd956c48dbd4f5f5eb3523`。本冻结 v1（2026-10-13）提交后，Worker assigned `/work/xui/.worktrees/worker-pm00-controller-docker-2032` detached 于包含本文件的冻结提交，返回提交，不另建实现分支/PR。真实创建结果/首非空 turn/取版回执落原 Issue 与 PM `.local/controller-docker/worker-created.json`，创建前不预写 Active。

Worker 初始 `gpt-6.1-sol/high`：实际 runtime、生产脚本与出站 TCP 前提已核清，剩余是有界单程序打包及正常 UI/持久输入验证，默认配置适用。后续真实难点按 [DELIVERY](../../../core/DELIVERY.md) 原任务升档，不扩范围。自然周期边界是本完整 Docker 能力、必要修正、PM 亲验、产品合并及 Worker/材料/Git 收口；不重开旧 accepted 任务。用户本轮选择[完成后手动接续 Supervisor 至 root](../../../archive/2026-10-13_USER_MANUAL_SUPERVISOR_HANDOFF.md)：当前 capi 原链继续全部 #2032，不立即迁移、pause 或中断；PM delivered/natural final 和 Supervisor 高层收口后，由用户在 root 自有环境启动继任，本轮不自动 create/defer-handoff/排队启动新 Supervisor。只改变本轮接续方式，不改全局默认或完整持续推进授权。

## 启动来源与真实调用链

完整读 [docs/README](../../../README.md) 唯一链、[USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)、完整适用 [DELIVERY](../../../core/DELIVERY.md)，本文件为 Worker route；创建/通信/收口分别取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 对应完整章节，提交取 [GITHUB](../../../core/GITHUB.md)。Worker 不读/管理/等待 Zcode。

当前产品读 [PRODUCT](../../../core/PRODUCT.md) 的产品定义、Controller运行与交付、P0 与 Task 行为；框架读 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体框架、Controller process、垂直领域/资源所有权/依赖方向。由 [catalog](../../../catalog/README.md) 读完整 C00-F01..F06 CSV/MD 同文合同；大 F04 不以截断或签名替代。完整读 [原 runnable 配置与启动合同 #640](controller-runnable-config-startup-contract-640.md)、[生产 artifact #656](../../PM16/workers/web-production-artifact-656.md)；真实控制使用 [Node onboarding](../../PM02/workers/node-onboarding.md#3-已有生产链与最小-http-冻结) 的 wire/同源信任段、[apt](../../PM13/workers/apt-update.md#固定操作task-与结果) 的固定操作/真实 Task/日志/页面合同及 [Task feedback](task-feedback.md#持久日志与生产写入合同) 的六字段/SSE/关闭与不重放合同。旧验收只用于其未变 provider 边界，不恢复旧 Role/派工。

真正执行链：Docker exec ENTRYPOINT → 原 `cmd/xpanel-controller` config/key/TLS/SPA preflight → caller-owned SQLite/原17 migrations（最高3008）→ BuildController 同库 repositories/SecretCodec/唯一 SSH manager/Task registry/Dispatcher → StartController 分类旧任务、一次启动 Dispatcher/生产 polling/HTTP/HTTPS → 原 Nodes credential/Node/SSH、System available kernels/fixed apt → SSH Run/RunStream 到 `10.1.2.22` → 原 Task/TaskLog SQL/GET/events → 正常嵌入 SPA。同 DB/key 新容器按原生命周期重开。包装不新增 Function/HTTP route/业务调用/字段/schema/依赖，constructor 不伪记业务 calls。

## 已验证构建与 Reference 取舍

PM 在固定官方 Node `22-bookworm-slim@sha256:c3de60bf2f9dd0ac6370e6117950ff62d6e339527e7472301c9c78a017978392` 与 Go `1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437` 的真实容器中运行原 `CGO_ENABLED=0 bash web/build-production.sh` 成功；实际 Node22.23.3/npm10.9.9/Go1.25.14、fresh npm/build/staging/index/Go binary，基线兼容产物 SHA256 `9f90e5cc4929da0f1095fbd0a332263a45e2721db5560e5e0c6c2d0ed3b966b3`。这是前置兼容 binary，不是产品镜像。证据 PM `.local/controller-docker/preflight/resume-20261013/runtime-final-preflight.json`、host `artifacts/production-compat-<hash>`。因此 `web/build-production.sh` 本轮无需修改。

冻结最小选择：上述固定 Node/Go 分阶段提供工具链、复用原完整生产脚本且 CGO=0；最终固定官方 `debian:bookworm-slim@sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587`，仅复制新 Controller binary 和 CA bundle、原 DB 运行目录，exec ENTRYPOINT。不烘焙部署 bind/key/TLS/DB，不添加自动 key、Compose/installer、daemon、health平台、Core 或第二进程。Worker 自主选择最小 COPY/层布局，实际产品镜像身份再取 build/save/load/run。

| Reference 固定源码（本人完整实读） | 采用与拒绝 |
|---|---|
| `/work/xui/reference_projects/MHSanaei__3x-ui`，`2730e4d071ae7d05225d44930463fccfa89b630e`，Dockerfile/docker-compose.yml | 采用分阶段生产构建、运行产物复制及持久 DB/证书/明确端口；拒绝同容器 Core、fail2ban、多进程、NET_ADMIN/NET_RAW、ACME/Postgres。其CGO1不是本 pure-Go SQLite 的需求。 |
| `/work/xui/reference_projects/remnawave__backend`，`b22970cc88481a7e278b5767721672a18f8b2ada`，Dockerfile/docker-compose-prod.yml | 采用工具链/最终产物与持久输入分离；拒绝 latest 前端下载、Postgres/Valkey/PM2 和仅 loopback 拓扑。 |
| `/work/xui/reference_projects/remnawave__panel`，`79a7542f5929734a67b8bfb5c381261aff0d9584`，Dockerfile | 实为 Caddy 文档镜像，不冒 Controller 源码；不用它替代 backend。 |

Docker 官方 [multi-stage](https://docs.docker.com/build/building/multi-stage/)、[bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)、[port publish](https://docs.docker.com/engine/network/port-publishing/)、[stop](https://docs.docker.com/reference/cli/docker/container/stop/) 支撑产物/持久输入/入口/SIGTERM；[dockerd](https://docs.docker.com/reference/cli/dockerd/)、[rootless tips](https://docs.docker.com/engine/security/rootless/tips/) 及实际固定 Docker29.8.2/RootlessKit2.3.5 源码仅用于本授权宿主的测试 runtime。Worker 围绕本选择实际读上述 Reference 源码和官方资料，不从 PM 摘要直接认定兼容。

## 宿主权限与单一操作者

[用户宿主原文](../../../archive/2026-10-13_USER_CONTROLLER_DOCKER_HOST.md) 已与 USER_REQUIREMENTS 同分支发布。`10.1.2.3/wcyws` sudo 可用，但**所有宿主文件写入仅 `/volume2/docker/test/xui-controller-2032/`**；test 外只读。默认 Docker29.6.2 的 `/volume1/@docker`、`/run/containerd`、原 daemon/bin 与 zerotier/devbox/smartdns/clash 只读，禁止其 pull/build/run/remove/prune。不得改 host 系统/服务/权限/网络/AppArmor/cgroup，不在 test 外装包或放 CLI/temp/cache/log，无新 VM。bind source 在test不等于 daemon 写入在test。

PM 已真实建立 test 内 Debian runtime-root、private mount/PID namespace/pivot_root 并脱离旧root，真实 RootlessKit2.3.5/test内 subuid/gid 与 newuidmap/newgidmap，Docker29.8.2/8af9fe3、containerd2.3.6、runc1.5.2，data-root=`test/.../data`、exec-root=`.../exec`、socket/PID/log/CLI/temp/BuildKit 同根。宿主 sysfs 全部子mount（含 cgroup/securityfs）在私有namespace只读；常规 filesystem backing只有test根及runtime-root。RootlessKit net=none/port-driver=none/detach-netns；Docker bridge=none、iptables/ip6tables/ip-forward/ip-masq/userland-proxy=false、cgroup driver none。不假冒 RootlessKit env/API、不保自制 runc shim。测试 build/run 明确 `--network host`，只 listen 本题空闲高端口；无宿主网络配置变更。本配置是测试宿主限制，不是产品安装前提/默认部署平台；未验证普通 `-p` 映射不冒已实测。

唯一 CLI wrapper `/volume2/docker/test/xui-controller-2032/docker-test` 显式指定独立socket/config/TMP（sudo运行）；任何写操作仅此入口，不调用默认daemon。runtime原件 `runtime-root/`、`data/`、`exec/`、`upload/`、`log/`、`artifacts/` 保留，Worker不停止/重配独立 daemon；若真实阻塞给 PM 精确证据。当前 daemon 宿主PID1824387、containerd1824406，PID是此次观察不是永久身份；停止须比对本人命令/路径后 SIGTERM，不能 pkill。真实hello-world exit0、BuildKit RUN所得镜像运行exit0、Debian容器到Node22真实SSH banner、npm/Go依赖网络200及完整生产构建已通过。失败原件保持，不把上述探针算产品交付。

宿主记录的首次 ed25519 fingerprint `SHA256:yYzJFeh31Z8WIe5ugAGQFMJNQGsXRJTdhK3bi9Cbd5U` 由 `/work/xui/.local/supervisor-controller-deployment-20261012/host-2032-known-hosts` 固定；不是带外确认，变化不得静默接受。hostprofile只在 `/work/xui/.local/user-resources/controller-docker-host-2032.json`（0600），密码只在内存使用，不输出/公开/进Git/context/image。SFTP `/docker/test/xui-controller-2032` 已用实际随机文件验证映射真实host test根；不能把虚拟根误作宿主绝对路径。rootless bind写入需在test内给mapped UID1000必要权限，key保持0600，不能改test外owner/mode。

PM 是 host 与 Node 的唯一操作协调者；本创建明确交棒：Worker 首次核验取版/回执后独占本题 host/Node 实操，使用 remote `worker/` 子目录和18034/18434端口，PM同时只做本地文档/diff准备。Worker 完成实操、正常停止自己容器并以 checkpoint/delivered 明确报告“已交回 host/Node 操作权”，交回实际镜像/材料及操作者边界后，PM才用 remote `pm-acceptance/`/18032/18432独立亲验。普通 checkpoint 不交回操作权；不得双方并发，Worker 不用 PM DB/key/IDs。

`10.1.2.22/root` 是用户外部 Node，任意用途/破坏授权与宿主test权限分开；只用现最小SSH/System/fixedapt链，本题不需reboot/kernel旧矩阵或OS重装。Node密码只取 `/work/xui/.local/user-resources/node-test-vm-20261012.json`（0600）不打印/提交；新增资源仍沿 PM→Supervisor→用户。

## 精确写入范围与随交材料

Worker 产品仅新增 `Dockerfile`、`.dockerignore`，文档仅本文件“Worker交付”正文。`web/build-production.sh`只执行；其余 `cmd/xpanel-controller`、`internal/controller`、`internal/contracts`、`internal/node`、`web/src`、所有 schema/Go/npm依赖只读。真实产品阻塞列具体失败/必要精确路径向 PM，授权内由PM原位改冻，范围外再沿链补齐；没有业务删除授权。

context采用实际必要 tracked 源码 allowlist：go.mod/go.sum、cmd/xpanel-controller、internal/contracts/controller/node/xraymodel、migrations、web生产源码/config/lock/script；保embed markers，generated staging/dist必须从fresh Web build生成。现 Controller真实build依赖内部Node共享类型/migrations，保只读构建依赖不等于镜像运行Node。排除全部.git/.local/历史/worktrees/reference/docs、DB/WAL/SHM/key/TLS、tests/node_modules/dist/旧binary/生成SPA；最终image层只含运行依赖和新Controller产物。既有Linux唯一binary/source先保存，后续build不覆盖。

Worker detached树 `.local/controller-docker/` 下交薄、可复跑材料（不得成为新产品平台）：

- `source/source-<commit>.tar` 与context文件清单/digest，真实build完整日志/metadata，版本唯一tag、Docker save tar与sha256、提取镜像内binary/Go build info/entrypoint/平台；来源直接用本冻结tracked源码+提交后的Dockerfile，不复用PM兼容binary入image。
- `run-docker.py`：显式独立runtime与fresh输出/input参数，实际build/save/load/run/stop/replace及可核host命令；host写入固定test、只处理本人容器和目录，不日志秘密。PM可复用该材料而改独立输入。
- `verify-docker.mjs` 或现等价最小入口：真正正常生产浏览器 Nodes/System/Tasks 操作、精确HTTP/DOM/SSE/Task/SQL事实、同DB/key新container+newbrowser回读/新显式control和缺key/错key失败。可复用已适用apt/Tasks浏览器材料；不能只提供API-only或自己PASS文字。密码仅受限profile内存→正常表单，不存HAR/请求body/localStorage/日志/截图；截图必须在密码表单清空后。
- `worker-inputs.json` 和 `verification.md`：安全literal alias/credential名、真实 Node/credential/Task/container/image IDs、准确URL、正常/失败事实、命令与限制；key/DB/TLS另存ignored0600输入不进context/image/Git，保所有实际失败原件。Worker材料先保全到 PM长期根对应子目录后才回收树。

PM长保 `/work/xui/.local/pm00-controller-docker-2032/`；原开发机mount失败、旧生产binary/source/独立输入全保。283paused/281accepted、c002、PM17六refs/old-stack.bundle、1498/历史heads/其他树/两个accepted旧outbox不动。旧40GB及#2026稳定材料不重hash；p0/p1/b0–b3/VCSmetadata与旧失件边界不修饰。

PM单写同一个产品 PR 的文档：本文件合同/PM亲验；新增 `docs/pm/PM00/CONTROLLER_DEPLOYMENT.md`；PM00 README；#640仅Docker消费者；PM16 README/WEB/#656仅生产消费/部署边界；PRODUCT/ARCHITECTURE仅部署段；STATUS仅Docker缺口；reference_manifest只附现3x-ui/remnawave两个ID的固定源码/采用拒绝证据；已发布host原文/archive索引/USER_REQUIREMENTS仅资源段；本轮手动root接续原文及该索引。加Dockerfile/.dockerignore/条件性脚本共最新assignment18项，不扩大catalog/其他current。Worker不写PM当前状态或其他owner文档。

## PM派工前独立输入与验收预期

PM已在创建前保独立 `.local/controller-docker/pm-acceptance/inputs.json`；原2026-10-12输入另存 `inputs-prehost-20261012.json`，原TLS/binary不覆盖。key为独立外部生成32bytes标准padded Base64文件0600，Dockerdata为空且独立于Linux smoke/Worker；新host测试TLS explicit SAN10.1.2.3、`tls-host-20261013/`，不会称生产信任证书。runtime input位于remote `/volume2/docker/test/xui-controller-2032/pm-acceptance/`，整个DB目录挂 `/var/lib/xui`，key只读挂 `/run/secrets/xui-controller-secret-key`，explicitTLS挂 `/run/xui-tls`，原JSON `controller-host-20261013.json`。真实HTTP `http://10.1.2.3:18032` / HTTPS `https://10.1.2.3:18432`，因本testhost限制用hostnetwork且原端口显式18032/18432；公网没有实际client证据，单列配置而不冒证。

PM credential literal `PM00-2032-independent-password`、password/root（secret从Node受限profile内存取）；Node alias `PM00-2032-independent-external-Node`、host10.1.2.22/sshPort22；credential/Node/Task IDs由正常UI返回，创建前均null，不能SQL种假任务。独立SSH前置公钥 `ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKlTHXHAUmiSYLF4ZakXHyb1b36s1k9/Q2DezHGkOgF0`、Debian12/kernel6.1.0-52/boot ca7561ae-0470-4d4b-9d9b-1b66f43d3c2c 为2026-10-12观察，实际亲验比对必要变更，不重跑旧reboot。

1. 固定clean source/producthead，审Dockerfile/context实际列表与image层/ENTRYPOINT/新binary/hash/buildinfo。真实build、save、load并run，imageID一致、版本唯一，不覆盖原件。
2. 从上述非loopback实际host地址正常浏览SPA Nodes/System/Tasks及same-originAPI，HTTP/显式TLS正常、API未知404；记录containerID/网络模式/浏览器DOM/assets，区分LAN、公开网络配置与真实public proof。
3. 正常Nodes创建上述凭据和Node→显式Test SSH及必要正常信任确认→System原availablekernel读真实外部Node。密码在同DB为密文且与明文不同（只保safe摘要），新进程真实SSH认证是解密证明；OS不冒Core ready。
4. 正常System显式fixedapt→原202/queued Task→真实RunStream stdout/stderr、exit/outcome与原Tasks/SSE/SQL六字段对应，保warning/失败真实内容；不注入替代命令或自动再次POST。
5. 正常stop（SIGTERM/exit0/原有界退出）并remove本人container，保同整目录DB/key，load保存的同image再run新container/newprocess/newbrowser；回读同Node/credential/旧Task ID、payload/status/time及全部log/seq，未点击新动作前原Task/日志不变且没有重复aptTask。然后显式新SSH/System/第二fixedapt返回新ID继续真实控制。若确有旧queued/running中断，按原unknown分类回看，不SQL合成或重放。
6. freshdata缺失/非法key以及显式HTTPS的缺失/不匹配pair失败于DB/监听前；非法envkey不回退file。已有密文使用不同有效key真实解密/SSH失败，不自动修key/DB，恢复原key继续control。直接Linux非loopbackSPA/API及SIGTERM复用已亲跑未变基线（实际原件SHA `cab7f70981fc7db2eaaa6e620e68da5811d33d72dc3a4be17a98b576b27147de`，Go1.25.0）并另核所交image提取binary可以直接运行；不以hostsmoke替代Docker。
7. PM独立判断和亲跑后更新所有指定正文、用户guide实际build/save/load/run/外置输入/stop替换和限制。唯一PR合并、#2033/#2032 issue闭合、Worker最新natural completed/error=null/close/精确archive、Worker树及材料Git保全后才本PM delivered并立即naturalfinal，Supervisor只核PM高层闭环。

详细预先oracle为 PM `.local/controller-docker/preflight/acceptance-oracle.md`，此处新host覆盖原pending1301/旧10.1.2.4入口，旧准备只保历史。以真实证据修正技术前提，不借哈希/静态声明替运行验收。

## Worker交付

`WORKER-PM00-2033` 已完成本结果；取得冻结 `c6be81f466a742468a0a2de9053611de47e8718d` 与 assignment SHA256 `231bc434df29207f373a769a2cab2e48024cfd7de794d1221ca68cd500b03e49`（同 live #2032 正文）。真实 thread `01a1332d-ac3c-7460-96d5-132bddb6ed62`，首非空 turn `01a1332d-acfc-78b0-802d-77922449c01e`，实际 `gpt-6.1-sol/high`、never/full、自有 capi。assigned detached，auth/config/gh 为 capi:root/0600、sudo可用；完整分页 global非归档4/归档787（8页），cwd非归档1/归档0，本人只在非归档可见。创建原结果由PM保存，配置/取版/分页在本人 `.local/controller-docker/startup/`；当前线程参数明确覆盖全局默认。2026-10-13 本轮只读 stat 核 `/home/capi/.codex/app-server-control` 为 capi（uid/gid1002）/0700，`app-server-control.sock` 为 capi:root/0600；PM本轮指令记录其此前观察 socket 为 capi:root/0777，该观察不等同本人本次值，0700父目录控制访问。本人未修改父目录/socket/认证权限。

本轮原thread新 turn `01a13350-cb10-7040-8842-41c2ecd5bd12` 实际仍为 `gpt-6.1-sol/high`、never/full、自有 capi；已在原detached树取得 `bea985e413d19b9252daed75b4c1091ba513374f`，最新assignment SHA256 `97a38fa7d1f032a8f6e460e78707179b696b41784d36a2488ce9caa021ca188c`。已读新增手动root接续原文及本task周期/允许路径变化，并以原指令ID回执：当前capi原链继续完整收口，PM自然delivered/final及Supervisor高层收口后由用户在root自有环境手动启动继任，本轮不自动create/defer-handoff/排队、不迁移pause或复制capi认证。仅修本节并新增独立 `.local/controller-docker/fact-correction-20261013/` 事实材料；旧385项材料manifest、原交付1308及以下产品来源/验证保持，host/Node操作权仍归PM，本轮无host/Node实操。

产品提交 `66ded7c39631392d65fce870bd80957e53584ab9`，最终精确context提交 `b43c6f1542f43e36930ef8c0a0890c2323255708`；仅新增Dockerfile/.dockerignore，原producer及所有业务/Go/npm/schema/web源码未改。固定Node22/Go1.25/Debian基底，原 `CGO_ENABLED=0 bash web/build-production.sh` 两次真实构建；逐文件525项tracked必要context保embed markers，所有生成SPA只由freshbuild产生。最终新增image层只有CA、新binary与运行目录，exec ENTRYPOINT，无DB/key/TLS/历史/工具链。Reference固定源码及官方multi-stage/bind/publish/stop已实读；采用产物/持久输入分离，拒绝Core/多进程/数据库平台/latest前端/loopback拓扑。

最终 `linux/amd64` tag `xui-controller:2033-b43c6f15`，image `sha256:a62ac9e4fd9b829739a2aed12c94c4f392c6ccd07093bd4f18027e77b28cfa15`。实际save归档 SHA256 `c604d36a226c4334916f887ef1224d41cb166c9d7c013453c529274269323d1d`，本地 `artifacts/xui-controller-2033-b43c6f15.tar` 与remote `worker/artifacts-b43c6f15/` 原件均保留；首版另tag/archive未覆。镜像提取binary SHA256 `9f90e5cc4929da0f1095fbd0a332263a45e2721db5560e5e0c6c2d0ed3b966b3`，Go1.25.14/CGO0/linux/amd64；其字节与PM前置兼容binary相同，但真实Workerbuild直接消费本题source/context，不以旧binary入镜像。无VCS stamp（.git排除），来源由Git/source tar/per-file manifest与完整buildlog对应。相同提取binary直接在Linux非loopback SPA/API200、SIGTERM exit0，保直接运行版本。

正常HTTP `http://10.1.2.3:18034` / 显式测试TLS `https://10.1.2.3:18434` 新嵌入SPA已亲跑：正常Nodes表单创建credential `eaf46280b6ae8e99883869799a01f598`、Node `606cef902fb7611ee87c6cb315647c28`（独立Worker literal），freshSSH四true/原首次trust、System真实available kernels；fixedapt一次202/queued Task `c9d93e8e9d56282d2a0ff81e3d8dac2d` 实际exit0/succeeded/completed/raw0，14条原日志。正常stop/remove/load同image、同整个DB目录+原key新container/newbrowser回读零POST；旧Task所有字段及日志sequence/message/source/stream/time精确SQL=HTTP=SSE=DOM。随后显式freshSSH/System/第二fixedapt `05789fc2122f4f56f1e5949a8ead80ff` 真exit0、11条日志；最终恰2终态Task25logs，无重放。当前真实apt没有stderr/warning，不合成双流/警告，原provider证据不扩大为本次运行。

缺key、非法filekey、非法env覆盖validfile、显式TLS缺pair/不匹配pair均APP_CONFIG_FAILED/exit1、freshDB目录空、启动preflight早于DB/listener。同DB不同有效32bytekey实际解密失败，正常freshSSH返回原common500/INTERNAL_ERROR，server保credentials.secret_decode；恢复原key新container后freshSSH/System成功。首错key浏览器材料误预期503，已按实际mapper修正500并重跑，失败原件保全，未改产品。

薄可复跑材料在本人 `.local/controller-docker/`：`run-docker.py`、参数化且已实跑替换/停止的 `lifecycle.py`、正常浏览器 `verify-docker.mjs`、`verify-image.py`、`verify-sql.py`、`direct-binary-smoke.py`、README/verification、safe literal/真实IDs/commands、source/contextmanifest、image/binary/buildinfo、全运行/失败/SQL/SSE/DOM/截图/停止metadata及ignored0600DB/key/TLS。PM按README换独立输入亲验；材料版本保留在materials-versions，内容hash清单另存，未用PM DB/key/IDs。只观察LAN；本受限host实际hostnetwork/AppArmor unconfined不是产品特权/部署需求，未实测普通-p/publicclient。显式测试TLS不称生产信任，OS/SSH/System不称Core ready，无reboot/安装/源变更或新VM。

**已交回host/Node操作权。** 所有本人Controller/失败容器已正常SIGTERM停止并移除，最终exit0/running=false/pid0，实际独立ps worker-2033为空，无在途build/host/Node写入/apt；daemon未停改。交回checkpoint message1307与 `operation-handoff.md`，自此未经PM新交棒仅本地材料/交付节整理。全部新增host写入仅remote worker子树，默认daemon/四服务/系统/网络与指定旧保全未改。PM独立验收、唯一PR/合并/Issue与Role收口仍由PM负责；本节不写accepted或未来合并事实。

## PM独立验收与收口

PM本人按派工前输入/oracle审固定Dockerfile、完整527行精确ignore、实际525项tracked source、正式运行/浏览器/SQL材料断言后，独立关键链亲验通过。原 `source-image-independent-review.json` 只对应初版 `66ded7c3` 的source/image逐层审查；最终 `final-context-independent-review.json` 对应 `b43c6f15`，另以该最终save原件取config/imageID/CA-only/binary-only层、Go build info和实际container PID1/binary核版本。两个来源审查各保原件，不把旧材料改写为最终context证明。

实际交付 `linux/amd64` tag `xui-controller:2033-b43c6f15` / image `sha256:a62ac9e4fd9b829739a2aed12c94c4f392c6ccd07093bd4f18027e77b28cfa15`；save tar SHA256 `c604d36a226c4334916f887ef1224d41cb166c9d7c013453c529274269323d1d`，镜像提取binary SHA256 `9f90e5cc4929da0f1095fbd0a332263a45e2721db5560e5e0c6c2d0ed3b966b3`。Worker实际两次fresh producer build，不以相同字节的PM兼容binary代替image构建；source Git/tar/逐文件清单/完整buildlog对应，binary无VCS stamp、没有registry发布digest。

PM独立literal/新DB与原独立key在 `http://10.1.2.3:18032` / `https://10.1.2.3:18432` 正常嵌入SPA亲跑：Nodes创建credential `9546b52a30de14633c15106a5d15c813`、Node `05c37b162749ca14874418625cda3b40`（外部10.1.2.22/root/22）；fresh SSH DNS/connect/auth/command四true、原首次trust/System真实Debian12 available kernels、API未知404和HTTPS页面200。浏览器仅为测试SAN证书忽略信任错误；另用显式CA trust核该证书IP SAN/HTTPS200，仍不证明生产TLS信任。

正常System显式apt Task `b247657b4fcca461c8378af40518feab` 原202/queued→succeeded/completed/exit0/raw0、11条原日志。v1 container `913cc00a90cb1dee38246559589092d4fd12d46e94edf2db8e37f5b35e41c2fe` 正常SIGTERM/exit0后stop/remove/load同image，v2 `20aa756c4cbb6acbf3e9ae4fc3e5dd0504ffe1cd8485a41b1dcd48c6be0b6144` 同wholeDB/key，新browser回读零POST；停止取库时Task、TaskLog、credential、Node、trust五表全列/原BLOB精确相同，恰1Task/11logs。再替换为新v3 `5f94e3ae9b7e95135ded19178923f70b07b61c35343cdea298e14e2137e57371`，显式fresh SSH/System真实解密并继续控制；第二次显式apt `fed071695d9c9f670df9869446ff73aa` 同原终态/11logs。最终恰2Task/22logs，旧行全值保持，每条Task九字段及日志六字段精确SQL=HTTP=SSE=DOM，无重放。实际apt无stderr/警告输出，不造记录；OS/System不推Core ready，未重跑旧reboot矩阵。

缺key、非法filekey、非法env覆盖validfile、显式TLS缺pair/不匹配pair均APP_CONFIG_FAILED/exit1、freshDB为空、失败早于DB/listener。原DB使用不同有效key时正常UI freshSSH返回原500/INTERNAL_ERROR，server真实credentials.secret_decode；恢复原key的新container `24ed312a114a1ef65c76639e231735a401ab4164b653d8d32b2cd8c237cb2346` fresh SSH/System成功，两原Task/log/credential/Node/trust行不变，新browser回读零POST。所有实际正常Controller停止exit0/running=false/pid0。同一image提取binary直接Linux `http://10.1.2.4:18036` SPA/API200、SIGTERMexit0；原baseline Linux证据另存且只保其原范围。

已知PM材料探针失败保持：对已存在stopped容器误用run导致name conflict，随后浏览器连接拒绝且零POST；修正为正式replace的新容器后继续成功。tar成员核验初次未计根目录项、只读SQL初次用了错误trust表名，均定向修正且不改产品/DB。daemon停止guard初次把namespace PID19当hostPID1824387，前置即阻断、daemon未被误停；本人核实际NSpid/cmdline/runtime-root inode后以正确hostPID正常SIGTERM。所有输出与SSH现有stty stderr保留，不把探针修正当产品修复或删除失败原件。

长期材料根 `/work/xui/.local/pm00-controller-docker-2032/`：Worker `worker/m1-delivered-3dc1350e/` 原385项source/image/binary/输入/日志/SQL-SSE-DOM/运行和失败材料逐文件hash核一致、mode保留；`worker/m2-fact-correction-5aa230bc/`独立保存事实修正3项及manifest，旧manifest不覆；`worker/m3-browser-dependency-inputs/`另保原Playwright package/lock，`replay/`保相同薄工具及可再生环境准备。PM `pm/m2-acceptance-complete/`已核保全579项独立输入/所有runs/artifacts、原startup/Reference/runtime失败和baseline生产原件；第一次复制遇stale socket非regular file而停止，不冒完整，核m2后清理仅该不完整重复副本并保失败记录。仅本题新材料核存，不重hash旧40GB或#2026。可用镜像/命令取[部署指南](../CONTROLLER_DEPLOYMENT.md)。

host只在test写入：Worker与PM所有Controller/失败容器停止移除，独立daemon/RootlessKit/containerd/private namespace已按本人hostPID正常停止，socket已移除，18032/18432/18034/18434无listener。最终已保存 `runtime-bootstrap-final.tar`（完整final launcher/config/CLI、下载原件、全部daemon失败日志与productioncompat原件）；核归档后仅清理本人独立daemon可再生data-root（约15GB），保runtime-root/exec残留、worker/pm-acceptance源码/镜像/wholeDB-key/TLS与原日志/test输入，约1.2GB供后续owner按本授权接管。默认Docker29.6.2 `/volume1/@docker` 与zerotier/devbox/smartdns/clash同ID持续运行，只读核验未停改；Node22保持外部运行。host独立runtime已停且data-root已清，需按原材料重建并load镜像才能再次run；不能换用默认daemon。受限DB/key/TLS为test内UID1000/0600与本地ignored输入，host/Node密码原profile只引用路径，不进入Git/image/context或终包内容。

Worker已安全返回（1307），首交付1308及修正文档最新delivery1315（实际SHA `5aa230bc61b4d7fa960f1ec881de4c9fe811ed2f`，1314手写SHA更正保留）由本人审读。自然completed/error=null与精确close/archive、唯一PR exact head/merge、Issue和材料Git回收的最终事实只取[#2032](https://github.com/wcyws/xui/issues/2032)终包与原消息箱；不预写未来accepted/merge。此能力无获准未完成债；实际仅LAN、linux/amd64，普通-p、公网客户端/生产证书信任、多架构/registry和Core完整能力不冒实测。后续host材料owner沿Supervisor本輪用户手动root包接管，不新增业务派遣。
