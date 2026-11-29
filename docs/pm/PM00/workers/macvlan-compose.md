# 从源码构建独立 LAN 中心并重建配对数据

[Worker #2320](https://github.com/wcyws/xui/issues/2320) 直属 [PM00-2318](https://github.com/wcyws/xui/issues/2318)。W00-2320 单写本结果。当前默认 Sol 6.2/max 适合已查明的部署适配，PM Astra/high 负责两源合成与现场。先从本树 docs/README.md 沿 Worker 路由；产品依据为 PRODUCT 的产品定义、Controller 运行、Controller 备份恢复与 Core 扩展，C00-F01～F06 的现运行约束见 [配置与启动](controller-runnable-config-startup-contract-640.md)。完整用户链及剩余 owner 见 [PM 入口](../README.md#当前任务--固定-compose-中文中心-2318)。

## 实现与交付

从本树根目录 docker compose build，再 up，配置父接口、子网、网关、确定可用的静态 IPv4、TZ，浏览器直接打开容器 IP:80 的生产中文 SPA。固定 linux/amd64 构建与官方 alpine:latest 的发行摘要，保留 .38 固定的 Xray 和各 sing-box 运行工具、清单和许可证。项目 ./data 绑定 /data，首次空目录准备一把持久原钥。已有数据缺钥提示恢复，保住原库；重建沿用相同配置/DB/key，原 codec 严格校验，原始密钥不展示、不进镜像。普通旧启动方式继续工作。现有 Dockerfile → web/build-production.sh、tools/release/controller/build-artifacts.sh → cmd/xpanel-controller → app.LoadControllerConfig、Open/Migrate/Build/Start、credentials codec 是真实链路。复用原 install.sh 空目录初始化/key 保护和 3x-ui 的 build/持久 bind，具体适配按源码决定。固定的 3x-ui 2730e4d 位于公共 reference_projects/MHSanaei__3x-ui。

允许修改根 compose.yaml、根 .env.example（确需时）、Dockerfile、.dockerignore、tools/release/controller/ 下本结果需要的 Compose 初装脚本，以及本任务文件的 Worker 交付章节。其他路径若实测为直接依赖，先说明具体 caller/cause 给 PM 调整。没有批准的业务删除或未完成债。只在分配的 detached 树和自建开发容器/隔离工作目录实施，不能使用 NAS、两台来宾或其他角色材料。给 PM 实际源码 SHA、部署前提、确切命令、观察值及证据边界；使用环境的构建或网络实差说明原命令和错误，有能继续的直接工作即继续。仅返回 detached commit，不建分支/PR。

本任到可交清的首段实现、开发端可行的构建与跨容器数据观察，或出现需直属 PM 处理的具体依赖为止；首项真实集成证据发送 checkpoint；交付或范围扩张时先报 PM，按原链处理续任/交回。提前反思信号为运行构建资产变化、需改中心持久配置权威或 NAS/共享现场权限。本任务不委派助手。

## Worker 交付与开发验证

可构建源码 `fe3d8ccf398613f2d65ff6d88f46bb03dc6c2b0c` 已在原链交 PM，后续提交补齐 Git 排除和本节。PM 已将首版集成到 `ba8f7159` 并接管现场构建。`compose.yaml` 使用 Dockerfile 的生产构建，限定 `linux/amd64`。官方 `alpine:latest` 当次读回为 `3.24.4`，索引 `sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf`，amd64 manifest 为 `sha256:0f49f331d9212aff11b932863be4eb01cdf962969aa86dab7d1ee21ac6f5f52b`。运行层增加 `flock`、`openssl` 和 `tzdata`，沿用 Alpine 自带 CA bundle。

### 启动和重建

在支持 macvlan 的 Linux Docker Engine 上使用 Compose 插件。复用既有网络时使用支持 `!override` 的 Compose 插件。项目目录要能创建并写入 `data/`，并使容器进程可访问它。父接口在 Docker 宿主上选取，填写该网段的 IPv4 CIDR、网关和已确认空闲且排除出 DHCP 自动分配的静态地址。网段与宿主已有 Docker 网络地址池重叠时，选择已存在的正确 macvlan。浏览器从另一台可访问该 LAN 的设备打开 `http://<MACVLAN_IPV4>/`，项目直接使用容器的 80 端口。macvlan 的宿主父接口通常无法直接访问容器。

从固定源码项目根目录准备 `.env`，首次可执行 `cp .env.example .env`。填写 `MACVLAN_PARENT`、`MACVLAN_SUBNET`、`MACVLAN_GATEWAY`、`MACVLAN_IPV4` 和 `TZ`，时区默认 `Asia/Shanghai`。保留已有 `.env`。以下是由项目创建网络的命令。

```sh
docker compose config -q
docker compose build
docker compose up -d
docker compose ps
```

复用已有网络时，前四个变量填实际现网值，另在 `.env` 中设置 `MACVLAN_NETWORK` 为现有 macvlan 的准确名称，例如 `MACVLAN_NETWORK=vnet`。Compose 先在每个文件内插值，再合并；叠加后的网络只有 `name` 和 `external: true`，项目沿用现网的地址池。

```sh
docker compose -f compose.yaml -f compose.external.yaml config -q
docker compose -f compose.yaml -f compose.external.yaml build
docker compose -f compose.yaml -f compose.external.yaml up -d
docker compose -f compose.yaml -f compose.external.yaml ps
```

重建时使用同一项目目录、`.env` 和 `data/`。重新 `build` 后按原 `-f` 选项运行 `up -d --force-recreate`，再从原 IP 回访。`./data` 整目录绑定 `/data`，其中包含 `controller.db`、运行中的 SQLite WAL/SHM、数据库内保存的设置/节点/加密凭据以及 `controller-key.b64`。复制整目录前先正常停中心，使 SQLite 完成写入。部署已带原库时先放回与之配对的密钥。若日志提示缺钥，恢复原 `data/controller-key.b64` 后重跑原 `up`。Git 排除根 `.env` 和 `data/`，Docker 构建白名单排除这两项以及开发产物。

### 接线和复用

- Compose 采用 [3x-ui 固定 Compose](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/docker-compose.yml) 的 `build.context`、`build.dockerfile` 与宿主目录绑定结构，替换为 XUI 的 `./data:/data` 和静态 macvlan。其 [Dockerfile](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/Dockerfile) 的 Alpine 时区依赖及 [启动脚本](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/DockerEntrypoint.sh) 的 `exec` 方式用于本入口。对照上游 `428dfe7709e731692d4de02ce3a52ea28f87d0c6`，Compose 相同，Dockerfile 的差异是 Node 26 与 TARGETVARIANT，XUI 继续使用自身已锁定工具链。端口发布、PostgreSQL、Fail2ban、ACME cron 由参考的自身运行结构需要。现有镜像 `LICENSE.3x-ui` 与参考的 GPL-3.0 LICENSE 逐字节相同。
- `tools/release/controller/compose-start.sh` 直接采用本基线 `install.sh` 的 `flock`、空目录检查、`umask 077`、临时文件内 `openssl rand -base64 32`、清理和原子 `mv`。Compose 已准备并绑定目录，锁定 `/data` 本身可串行准备密钥且避免持久锁文件。凡目录已有内容且找不到原钥，给出恢复路径并在启动前退出。已有钥交 `LoadControllerSecretCodec` 原语义校验。脚本随后以 `exec` 启动原程序。普通 `docker run` 与历史安装器走原镜像 ENTRYPOINT。
- `web/build-production.sh`、`build-artifacts.sh --client-only`、Controller 命令及版本清单沿用 `a7fd6b0`。Xray `26.11.9`（`676eaf6`）和 sing-box musl `1.14.4`、`1.14.5`、`1.14.6` 均由原清单下载、验证并复制到原 `/usr/local/lib/xui/`；清单和许可沿用 `/usr/share/doc/xui-controller/`。时区文件由 Alpine `tzdata` 提供。

### 开发端观察

- 正式 Compose 二进制 `5.1.3` 与 `5.8.1` 均通过 `config --format json`。隔离输入为 `eth0`、`192.0.2.0/24`、网关 `192.0.2.1`、静态 `192.0.2.42`。默认解析为 macvlan/父接口/IPAM；叠加解析为外部 `vnet`，无 driver、父接口和 IPAM 配置。两者服务配置逐项相同，含项目 `data`、`/data`、固定 IPv4、生产构建和 TZ，均无宿主端口发布。缺固定地址或叠加缺网络名时报具体变量。Git 实查忽略 `.env`、`data/controller.db` 和 `data/controller-key.b64`，跟踪 `.env.example`。
- 独立目录内以 Node `22.23.5`、npm `10.9.9`、Go `1.25.14` 运行 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 bash web/build-production.sh` 得到静态 amd64 生产二进制。原 `build-artifacts.sh <隔离输出目录> --client-only` 校验四个工具的下载与二进制摘要。在已校验的官方 Alpine 根安装同 Dockerfile 的依赖，四个工具 `version` 实读、各许可与清单存在，`Asia/Shanghai`/`Etc/UTC` 分别返回 `+0800`/`+0000`。在私有网络命名空间用 Compose 启动脚本按默认 `0.0.0.0:80` 访问 `/nodes`，HTTP 200 返回 `lang="zh-CN"` 和标题 `XUI 管理中心`。生产页面引用的内嵌资源 `/assets/index-D39g5hUK.js` 单独请求也为 200。
- 将相同生产产物置于两个隔离 Alpine 文件系统。第一进程冷启动生成 `0600`、严格解码 32 bytes 的原钥，迁移 28 项至 schema `3015`。经正常 HTTP API 写入 Node `fa8d4d2be776299fb495656648252046`、凭据 `e3992e92faa0619a202c0746a48e2e18` 和显式 Draft core 元数据。将同一数据目录移动到第二文件系统后启动新进程，迁移新增 0，数据库和密钥 inode 及密钥字节一致。读回原 Node、凭据安全视图、Draft v2 原值，保存的凭据在本机隔离 OpenSSH 通过新的连接，按 `true`、`uname`、`cat /etc/os-release` 取得 DNS/连接/认证/命令均成功的真实回执。两个进程均 SIGTERM 正常退出。
- 同一库暂移原钥，启动脚本以 1 退出并提示恢复 `/data/controller-key.b64`。注入坏钥时原 codec 以 `secret_file_decode` 失败并退出 1。两次数据库摘要均相同。恢复原钥后完成上述读回。按原方式直接运行 Controller，显式指定监听地址及外置密钥，并使用原 `/var/lib/xui/controller.db` 路径，实际获得 HTTP 200、退出 0。既有配置/密钥/参数聚焦测试通过。
- 另跑的基线 `TestRunControllerServesPersistedDashboardSummaryFromProductionComposition` 实得 503。其 fixture 直接存不可解密的 `opaque-run-controller-dashboard-secret`，实际首轮 polling 记录 `SecretCodec.Decode` 失败。该测试、polling 和 Controller 源码与基线逐路径无差异。首个开发探针曾误把导航预期写成「仪表盘」，在读 SPA 时退出；以独立空目录按基线 `web/index.html` 和 `AppShell.tsx` 的实际标题、语言、导航重跑通过。

### 本任交回

本任已到约定交回点。开发端 standalone Compose 的实际 `build` 到达默认 Unix socket 后报 `dial unix /var/run/docker.sock: connect: no such file or directory`。上述两个 Alpine 文件系统的运行与重开证据来自 `chroot`、真实生产进程及本机 OpenSSH。PM 自管 daemon 按当前集成源码执行真实镜像 build，接续另一 LAN 设备浏览器与新容器复用 `/data` 的独立验收，再按 #2318 继续完整管理员流程。Worker 交清 detached 提交、操作材料和验证，结束本段写入。

## PM 的独立验收

独立构建使用 NAS 的 Docker 29.6.2、Compose 5.1.3 和已有 macvlan。运行源 `ba8f7159`；随后用完整源码 `5a7edd07` 再 build，镜像 ID 均为 `sha256:a929052e93b17c315ee240222a262246880618842a6986a1fb34c1721aec4694`。Alpine、生产 SPA 与中心程序、固定 Xray 26.11.9 和 sing-box 1.14.4/1.14.5/1.14.6 的构建均已完成。普通网络和已有网络的执行命令见[部署指南](../CONTROLLER_DEPLOYMENT.md#从源码构建-macvlan-中心)。

另一个 LAN 客户端的 Chromium 直接连接容器 TCP 80，页面标题“节点工作区 · XUI 管理中心”。PM 在正常页面创建独立的受限 SSH 凭据与 Node，用三个远端只读命令取得 Debian 12 回包，并在 System 保存快捷命令。强制重建使容器从 `af5d134b` 换为 `23455951`，仍用同一宿主绑定，DB/原钥 inode 与原钥摘要相同。全新浏览器回读 Node `712035df93a09e1c49d2e1582dc7896b`、原 Credential ID、快捷命令 `EMD5IMSVI56XXC2JTUTRYPFJMQ` 的原值与时间。第二次未输入凭据，实际 SSH 再次返回 Linux、同一 Debian 12；两次请求分别为 `80c18bd69676ca4cf797f5576e9e65bc`、`9e90984df11a47e402f2a125249bd087`。PM 另跑 Dashboard 探针/资源与 sing-box 实例组件检查通过。两代外部浏览器观察、截图及容器绑定记录留在 PM 的本任务现场目录。

分时容器已经移除，原地址归还来宾。两代实际配对验证用的是原分步 UI；首次接管、编辑与完整用户交付由 [#2318](https://github.com/wcyws/xui/issues/2318) 接续。原有 Dashboard Go fixture 的 503 见上方开发证据。
