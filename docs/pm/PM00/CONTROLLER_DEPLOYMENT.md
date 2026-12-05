# Controller Docker 与 Linux 运行说明

## 绿联 NAS 单文件安装

使用 Linux/amd64 的绿联 UGOS Pro 和内置 Docker。确认 NAS 的 Docker 可访问 GitHub Release 的下载地址及其重定向目标，局域网允许容器使用独立 MAC。首装和从 alpha.3 升级都只需下载同一份公开 YAML。[下载 0.2.0-alpha.4 的 docker-compose.yaml](https://github.com/wcyws/xui/releases/download/0.2.0-alpha.4/docker-compose.yaml)

1. 在 NAS 的 Docker 中选择「项目 → 创建」，项目名称填 `xui`，存放路径选择一个空目录。
2. 选择「导入」，打开刚下载的 `docker-compose.yaml`。默认连接已有的外部 macvlan `vnet`，使用 IP `10.1.2.12`、MAC `02:22:02:22:02:12` 和容器 DNS `10.1.2.3`。确认该地址和 MAC 空闲，且 IP 在 DHCP 自动分配范围外。
3. 保持「创建完成后立即运行」，点「立即部署」。首次部署时 Docker 自动下载同版预编译运行包并装配本机镜像。待项目显示「运行中」，从另一台局域网设备打开 `http://10.1.2.12/nodes`。如果调整过 IP，使用新地址。通过受信任的管理网访问中心。

在 `10.1.2.0/27` 网段改地址时，在 YAML 同目录的项目 `.env` 中只填下列一项。部署时 Compose 会把尾号文本拼入两个地址，一位数写法给 MAC 多拼一个 `0`。按实际可用地址填写。

| IPv4 尾号 | `.env` 示例 | 容器 IPv4 和 MAC |
|---|---|---|
| `10` 至 `30` | `XUI_IP_SUFFIX=13` | `10.1.2.13` / `02:22:02:22:02:13` |
| `1` 至 `9` | `XUI_IP_SINGLE_DIGIT=9` | `10.1.2.9` / `02:22:02:22:02:09` |

使用命令行时，在项目目录运行 `docker compose -f docker-compose.yaml up -d --build`。改用其他网段或 MAC 前缀时，在 YAML 填写实际的 `ipv4_address`、`mac_address`、`dns` 和外部网络 `name`，按需调整 `TZ`。没有现成 macvlan 时，按同一文件底部注释改为创建网络，填 NAS 的实际父接口、LAN 子网和网关。

项目会在 `./data` 中初始化数据库和配对密钥。更新时在原项目中换用新版 YAML 并重新部署，沿用原项目目录和整个 `data/`。已有库缺密钥时，先把该库原来的 `controller-key.b64` 放回 `data/`，再启动。备份时一同保管原配对密钥。[管理页备份和恢复](#正常页面备份与恢复)

安装完成后可继续[接入和管理节点](#接入与管理节点)。中心使用与 NAS 各自独立的直连地址，建议从另一个局域网端点打开中心，Docker 宿主经 macvlan 父接口直访会受到网络隔离限制。

### 0.2.0-alpha.4 首装或从 alpha.3 升级

打开 0.2.0-alpha.4 发行页，在 Assets 中只下载 `docker-compose.yaml`。NAS 的 Docker 会从 YAML 内的同版地址下载 `xui-linux-amd64.tar.gz` 并装配本机镜像。部署前请准备一台能访问管理网的电脑或手机，用于打开中心。[0.2.0-alpha.4 发行页](https://github.com/wcyws/xui/releases/tag/0.2.0-alpha.4)

**首次安装。** 在绿联 Docker 的「项目 → 创建项目」中选择空目录并导入 YAML。使用默认配置前，确认现有网络 `vnet`、DNS 和上表的网段符合本机设置，默认 IP/MAC 可用，项目和容器名 `xui` 可用。若在已有中心旁边试装，请给新项目使用独立目录、项目名、服务名、容器名、hostname、镜像标记和空闲 IP/MAC。保留 YAML 中的同版运行包地址。点击「立即部署」，等项目卡片显示运行中，从另一台设备打开 `http://10.1.2.12/nodes`（改址时使用实际 IP）。新中心应显示空的节点清单，并在项目的 `data/` 中生成自己的库和密钥。

**从 alpha.3 升级。**

1. 打开原中心，记下一个已有节点的名称与地址、一项已存凭据的名称以及一条历史任务。记下绿联原项目的存放路径和中心 IP。
2. 在绿联 Docker 停止原项目。把原 YAML、项目使用的 `.env`（如有）和**整个 `data/` 目录**一起备份到另一目录。核对备份中有原来的 `controller.db` 和 `controller-key.b64`；保管好密钥。
3. 在原项目目录换入下载的 alpha.4 YAML。将原有的项目名、容器名、外部网络、IP/MAC、DNS 和 `./data:/data` 挂载对应到原设置，保留新版镜像标记和同版运行包地址。使用原项目重新构建并启动。使用命令行时，可在原项目目录运行 `docker compose -f docker-compose.yaml up -d --build --force-recreate`。
4. 从另一台设备新开浏览器，访问原中心地址的 `/nodes`。核对原节点、凭据和历史任务；已有配置草稿时，进入原节点重开草稿。若看到空清单，先停止项目并检查实际挂载的宿主目录。若日志提示「已有数据，缺少原密钥」，从同一停机备份恢复该库配对的 `controller-key.b64` 后再启动。

绿联官方 Docker 已在空目录从公开包构建、启动并显示运行中。在已有中心旁边实测时使用独立名称和地址。升级实测从真正的 alpha.3 配置、数据库和配钥启动，原目录换版后，2 个节点、2 项凭据、4 条历史任务和已保存的源草稿均与升级前一致。两次均由另一台局域网设备的浏览器打开。

在普通 Docker 上，本版另用 Docker 29.6.2、Compose 5.1.3 和 Buildx v0.33.0，按公开 YAML 原样部署。若构建提示缺少 Buildx 或远程上下文返回 tar 头错误，先检查 `docker buildx version`，再核安装环境能否解析并访问 GitHub 的发布地址与下载重定向域名。隔离测试修正这两项环境条件后成功，另一台设备的浏览器通过仅通往测试网络的临时通道打开默认中心。三处程序与浏览器 JS、CSS 的摘要均对应同一公开包。[公开成员摘要与三条实装记录](https://github.com/wcyws/xui/issues/2389#issuecomment-7430849010)

### 安装后试用节点、凭据和克隆

在桌面侧栏或手机菜单打开「节点」。准备目标的 SSH 地址、端口和有权使用的凭据。试克隆时另备一台新目标，并在源节点保存要复制的配置。

| 你要办的事 | 在中心的操作 |
|---|---|
| 更正首次 SSH 失败的登记 | 在原节点行打开「连接与接入 → 更正认证并重试接入」，核对地址、端口，改选适用于这台机器的凭据后提交。在新任务查看本次认证结果。要移除登记，从该行「更多操作」打开移除，核对名称和地址再确认。若提示仍有配置草稿，先回该节点核对草稿的用途。更正后仍无法认证时，打开本次新任务查看 SSH 失败步骤。移除后可在「任务记录」回看历史。 |
| 查看或修改 SSH 凭据 | 点「管理 SSH 凭据」。清单为空时点「新建凭据」；已有凭据按名称选择，需要改动时点「编辑此凭据」。密码和私钥不会回显，只改名称时让替换框留空，保存后重新打开核对。已有节点引用时，删除确认会列出关联节点，可从提示打开该节点。 |
| 区分接入失败、暂时离线及组件版本 | 首次未认证从「连接与接入」处理；曾获权的节点暂时离线，仍可用「管理节点」重开工作区。需要手动初始化时展开「手动初始化管理环境」，看项目支持的版本和匹配资产；推荐组合暂不可用时点「重新核对安装版本」，查看组件发行来源。 |
| 核对操作目标 | 清单按名称和 SSH 地址选节点。进入移除或命令的最终确认时，再核对所列目标及将执行的操作；命令还要核对正文和影响。 |
| 创建用户与填写表单 | 进「用户 → 创建用户」，在灰色示例处填真实邮箱，核对自动带出的名称并按需修改。保存后重开该用户。节点 IP 等目标专属字段也须输入实际值。 |
| 克隆配置并下发到新节点 | 在「克隆节点」选择源，确认内核和已保存的草稿版本。填写新名称、新机的 SSH 地址及凭据，按需改端口。核对后点「确认创建新节点」，再从新节点办理接入。在目标「内核配置」编辑并保存，重开核对；按页面提示补齐目标额度。从目标行「更多操作 → 部署应用」核对预览再确认。打开这次任务和目标的运行确认，对照运行修订；回源节点核对原草稿。 |
| SSH 已通过，但提示已有组件 | 打开本次接入任务的分步结果，查看空机检查列出的服务或路径。按地址到原中心核对管理记录；来源未知时向原管理员核对。旧任务只给泛因时，可保留该原记录，不能据此确定是哪一项服务。 |

若首次接入已通过 SSH，任务回执显示管理组件下载失败，先在新节点核对 DNS 及其对官方发布地址的 HTTPS 访问。回到原节点「连接与接入」，展开「复核已保存节点的认证」。使用原私钥接入时，留空本次密码，点「复核 SSH 认证」，核对登录成功后点「继续下载并安装管理组件」。在继续安装的任务中核对与原任务的关联。下发后查看运行确认时，也要看采集时间；若早于下发，等下一次采集后重读。[桌面与手机实际办理记录](https://github.com/wcyws/xui/issues/2389#issuecomment-7430664203)

### 0.2.0-alpha.3 实装与重建回访

产品提交为 `245e2b19`，发行标签指向封装提交 `c5930f0b`。绿联 Docker 29.6.2、Compose 5.1.3 在空项目从公开地址取得预编译包。独立 LAN 浏览器直访容器，首页、JS 与 CSS 的字节均与发行包一致。[0.2.0-alpha.3 下载](https://github.com/wcyws/xui/releases/download/0.2.0-alpha.3/docker-compose.yaml) · [公开文件及 SHA-256](https://github.com/wcyws/xui/releases/tag/0.2.0-alpha.3)

对已有 SSH 服务的真实节点，本次从「接入节点」选择「仅登记连接资料（不安装）」。在节点页测试 SSH，通过系统运维读取机器的 boot ID 后，在原项目目录执行：

```sh
docker compose -f docker-compose.yaml up -d --build --force-recreate
```

新容器沿用原数据库和配对密钥。新浏览器在同一节点重开原任务和输出，再用已保存凭据读取该机网卡 MAC，两次输出均与独立连接一致。本版实装覆盖到这两次真实远端操作；双核应用、代理收发和计量的既有实证覆盖 Xray 26.11.9 与 sing-box 1.14.6。现场临时项目已撤，默认地址供用户部署后访问。[实装、任务号与回收](https://github.com/wcyws/xui/issues/2357#issuecomment-7367240156) · [双核实证](https://github.com/wcyws/xui/issues/2271#issuecomment-7242938860)

### 中文界面内部候选的实装范围

内部候选 `2357-ec78d87e` 已在绿联 UGOS Pro 的空项目按上述流程部署。Docker 29.6.2 / Compose 5.1.3 从带 SHA-256 的临时内网地址取得预编译包；运行中的 Controller 与候选程序逐字节核同。从独立 LAN 浏览器直访容器的 HTTP 80，看到了「节点清单」并打开「接入节点」，实际 JS 与 CSS 均与该版一致。现场项目及取件服务已撤，固定成品按摘要保留。本次安装覆盖当时的节点清单与接入页。[本次安装与字节记录](https://github.com/wcyws/xui/issues/2357#issuecomment-7339499759)

## 从源码构建 macvlan 中心

在 Linux/amd64 Docker 宿主上的空目录下载公开发行的 `xui-v4-with-cores.tgz` 和同版 `SHA256SUMS`。工程包括该标签的中心源码、两份固定 Go 模块、四份官方核心归档和根目录 Compose 配置。[公开发行与构建来源](https://github.com/wcyws/xui/releases/tag/pm00-2318-compose-v4)

```sh
set -eu
release=https://github.com/wcyws/xui/releases/download/pm00-2318-compose-v4
curl -fL --proto '=https' --proto-redir '=https' -O "$release/xui-v4-with-cores.tgz"
curl -fL --proto '=https' --proto-redir '=https' -O "$release/SHA256SUMS"
sha256sum -c SHA256SUMS
mkdir xui-center
tar -xzf xui-v4-with-cores.tgz -C xui-center
```

构建需要 Docker、Compose 和可访问的基础镜像、npm、Go、Debian、Alpine 软件源。局域网须允许容器 MAC。把中心放在仅授权管理员可达的管理网，能访问中心 HTTP 接口的客户端可执行管理操作。复用已有 macvlan 时使用 Compose 2.24.4 或更高版本。下面列出包内原档；构建脚本按版本目录校验原归档与解出的程序。[固定版本目录](https://github.com/wcyws/xui/blob/pm00-2318-compose-v4/internal/contracts/coreversions/versions.json)

上一版 v3 的包、校验和及实测继续保留。该版在 NAS 官方 Docker 上完成默认构建、独立 LAN Chrome 直访和同 data 换容器回访；首次接入和历史 Task 使用当时冻结的发行来源。[v3 原工程](https://github.com/wcyws/xui/releases/tag/pm00-2318-compose-v3) · [v3 实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7297967669)

| 用途 | 原文件名 | 归档 SHA-256 前八位 |
|---|---|---|
| 代理客户端 | `Xray-linux-64.zip`（26.11.9） | `b651f7e1` |
| 配置检查 | `sing-box-1.14.4-linux-amd64-musl.tar.gz` | `8f7c5f06` |
| 配置检查 | `sing-box-1.14.5-linux-amd64-musl.tar.gz` | `936cc80d` |
| 配置检查 | `sing-box-1.14.6-linux-amd64-musl.tar.gz` | `002ddb6a` |

已有同版可用中心镜像时，保留原镜像选择、Compose 文件和项目数据，可直接走下文的容器替换步骤。NAS 现场以 v3 生产编译的中心程序和已核的 Alpine 3.24.4、四个客户端程序生成了现场镜像。另一 LAN 容器的新 Chrome 直访中心 IP:80，两代容器用同一库和配钥读回原节点、草稿及启用绑定。两端位于同一台物理 NAS，当次隔离了节点 SSH。该现场镜像已撤，部署者自行分配空闲地址。[同版 LAN 与换容器实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7284122215)

部署后可直接查[节点密码试填与保存](#试填或保存节点密码)、[同节点包恢复](#预检和恢复同一节点的自治备份)、[手动整盘重装](#手动整盘重装)、[已应用版本的客户端下载](#从已应用版本导出-xray-客户端)和[手动 TCP 线路调优](#手动-tcp-线路调优)。

首次部署时进入项目目录，从示例创建配置。替换已有容器时沿用其项目目录、原 .env 和 data。

```sh
cd xui-center
cp .env.example .env
```

把解出的工程放入 Docker 宿主的持久项目目录，在项目根目录执行 Compose 命令。`3aefe541` 原源码包中的旧说明会让管理员重新取 #2329；已经展开的项目可直接配置、构建，无需重新取版。旧双稳定版 .38 安装包使用自己的宿主发布端口和安装步骤。[.38 安装及双核实测](https://github.com/wcyws/xui/issues/2271#issuecomment-7242938860)

在 `.env` 填写实际的 `MACVLAN_PARENT`、`MACVLAN_SUBNET`、`MACVLAN_GATEWAY`、`MACVLAN_IPV4` 和 `TZ`。在当前主仓源码构建中，`MACVLAN_IPV4` 填完整地址，容器 DNS 默认为 `10.1.2.3`，其他 LAN 可在同一文件设置 `XUI_DNS`。新建网络时执行以下命令。

```sh
docker compose build
docker compose up -d
```

宿主已有同网段 macvlan 时，在同一文件补 `MACVLAN_NETWORK=已有网络名`，执行以下两条。

```sh
docker compose -f compose.yaml -f compose.external.yaml build
docker compose -f compose.yaml -f compose.external.yaml up -d
```

在另一台 LAN 设备打开 `http://<MACVLAN_IPV4>/nodes`。项目的 `./data` 挂到容器 `/data`。妥善保管整目录；停止/重建后沿用原目录。第一次空目录自动产生 `data/controller-key.b64`；已有数据库须同时保留它。普通中心备份从 System 下载，恢复时由目标部署提供与备份配对的原钥，再在页面选包、预检并确认。不要把 data、密钥或本地 .env 提交到仓库。[正常恢复步骤](#正常页面备份与恢复)

如果已有数据的中心启动后立即退出，用原 Compose 文件查看日志。使用已有 macvlan 时执行 `docker compose -f compose.yaml -f compose.external.yaml logs controller`。看到「已有数据，缺少原密钥。请恢复 /data/controller-key.b64 后重试。」时，从这份数据库原先的受限备份取回配对文件，放到同一项目的 `data/controller-key.b64`。重新执行上面的 `up -d`，再用新浏览器访问原地址。已在有五笔贡献的项目上验证缺钥退出时原库字节完整，恢复原钥后读回三条节点登记、原成员水位、草稿和原任务日志。[同一项目的缺钥提示与恢复实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7271519650)

首次启动可先在「系统维护 → 自存快捷命令」点「新建快捷命令」，保存名称「查看系统盘可用空间」和文本 `df -h /`。回到同一项目，沿用原 Compose 文件、镜像选择和 `.env` 替换容器。仅用根 Compose 的项目执行 `docker compose up -d --no-build --force-recreate`。采用以下两份配置的项目执行：

```sh
docker compose -f compose.yaml -f compose.external.yaml up -d --no-build --force-recreate
```

新开浏览器，访问原地址的 `/system`，在「自存快捷命令」列表选中该记录，点「编辑快捷命令」核对名称和正文。固定程序已从独立 Debian 来宾的 Chrome 读回这条记录。[快捷命令跨容器回访](https://github.com/wcyws/xui/issues/2318#issuecomment-7266582314)

已有节点时，在新浏览器打开「节点」，选原 Node，核对地址和端口。进入该节点的「内核配置」，查看已保存的内核、目标版本、草稿版本和最近应用的修订。在「客户端」选原成员和原节点，核对已保存的启用状态与入站 ID。回到「节点」，保持本次密码框为空，点「测试 SSH 连接」，核对认证和远程命令结果。中心容器须能路由到原 SSH 端点。

固定程序在同一物理 NAS 的独立 Debian 来宾与 macvlan 中心实测了上述回访。两代中心沿用同一 `./data` 与原配钥，新 Chrome 读回原节点、sing-box 1.14.6 草稿 v2 及启用成员；已保存的密码凭据完成真实 SSH 登录并返回 Debian 12，原机 ECDSA 指纹与中心已确认的 v1 信任相合。现场使用项目容器至节点的单目标路由，镜像沿已核官方 Alpine 和客户端层另行构建。该次采用现场镜像。固定 v3 的默认构建及 LAN 回访见本节的 v3 实测。[两条网络路径、管理页与 SSH 原证](https://github.com/wcyws/xui/issues/2318#issuecomment-7266778937)

对于首次接入时已经配置专用密钥的节点，保留原项目的整个 `data/`，按上面的 Compose 命令替换容器。新浏览器直接访问原中心地址，在「节点」选回原记录，保持本次密码为空，点「测试 SSH 连接」。固定程序已用这个流程回访关闭密码登录的 Debian 12 节点 `332c3564`。两代 NAS 容器挂载相同的库与配对钥，目标 sshd 在点击时接受了首次接入的原 ED25519 公钥。页面读回 Linux、Debian 12、Xray 26.11.9 草稿 v3 及原启用绑定。实测浏览器从同 NAS 的独立容器直访中心 80 端口，两代中心各自在隔离其它登记后连接唯一节点副本。[容器替换、原专钥与真实新连接](https://github.com/wcyws/xui/issues/2318#issuecomment-7267598271)

要看远程流量，打开「节点」，按节点 ID 找到对应行，在「代理业务用量」读累计入流量、累计出流量、本周期用量及计数更新、中心接收的 UTC 时间。查看成员时打开「客户端」，选择原成员，在「客户端额度 B 账本」读本周期和历史累计上传／下载，然后按同一个节点 ID 找到已入账贡献、源更新时间与中心接收时间。业务结束后待节点和中心正常采集，再分别刷新节点列表和账本。「尚无已保存观察」表示该行缺少中心观察。一次受控业务的两个页面、原账及两端实际字节见[固定版本的逐行实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7267802440)。

### 接入与管理节点

在「节点工作区」选择「接入 Debian 节点」，输入空 Debian 12/13 节点的 IP 与当前 root 密码。确认目标、安装版本和密码策略后点「配置密钥并接入」。中心记录同一节点的专用密钥，并用独立 SSH 会话验证。重开浏览器或以原配对 data 重建中心后，从节点列表选择「管理节点」即可继续使用已存钥。固定 v3 已在空 Debian 12.15 上用一次接入完成管理安装、验钥与收紧。换容器后，新浏览器留空密码，测试 SSH 成功，目标机记录了同一把专钥的新连接。[首次接入及还场实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7297967669)

如果原接入显示管理环境已安装、管理密钥已验证，但密码策略已恢复，在原节点的「管理节点」中查看旧 Task，点「继续关闭 SSH 密码登录」。页面记录本次结果与原任务；重新打开页面、测试 SSH 或保存字段都不会自动更改口令策略。[Compose 与重建实测](workers/macvlan-compose.md#pm-的独立验收) · [接入与继续操作实测](https://github.com/wcyws/xui/issues/2322#issuecomment-7250362106)

若原任务显示组件下载失败、尚未安装公钥，在同一节点的「管理节点」打开原任务。旧记录缺首次接入的凭据 ID 或 SSH 公钥指纹时，页面说明缺项，仍可编辑和复核当前认证。原绑定完整时，先核目标和 SSH 信任版本，按下段步骤「复核 SSH 认证」。核对已存钥和本次密码的各自结果后，在「组件下载失败后的继续操作」重新输入当前 root 密码，点「继续下载并安装管理组件」。中心记录关联原任务的新操作；节点自行下载并校验资产，安装原专用公钥，以新连接确认密钥及密码策略。重新打开该节点可查看两次操作。[旧记录的实际结果](https://github.com/wcyws/xui/issues/2326#issuecomment-7251114235) · [有原绑定的实际结果](https://github.com/wcyws/xui/issues/2326#issuecomment-7251235813)

远端 IP 或 SSH 端口变化时，在原节点的「管理节点」点「编辑此节点」，填新地址和端口并「保存节点修改」。要重新检查登录，在同页「复核已保存节点的认证」按需填写本次登录密码，点「复核 SSH 认证」。地址和端口未变、只有本次密码需要检查时，可直接打开复核。若显示主机身份变化，从管理员自己的独立渠道核对新端点、算法和指纹，再点「确认此主机密钥」。确认后重新填写本次密码并再次点「复核 SSH 认证」。页面分别给出已存认证和本次密码的实际结果。对端已关闭密码时会显示「对端未提供此认证方式」。重开页面可继续用原节点和原专用钥。「保存节点修改」只改中心资料，「复核 SSH 认证」只执行只读检查。[同节点编辑与免输入回访](https://github.com/wcyws/xui/issues/2324#issuecomment-7250595532)

在保有五笔原账的节点上，管理员把 SSH 监听和登记从 22 改为 22692。首次复核显示待确认，独立核对指纹并确认后，原专用钥成功执行只读命令，对端未提供密码认证。新浏览器留空密码再次登录同一节点，看到新端口、原绑定、成员水位和原任务日志。还原端口时同样要确认原端点并另点复核。[实际操作、账本和归还结果](https://github.com/wcyws/xui/issues/2318#issuecomment-7272124463)

### 试填或保存节点密码

只想检查一个密码时，在「节点 → 选择管理节点」选原节点，在「复核已保存节点的认证」填写本次密码并复核。页面分项显示原认证和本次密码的实际结果。若对端已合法换密且中心以后要用新密码，则到「节点 → 管理 SSH 凭据」，选该节点正在引用的密码凭据，核对 ID、类型及其他引用，点「编辑此凭据」。只换密码时留空新用户名，填写「新密码（原文本）」，点「保存凭据修改」。这会更新所有引用该 ID 的节点所用的中心凭据。用原项目 data 和配钥重开中心，在新浏览器选原节点，保持「本次登录密码（可选）」为空，点「测试 SSH 连接」核对端点、认证和命令回执。[临时密码复核](https://github.com/wcyws/xui/issues/2318#issuecomment-7280781630) · [固定 v3 明确保存与重开回访](https://github.com/wcyws/xui/issues/2318#issuecomment-7285255850)

### 管理员提供核心原归档的工程 v2

从旧 v3 Git 标签仅取得源码时，在工程根目录执行 `mkdir -p build-inputs/cores`，然后按[本页开头的四份原档表](#从源码构建-macvlan-中心)放件。要复核原分层发行方式，可从 #2318 本版取件记录复制完整发行提交号为 `release`，在另一个空目录按下列命令组装。这里的 v1 层提供同一生产编译使用的两个 Go 模块，v2 层只接入四个本地原归档。

```sh
set -eu
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
: "${release:?请先设置 v2 取件记录的完整提交号}"
code=3aefe5415104635cadbffb051d68912cebaf219a
v1=94041750fb0291eb189fb8d7d1c1c57c9974d4bc
git init -q xui-source
git -C xui-source -c http.followRedirects=false fetch --no-auto-maintenance --no-tags --depth=1 https://github.com/wcyws/xui.git "$code" "$v1" "$release"
git -C xui-source archive --prefix=xui-center/ "$code" > source.tar
tar -xf source.tar
git -C xui-source archive "$v1:tools/release/controller/compose-go-inputs-v1" > go-inputs.tar
tar -xf go-inputs.tar -C xui-center
git -C xui-source archive "$release:tools/release/controller/compose-core-inputs-v2" > core-inputs.tar
tar -xf core-inputs.tar -C xui-center
for doc in docs/pm/PM00/README.md docs/pm/PM00/CONTROLLER_DEPLOYMENT.md; do
  git -C xui-source show "$release:$doc" > "xui-center/$doc"
done
cd xui-center
mkdir -p build-inputs/cores
```

在 NAS 将该工程作为项目打开，按前文填写本机网络和 TZ 的 `.env`。运行 `docker compose build`，成功后再 `docker compose up -d`。若使用既有网络，两个命令均带前文的 external 配置。生产编译和系统包仍需各自供应。核心打包步骤依目录表选取每件，检查归档摘要，提取指定成员再检查程序摘要，并运行三个 sing-box 的版本检查。缺件会显示所缺路径，错件在 SHA-256 检查处终止。原在线工程及下节 Go 输入 v1 可按各自固定版本取得。

### 含固定 Go 模块输入的工程 v1

此节记录旧 v1 发行。取得 #2318 本版取件记录的完整提交号作为 `release`，在空目录执行以下命令。产物 `xui-center/` 可以整体交给另一位有权使用该工程的管理员。执行构建的 NAS 只需要 Docker Engine 和 Compose。

```sh
set -eu
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=gc.auto GIT_CONFIG_VALUE_0=0 GIT_CONFIG_KEY_1=maintenance.auto GIT_CONFIG_VALUE_1=false
: "${release:?先设置本版取件记录里的发行提交号}"
code=3aefe5415104635cadbffb051d68912cebaf219a
guide=7efd5c4496677ae002d50d1c77cb2d1a12c86b1d
git init -q xui-source
git -C xui-source -c http.followRedirects=false fetch --no-auto-maintenance --no-tags --depth=1 https://github.com/wcyws/xui.git "$code" "$guide" "$release"
git -C xui-source archive --prefix=xui-center/ "$code" > source.tar
tar -xf source.tar
for doc in docs/pm/PM00/README.md docs/pm/PM00/CONTROLLER_DEPLOYMENT.md; do
  git -C xui-source show "$guide:$doc" > "xui-center/$doc"
done
git -C xui-source archive "$release:tools/release/controller/compose-go-inputs-v1" > go-inputs.tar
tar -xf go-inputs.tar -C xui-center
```

在 NAS 从该目录按上文填写 `.env` 并执行 `docker compose build`。已有 macvlan 时使用上文的两文件命令。两种配置共用这份 Dockerfile。该版将项目内两个模块的六个文件交给构建上下文，Go 先从项目内标准文件代理读模块，其他依赖沿用 Go 官方代理。原生产脚本执行 npm、嵌入 SPA 和 Go 编译，Go 按原 `go.sum` 验证依赖，构建使用 `-mod=readonly`。原在线工程仍可从原管理员入口取得。

| 模块 | 公开 Git 来源与固定提交 | 工程内 ZIP 的 SHA-256 |
|---|---|---|
| modernc.org/sqlite v1.54.0 | [现代 SQLite Go 模块源码](https://github.com/modernc-org/sqlite/tree/693ff386c68d2964fe40d2f3c0b6cd06630660c4) | `b5d588e7447aaf71d0366a721c82b8649a589c4b8e20b114727ca2be8b909059` |
| modernc.org/libc v1.74.1 | [libc 公共镜像](https://github.com/go-ppc/libc/tree/7f6c23a10979fbb9e6f024c4735f51ead22f40b3) | `c3b4fefa48458e2745d33004222873922509f7e57b4d74418afad41883fe298a` |

两份 Go 代理 `.info` 标明的上游为 GitLab cznic，对应提交与表中的公开树相同。发行 ZIP 从公开 Git 对象重新打包，sqlite 的两个嵌套模块有独立 go.mod，按原模块边界排除。两包的 1,850 和 4,164 项均核过原模块内容与文件名，含上游许可、第三方声明和测试文件自带的许可。原 ZIP 容器字节与本版分别识别，两个版本的内容 h1 均匹配原锁。工程与模块的读取权限各沿原来源。

此前一次 NAS 默认 Compose 完成生产编译和 apt 依赖安装，取 Xray 26.11.9 的 `Xray-linux-64.zip` 时因现场出站限制而停止。四份官档已配齐，旧 v3 完整工程已完成默认整镜像构建、LAN 直访和同 data 重建。[完整工程与实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7297967669)

### 将已保存的配置应用到节点

在「内核配置」核对目标节点、草稿版本和业务监听。如果提示缺少节点额度策略，到「节点」为该节点设置「节点额度 A（字节）」和计量方式，点「保存并同步策略」。在「客户端」核对已绑定成员的额度 B。[固定 v3 两条节点实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7299141755)

进入「部署应用」，选同一节点，点击一次「下发已保存配置」，记下新受理的任务 ID。点「刷新」查看该任务的阶段和结果。新开浏览器后，也可在「任务」按这个 ID 打开详情与日志，点「查看节点运行确认」，核对运行修订和 UTC 采集时间。

固定程序在恢复后的独立配对上从已保存的 v3 执行了这个流程。点击前，中心最近应用为 `e442b1bf`，节点实际运行 `21a9a186`，监听回环。新任务 `4ef37ff8` 应用修订 `d5631c83`，节点 Xray 26.11.9 的实际业务监听切到草稿所存的 `172.30.218.8:24861`。新浏览器按原 ID 读回成功、6 条日志和同修订的运行确认。原启用成员、A/B 限制和四条已有贡献均已核对。[显式下发、原任务和实际监听](https://github.com/wcyws/xui/issues/2318#issuecomment-7268361444)

### 从已应用版本导出 Xray 客户端

在「客户端」选择已保存的成员，在「节点绑定」选择业务节点，点「导出静态链接」。配置来源选「最近已应用版本」，导出格式选「Xray 客户端 JSON」。选原绑定入站，填写从客户端实际可达的对外主机地址、入站端口和客户端本地 SOCKS 端口。点「预览静态链接」，展开「来源与观测记录」核对修订，再点「下载 xui-xray-client.json」。文件含该成员的连接凭据，请通过受控方式交给对应客户端。

若选择已应用的 sing-box 修订，中心须保有原 Node 的最近应用指针、对应冻结修订、成员、绑定和当前资格；只取附件可在有原库和配钥的隔离中心操作，节点观测可显示未知。验证代理收发另需可达且运行该修订的节点。旧 .38 的 `7d81d015` 已由中心探针用生成的客户端取得 204，管理员从浏览器下载该修订仍待原保管方交入中心冷副本及配钥。[已应用来源、探针及实际下载范围](https://github.com/wcyws/xui/issues/2318#issuecomment-7285580732)

恢复后下发的 v3 已从这里实际下载。展开的来源记录为 `d5631c83`；一次预览返回的内容与浏览器下载的 549 B 文件逐字节相同。该次手动填写的对外地址和端口取自中心保存的同一连接选择，另核节点实际监听和成员。导出页当时显示运行观察未知。[本次下载及来源记录](https://github.com/wcyws/xui/issues/2318#issuecomment-7270473539)

在独立 LAN 客户系统上运行与该修订匹配的官方客户端，例如可使用 Xray 26.11.9 执行 `xray run -config xui-xray-client.json`。将业务应用的 SOCKS5 代理指向该系统的 `127.0.0.1` 和已填写的本地端口。回到中心「客户端」选择原成员，查看累计及对应节点的贡献水位。页面的运行观察可能显示未知，实际收发和中心固定目标检查各有自己的结果。

恢复后的修订 `d5631c83` 已用上一步下载的原文件在两台独立 LAN 来宾间实测。官方客户端通过本地 SOCKS 向受控接收端提交一次请求，实际上传 7,168 B、收到 13,312 B，两端正文逐字节相同。在「节点」清单看该节点的业务用量，入／出分别增加 12,608／20,774 B，本周期按入出总量增加 33,382 B。在「客户端」选择原成员，其周期、历史及该节点贡献水位均增加上传 7,347 B、下载 13,427 B。两台来宾共用物理 NAS。该次实际运行及用户已核，页面的运行确认窗显示无效。[受控收发、两页时点及固定取版](https://github.com/wcyws/xui/issues/2318#issuecomment-7270718751)

此前在修订 `e442b1bf` 上，用同一台 NAS 的两台独立 Linux 来宾，客户端通过临时单目标 LAN 路由访问原业务监听，对受控接收端实际发出 8,192 B、收回 12,288 B。使用其他 LAN 的管理员应填写自己网络中的可路由业务入站。此前的中心管理页直访发生在同一 NAS 的两个 macvlan 容器间。[客户端、接收端与原账实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7256826803) · [管理页直访](https://github.com/wcyws/xui/issues/2318#issuecomment-7256629118)

### 保存 sing-box 配置，核对当前运行版本

打开业务节点的「内核配置」，选择 sing-box，核对「sing-box 目标版本」。在「sing-box 普通 VLESS」填写该节点可监听的 IP、端口、入站标签和直接出站标签，点「更新本地草稿」，再点「保存草稿」。重新打开该节点，核对已保存内核、目标版本、草稿版本和最近应用的修订。若沿用已有入站，在「客户端」核对原成员仍启用且仍绑定该入站。返回配置页，可分别点「校验已保存草稿」和「编译已保存草稿」查看官校结果、目标和实际成员映射。

固定程序 `3aefe541` 在独立工作库中将同一成员的草稿从 v3 保存为 sing-box 1.14.6 v4。重开中心后，同版官方校验通过，编译结果含原成员。此时「最近应用的修订」仍指向上次真实下发的 Xray 修订。管理员要实际切换时，先核节点 ID、原 SSH 信任以及节点当前管理组件与已装内核的配对，另到「部署应用」点「下发已保存配置」。按新任务核节点实际运行修订，再在「运行总览」检查同一修订的管理行与代理行。本次现场只具备保存、重开、校验与编译的配对条件。[页面、配对及还场实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7257045371)

### 在新 Debian 节点选择 sing-box 初始化组件

「接入 Debian 节点」使用 Xray 26.11.9 与节点组件 .3。需要 sing-box 时，在「节点 → 添加节点 → 创建凭据」保存新机自己的 SSH 凭据，填写名称、地址和 SSH 端口，点「创建节点」。打开该节点的管理页，点「测试 SSH 连接」，与新机独立核对主机指纹。在「初始化管理环境」选择内核类型 sing-box、内核版本 1.14.6、节点组件 `bootstrap-v0.1.7-pm07.24`，填写该节点可用的回环 API 地址。两项均可选时点「开始初始化」，按页面返回的原 Task ID 核安装阶段、管理进程和核心版本。

固定 `3aefe541` 现场，新 Debian 12.15 的 SSH 测试通过。目录列出上述配对并显示“组件暂不可用”，流程停在选择版本处，尚无初始化 Task。节点此时仍可保存配置和成员。在「内核配置」保存该节点的业务入站，在「客户端」创建身份，选择同一节点、对应入站和「启用」，点「保存绑定」。本次同库同钥重开中心后，已存凭据再次登录成功，同一启用成员和入站绑定可回看，最近应用为空。[新节点、发行源与保存回访实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7257306178)

固定 v3 已从生产目录为同一节点取得 .24。初始化 Task `7c6a9d6c` 成功，节点新鲜快照和运行进程均核为 sing-box 1.14.6，原草稿 v2 的最近应用仍为空。[固定 v3 两条节点实测](https://github.com/wcyws/xui/issues/2318#issuecomment-7299141755)

首次应用 sing-box 草稿前，在「内核配置」把「内核 API 地址」填为该节点已安装的回环地址并保存。原节点的 v2 此项为空，下发返回 HTTP 400；填入实际的 `127.0.0.1:29195` 后，v3 下发成功。管理员从应用修订 `30d7d530` 下载客户端配置，经该入站实际发送 7,168 B、收到 13,312 B。固定 Google HTTPS 检查在该修订上超时。[原 Task、客户端与节点和成员用量](https://github.com/wcyws/xui/issues/2318#issuecomment-7299337609)

### 手动 TCP 线路调优

打开「系统运维」下的「系统维护」，找到「TCP 线路调优」，选已接入且已确认 SSH 身份的节点。选直连时填电脑下行、接收窗、至服务器的实测往返时间与丢包、服务器端口带宽、内存及拥塞算法。选中转时再填两台不同节点和各跳实测数据。如果预览提示两端为同一节点，改选其中一端，再预览。接收窗可以选未知。虚拟端口没有报告速率时，记录所用估值。

点「预览线路九项参数」，核对目标 ID、地址、收发方向、限制因素和九项参数。程序中转要分别确认中转机与落地机；内核 DNAT 只有落地机可应用。选「核对并应用此节点」，核实后点「确认应用此节点」。记录返回的任务 ID。「排队中」表示中心已接受请求。点「读取线路任务结果」，展开「九项运行值与文件观察」核对运行前后值和文件核验结果；需要原始数据和日志时，点「查看线路任务」打开该 ID。旧 BBR/FQ/TFO 预设有自己的入口。

比较线路时，选择目标内核支持的拥塞算法，先看预览的收发缓冲上限和九项参数，再决定是否应用。一次直连实测的带宽时延积分别为 11,036 B 和 16,166 B，两组都触及 4 MiB 下限。用当时可选的 CUBIC，两组九值和拟写文件完全相同，管理员停在预览。[两组预览与实际还场](https://github.com/wcyws/xui/issues/2318#issuecomment-7271181567)

要撤回该次更改，在「从原线路应用任务恢复」选同一节点，填原应用任务 ID，点「核对原值与文件」。逐项核对该次应用前的九个运行值和专用文件原态（原本缺失，或有原文及 Base64）。可点「取消」退出；要恢复则点「确认恢复此节点」，用新任务 ID 查看恢复结果及关联的原应用。若结果为部分完成或未知，先核原任务、节点现值和文件。[各拓扑实测与版本范围](workers/tcp-route-tuning.md#固定实现的独验与界面返修)

| 原节点与应用记录 | 管理员实际得到的结果 |
|---|---|
| 独立工作本用该节点九个真实原值建立了 420 B 专用试验文件。一次应用 `0957ef65` 后文件为 340 B。 | 按同节点的这次应用确认恢复，`db4318e2` 成功。独立读回九个原值，420 B 文件与应用前逐字节相同。[一次应用与恢复](https://github.com/wcyws/xui/issues/2318#issuecomment-7281318634) |
| 较早的直连实测中，该节点原本没有专用文件，应用后写入 340 B。 | 按原应用确认恢复后，九值复原，专用文件回到缺失态。[原文件缺失的恢复](https://github.com/wcyws/xui/issues/2328#issuecomment-7252169557) |
| 同一历史节点有两笔应用，分别用各自 ID 核对。 | 较早的 `82bfff9f` 因有后续调优返回 409。较新的 `11b9d5f0` 可预览原值和文件，管理员点了「取消」。遇到 409 时先查该节点的后续任务；两次不同实际设置后的连续撤回仍无现场实证。[两笔原应用的核对结果](https://github.com/wcyws/xui/issues/2318#issuecomment-7275430594) |

## 一键部署并在中文中心完成节点试用 #2269

在具有 Docker 权限的 Linux amd64 宿主执行。终端提示密码时，输入自己的 GitHub 仓库 Contents 只读令牌。命令校验安装包 SHA256，安装器核对镜像 ID。

~~~sh
sh -c 'set -eu; d=$(mktemp -d); trap '"'"'rm -rf "$d"'"'"' EXIT; cd "$d"; curl -fsSL --user x-access-token -H "Accept: application/octet-stream" https://api.github.com/repos/wcyws/xui/releases/assets/785657606 -o xui.tar.gz; echo "03a6b3a397aeadcd9ac87891d5b008e8a3f478c203ed1a2b05abcb22bbe1b980  xui.tar.gz" | sha256sum -c -; tar -xzf xui.tar.gz; ./install.sh'
~~~

宿主需要 Docker Engine、POSIX sh、curl、tar/gzip、sha256sum、openssl、flock、可写 HOME 和空闲的 18032 端口。中心须能访问节点 SSH 和所选业务入站，节点初始化须能下载 GitHub 组件和固定 Xray。节点出口须能访问固定 HTTPS 探测目标。

浏览器打开 **http://127.0.0.1:18032/nodes**。远程 Docker 宿主可先运行 `ssh -N -L 18032:127.0.0.1:18032 用户@Docker宿主`。默认在宿主回环监听，中心没有内建登录。已有同名容器时保留原安装目录、数据和密钥，再按[停止和替换](#正常控制停止和替换)操作。

在「节点工作区」添加 SSH 凭据和独立节点、测试 SSH，需要时初始化。保存节点额度 A、Xray 普通入站和出站、客户端身份、入站绑定和额度 B。从「部署应用」显式下发同一节点，查原 Task 与同节点运行确认的修订。再从「运行总览」为已应用入口保存选定身份和中心可达的业务地址，点击「立即检查所选连接」，核观测时刻与来源修订。完整任务和日志可从「任务记录」打开。探测成功为中心经该连接请求固定 `https://www.google.com/generate_204` 得到 HTTP 204。

固定版 `controller-2269-zh.1` 由源码 `394be2dd7d07b4902311a2410005b464a3bcb1f8` 构建，镜像 `xui-controller:2269-zh-394be2dd`。安装包与镜像携带许可和来源文件，同一发行页提供对应源码及校验。已从此资产空库、独立 Debian 节点亲验上述流程，并在桌面和手机各核 11 个入口。试验 DNS 使用保留地址，因此仅对本次节点的该地址设置 TCP 443 的 Freedom 规则。网页显示本版支持 Xray，sing-box 运行依赖见 #2271。 [发行、源码和证明](https://github.com/wcyws/xui/releases/tag/controller-2269-zh.1) · [独立验收](../PM16/workers/ui-first-console.md#固定发行与独立验收)

## 一键部署并从原下发任务查看节点确认 #2265

在有 Docker 使用权限的 Linux amd64 宿主执行。终端提示密码时，输入自己的 GitHub 仓库 Contents 只读令牌。命令校验发布包 SHA256，安装器核对实际镜像 ID。

~~~sh
sh -c 'set -eu; d=$(mktemp -d); trap '"'"'rm -rf "$d"'"'"' EXIT; cd "$d"; curl -fsSL --user x-access-token -H "Accept: application/octet-stream" https://api.github.com/repos/wcyws/xui/releases/assets/785356030 -o xui.tar.gz; echo "c7bd71ff173f87f946b35960b7c11adc91edd995981bbb3171a7d6672d848e64  xui.tar.gz" | sha256sum -c -; tar -xzf xui.tar.gz; ./install.sh'
~~~

宿主需要 Linux 容器模式 Docker Engine、POSIX sh、curl、tar/gzip、sha256sum、openssl、flock、可写 HOME 和空闲的本机 18032 端口。中心需能访问节点 SSH，首次初始化需能访问 GitHub 节点组件和固定 Xray 资产。

浏览器打开 **http://127.0.0.1:18032/nodes**。远程 Docker 宿主可先运行 `ssh -N -L 18032:127.0.0.1:18032 用户@Docker宿主`。默认只监听回环，中心没有内建登录。已有同名中心容器时，先核对原部署目录、`data/` 和 `secrets/controller-key.b64`，再按[停止和替换](#正常控制停止和替换)操作。

从「节点工作区」添加凭据和节点，测试 SSH，需要时初始化。保存配置后在「部署应用」选择节点，显式点击一次「下发已保存配置」。点「查看原任务详情与日志」，记下任务数据中的 `revision_id`，再点「查看节点运行确认」。同一节点的「采集时运行确认」显示原 UTC 采集时刻、结果和运行修订。只有采集时已确认且修订相同，才表示该采集时刻确认了这次版本。手动重读只读取中心已保存的观察。找回旧任务也可沿 [#2263 的入口](#一键部署简体中文管理中心-2263)。

固定发行 `controller-2265-zh.1`，源码 `f45023df`，镜像 `xui-controller:2265-zh-f45023df`。已亲验从 GitHub 下载、校验、安装，从空库接入独立节点、在浏览器真实下发一次、打开及重读保存的运行确认。核对原任务、原节点、修订和采集时间，期间没有额外下发。 [固定发行](https://github.com/wcyws/xui/releases/tag/controller-2265-zh.1) · [独立验收](../PM16/workers/push-node-confirmation.md#pm-独立验收) · [产品 PR #2266](https://github.com/wcyws/xui/pull/2266)

## 一键部署简体中文管理中心 #2263

在有 Docker 使用权限的 Linux amd64 宿主执行。终端提示密码时，输入自己的 GitHub 仓库读取令牌，私有仓库 Contents 只读权限即可。命令校验发布包 SHA256，安装器核对实际镜像 ID。

~~~sh
sh -c 'set -eu; d=$(mktemp -d); trap '"'"'rm -rf "$d"'"'"' EXIT; cd "$d"; curl -fsSL --user x-access-token -H "Accept: application/octet-stream" https://api.github.com/repos/wcyws/xui/releases/assets/779430659 -o xui.tar.gz; echo "cff4f7275d46ebd043027c0e4b1d2800a2f96e94d01738705be4aedf6fc2b1d8  xui.tar.gz" | sha256sum -c -; tar -xzf xui.tar.gz; ./install.sh'
~~~

宿主需要 Linux 容器模式的 Docker Engine、POSIX sh、curl、tar/gzip、sha256sum、openssl、flock、可写的 HOME 和空闲的本机 18032 端口。中心需能访问节点 SSH。初始化需能访问 GitHub 节点组件和固定 Xray 资产。

浏览器打开 **http://127.0.0.1:18032/nodes**。远程 Docker 宿主可从自己电脑运行 `ssh -N -L 18032:127.0.0.1:18032 用户@Docker宿主` 后打开同一地址。默认只监听回环，中心没有内建登录。保留同一安装目录的 `data/` 和 `secrets/controller-key.b64`。已有旧版本的 `xui-controller` 容器时，先按[停止和替换](#正常控制停止和替换)核对原部署目录，再用原目录和密钥替换容器。

在“部署应用”明确选择节点并下发。最近受理卡中的“查看原任务详情与日志”可以收藏。以后重开部署页，从“任务记录”进入最近 20 条，按“下发节点配置”、节点 ID、时间和任务 ID 找原记录。超出最近 20 条时打开收藏的详情地址。页面下方部署记录读取失败时，也可用上述入口。详情记录该次下发，节点当前健康及最近观察在“运行总览”查看。

固定发行 [`controller-2263-zh.1`](https://github.com/wcyws/xui/releases/tag/controller-2263-zh.1)，源码 `6c237e34`，镜像 `xui-controller:2263-zh-6c237e34`。

在 Debian 12.15 amd64、Docker 20.10.24 实际从 GitHub 下载并安装固定包，核对运行镜像与页面资源。浏览器手动下发一次，HTTP 202 返回 `c055b5f3254b4e4a9855f3546955c346`。从受理卡和重开的部署页分别找回该 ID，收藏链接也能独立打开。同号终态为 `succeeded/applied`，读出 6 条原任务日志。找回期间新增下发为零。节点执行的既有覆盖见 [#2260 独立节点验收](https://github.com/wcyws/xui/issues/2260#issuecomment-7080179526)。

[产品 PR #2264](https://github.com/wcyws/xui/pull/2264) · [任务 #2263](https://github.com/wcyws/xui/issues/2263)

## 一键部署简体中文管理中心 #2260

在有 Docker 使用权限的 Linux amd64 宿主执行下方命令。在 curl 的密码提示中输入自己的 GitHub 仓库读取令牌（私有仓库 Contents 只读权限即可）。命令核对发布包 SHA256，安装器核对镜像 ID，并为新安装保留数据库目录和加密密钥。

~~~sh
sh -c 'set -eu; d=$(mktemp -d); trap '"'"'rm -rf "$d"'"'"' EXIT; cd "$d"; curl -fsSL --user x-access-token -H "Accept: application/octet-stream" https://api.github.com/repos/wcyws/xui/releases/assets/779201539 -o xui.tar.gz; echo "563f4ca31fcc8023a88b76e6285590a997ded950da23c00ebe7b1e74e15afbcf  xui.tar.gz" | sha256sum -c -; tar -xzf xui.tar.gz; ./install.sh'
~~~

宿主需要 Linux 容器模式的 Docker Engine、POSIX sh、curl、tar/gzip、sha256sum、openssl、flock、可写的 HOME 和空闲的本机 18032 端口。中心要能访问节点 SSH，首次初始化还需访问 GitHub 节点组件及固定 Xray 资产。浏览器打开 **http://127.0.0.1:18032/nodes**。远程 Docker 宿主可从自己电脑运行 `ssh -N -L 18032:127.0.0.1:18032 用户@Docker宿主`，再访问同一个入口。默认监听回环，中心没有内建登录。备份时同时保留安装目录下的 `data/` 和 `secrets/controller-key.b64`。安装器遇到已有其他版本的同名容器会要求核对原安装。

在“节点工作区”添加凭据和节点，测试 SSH。空节点在“初始化管理环境”选组件 **v0.1.6**、**Xray 26.7.28** 及节点内 API 地址。设置 A 和计量方式，在“Xray 配置”保存业务入站与草稿。要分配访问权限时，在“客户端”保存身份、节点入站绑定和额度 B。两张额度表单都从中心保存结果逐节点显示收到和执行的情况。

- 节点从未成功下发过业务配置时，按结果中的条件指引进入“部署应用”，选择该节点，点击“下发已保存配置”。在“最近受理的任务”点击“刷新”，或到“任务记录”打开同一任务 ID 核对应用结果与修订。
- 节点已成功下发但仍报来源核对失败时，先核对该节点最近的部署任务和运行版本，再查看本次执行与恢复报告。没有节点回执时，可到“节点工作区”选择相应节点并测试 SSH。

固定发行 [controller-2260-zh.1](https://github.com/wcyws/xui/releases/tag/controller-2260-zh.1)，源码 `17d6117c`，Docker 镜像 `xui-controller:2260-zh-17d6117c`。

在空 Docker 的 Debian 12.15 amd64 来宾实际下载、校验和安装本包。独立 Node 使用 v0.1.6 和 Xray 26.7.28，A、B 在首次下发前都返回中心和节点已保存、节点执行不可用。经页面链接进入部署后手动下发一次，同号任务 `119be4d01699c447d2c6fb4cb82475c3` 到达 `succeeded/applied`，六个阶段成功。节点实际监听本次保存的入站，独立确认的修订与任务一致。另实测无回执的 SSH 失败，以及成功应用后真实来源读失败，两处均显示对应检查动作。构造回执验证的分支和原 #2256 证据见[本次验收](../PM10/workers/first-policy-feedback.md#pm-独立验收)。

## 一键部署简体中文管理中心 #2256

在 Linux amd64 的 Docker 宿主终端粘贴下方命令。在 curl 的密码提示中输入自己的 GitHub 仓库读取令牌（本私有仓库 Contents 只读权限即可）。安装会核对发布包 SHA256 和镜像 ID，首次创建数据目录和随机加密密钥。重复执行同一版本沿用容器、数据库和密钥。

~~~sh
sh -c 'set -eu; d=$(mktemp -d); trap '"'"'rm -rf "$d"'"'"' EXIT; cd "$d"; curl -fsSL --user x-access-token -H "Accept: application/octet-stream" https://api.github.com/repos/wcyws/xui/releases/assets/778960923 -o xui.tar.gz; echo "1914471d848c4a075ec1eadc79c0531561c6dddbee232ee62fcaa3abf59b286f  xui.tar.gz" | sha256sum -c -; tar -xzf xui.tar.gz; ./install.sh'
~~~

宿主需要可运行 Linux 容器的 Docker Engine 和使用权限、POSIX sh、curl、tar/gzip、sha256sum、openssl、flock、可写的 HOME 和可用的本机 18032 端口。下载需能访问 GitHub API 与其发布资产。中心主动访问节点 SSH，初始化需要访问 GitHub 发布服务和 XTLS 的固定 Xray 资产。

浏览器打开 **http://127.0.0.1:18032/nodes**。若 Docker 在远程机器，先在自己电脑的终端执行 `ssh -N -L 18032:127.0.0.1:18032 用户@Docker宿主`，再打开相同入口。默认只监听回环，中心没有内建登录。安装目录为 `$HOME/.local/share/xui-controller`，备份时同时保留 `data/` 和 `secrets/controller-key.b64`。

从“节点工作区”创建自己的 SSH 凭据和节点，选择有节点安装权限的 SSH 身份。核对主机密钥指纹，完成 SSH 连接测试。空节点使用“初始化管理环境”，选择节点组件 **v0.1.6**、**Xray 26.7.28** 以及独立节点上的管理地址（例如 `127.0.0.1:10085`）。节点组件的 amd64/arm64 CLI、Agent 及校验清单可从[节点发布页](https://github.com/wcyws/xui/releases/tag/v0.1.6)取得。

首次下发前，设置节点额度 A 和计量方式，在 Xray 配置填写内核类型、版本及管理地址，添加自己的业务入站并保存草稿。在“客户端”创建身份、保存与该节点入站的绑定，显式填写客户端额度 B 和启用状态。额度单位为字节，按实际需要填写。“部署应用”选择节点，下发已保存配置。在“任务记录”打开本次任务，核对终态和运行版本。中心保存和下发是两个独立操作。

部分汇总列表保留原有提供方未接入的提示。当前可用的客户端导出从“客户端”选择身份、节点和已保存绑定后操作。向外提供网络访问时，部署者负责限制入口及配置身份验证、HTTPS 和路由。

固定发行 [controller-2256-zh.1](https://github.com/wcyws/xui/releases/tag/controller-2256-zh.1)，源码 `76002809`，Docker 镜像 `xui-controller:2256-zh-76002809`。

## 从发布包独立验收

Debian 12.15、Docker 20.10.24（overlay2）、Linux amd64。安装前镜像、容器、卷均为零，安装目录不存在；使用本页命令从私有发布实际下载，校验后加载。第二次执行保留同一容器和 0600 原密钥。浏览器通过 SSH 隧道访问回环端口。桌面 1440×960、窄屏 390×844 均逐项通过主导航打开 11 页，全部可见中文标题，页面无横向溢出。

| 用户操作 | 原始读回 |
| --- | --- |
| 创建凭据和独立节点，测试 SSH | DNS、连接、认证、命令四项均为 true |
| 初始化 Node | Task `e8a95c919f1d89248414c834e197af94`，`succeeded/completed`、`managed`。公开组件 v0.1.6，来源提交 `ccb31c88`、元数据 `f155ad28` |
| 设置业务配置 | 空草稿起初无业务入站、无日志补丁。显式保存 10 GiB 节点额度 A（收发之和）、VLESS/RAW 入站、客户端身份和启用的绑定、5 GiB 客户端额度 B。首次尚无已应用业务版本时两项策略单独同步各报 `traffic.policy_sync_failed`，中心已保存。完整下发的 `reconcile-limits` 与 `apply-policy` 均成功 |
| 下发和重开任务 | 受理与重开为同一 Task `da4f66bb4700d0ab9ca5665637de5596`，`succeeded/applied`，4086 bytes、SSH exit 0，六个阶段全部 succeeded |
| 浏览器与远端交叉核对 | 中心最近应用、节点回执及独立快照的修订均为 `b00d2a34a87912f3884ba9c0fa12706c`，快照 `confirmed=true`。远端 Xray 26.7.28（当时 PID 901）实际加载 `/etc/xui/core/config.json`。从只有管理入站、未指定日志等级，变为新增 `local-check`、监听 `127.0.0.1:23556`、`log.loglevel=info`。该监听选择仅供本机验证 |

旧预包 v0.1.3 的 Push `e713ceacb461ef8c6883421562858125` 仍是 `failed/unknown`。初次 A/B 保存的同步错误和旧预包结果均保留。公开互联网直连中心和外部客户端流量不在本次实测内。

[下载 24 张脱敏截图](https://github.com/wcyws/xui/releases/download/controller-2256-zh.1/xui-zh-ui-screens.zip)（私有仓库需登录）。其中 22 张对应桌面和窄屏的全站页面，其余两张是本次成功任务和保存后的配置。

## 早期独立 Docker 与 Linux 交付 #2032

原 #2032 交付可 save/load/run 的 `linux/amd64` 单 Controller 镜像。生产 SPA 和 API 在同一个新 Go executable 内，SQLite/凭据 key/TLS 外置，原共享 SSH 连接外部 Node。PM 已独立亲跑正常 LAN UI/API、真实 SSH/System/两次固定 apt、同 DB/key 新容器回读和继续控制、原 Task 不重放，以及 key/TLS 失败和直接 Linux 运行。完整证据见[唯一任务](workers/controller-docker-deployment.md#pm独立验收与收口)。

| 实际交付 | 固定身份 |
|---|---|
| 最终 build source/context | `b43c6f1542f43e36930ef8c0a0890c2323255708`，525项 tracked 源码；后续提交只有文档差异 |
| Image/tag | `xui-controller:2033-b43c6f15`；`sha256:a62ac9e4fd9b829739a2aed12c94c4f392c6ccd07093bd4f18027e77b28cfa15` |
| Docker save tar SHA256 | `c604d36a226c4334916f887ef1224d41cb166c9d7c013453c529274269323d1d` |
| 镜像内 executable SHA256 | `9f90e5cc4929da0f1095fbd0a332263a45e2721db5560e5e0c6c2d0ed3b966b3`；Go1.25.14/CGO0/linux-amd64 |

保存的实际镜像：`/work/xui/.local/pm00-controller-docker-2032/worker/m1-delivered-3dc1350e/artifacts/xui-controller-2033-b43c6f15.tar`。该材料根 `worker/m1-delivered-3dc1350e/` 下的 `source/source-b43c6f1542f43e36930ef8c0a0890c2323255708.tar` 和逐文件 manifest、完整 build log 对应源版本；`artifacts/image-final-inspected/xpanel-controller` 是镜像提取的直接运行原件。Image ID、save tar 的文件 SHA256 和 executable SHA256 各自标识不同对象；未发布 registry digest。源码 context 排除 `.git`，binary 无 VCS stamp，不据其推断来源。

## 构建、保存和加载

在本产品源码根目录执行，必须有可运行的 Docker Engine、构建时 npm/Go 依赖网络，以及 Dockerfile 固定的官方 Node/Go/Debian 基底访问。没有宿主 Go/Node/npm 的运行时依赖。实际已验证架构是 linux/amd64。

```sh
XUI_IMAGE=xui-controller:my-build
XUI_ARCHIVE=/absolute/output/xui-controller-my-build.tar
docker build --platform linux/amd64 -t "$XUI_IMAGE" .
docker image inspect "$XUI_IMAGE"
docker save --output "$XUI_ARCHIVE" "$XUI_IMAGE"
sha256sum "$XUI_ARCHIVE"
docker load --input "$XUI_ARCHIVE"
```

本题实际两次构建复用原 `web/build-production.sh`，固定官方 Node22.23.3/npm10.9.9/Go1.25.14/Debian12，fresh SPA/build；历史受限runtime的网络/安全参数仅保留在[原Task](workers/controller-docker-deployment.md)及[固定历史说明](https://github.com/wcyws/xui/blob/0e390dc9e2ea5d529d919fdbfead40383f452f22/docs/pm/PM00/CONTROLLER_DEPLOYMENT.md)，不作当前NAS操作指南。上面的普通命令使用Docker默认构建网络，实际执行须符合[最新资源授权](../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。新构建须另记实际 image/binary/save 身份，不假定依赖下载与构建输出永远逐字相同。不要将 key、DB、TLS 私钥或本机 .local 作为 build 输入；精确 context allowlist 排除这些文件及旧产物，生产 SPA 总是重新生成。

只加载已交原件时：

```sh
XUI_IMAGE=xui-controller:2033-b43c6f15
XUI_ARCHIVE=/work/xui/.local/pm00-controller-docker-2032/worker/m1-delivered-3dc1350e/artifacts/xui-controller-2033-b43c6f15.tar
sha256sum "$XUI_ARCHIVE"
docker load --input "$XUI_ARCHIVE"
docker image inspect --format '{{.Id}} {{.Os}}/{{.Architecture}}' "$XUI_IMAGE"
```

核对上表的归档 SHA256 和加载后的镜像 ID，再在获准的部署环境启动。项目 NAS 上的部署、对象保留与清理统一按[测试资源与宿主边界](../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)执行；实际宿主和 gateway 地址见[资源状态](../../core/STATUS.md#测试资源与保管)。

## 外置运行输入和 HTTP

在自己的部署目录准备数据与秘密（不是源码/build context）。SQLite 挂整个目录，保存运行中的 WAL/SHM；容器替换时继续使用同一 key 文件。应用只读取严格标准 padded Base64 的32 bytes，不创建或替换密钥。

```sh
XUI_DATA=/absolute/deployment/data
XUI_SECRETS=/absolute/deployment/secrets
mkdir -p "$XUI_DATA" "$XUI_SECRETS"
umask 077
openssl rand -base64 32 > "$XUI_SECRETS/controller-key.b64"
chmod 600 "$XUI_SECRETS/controller-key.b64"
```

上面的生成命令只用于首次新部署；已有数据库必须保留原 key。目录/文件须对运行 Controller 的 UID 可写/可读：历史rootless测试映射为宿主UID1000，这不是当前NAS默认UID或改宿主权限许可；按实际授权和映射准备自己test目录内文件，用户已有权限不改。

普通 Docker Engine 端口发布配置：

```sh
docker run -d --name xui-controller \
  -p 18032:80 \
  --mount type=bind,source="$XUI_DATA",target=/var/lib/xui \
  --mount type=bind,source="$XUI_SECRETS/controller-key.b64",target=/run/secrets/xui-controller-secret-key,readonly \
  -e XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 \
  "$XUI_IMAGE"
```

浏览器打开 `http://HOST_ADDRESS:18032/nodes`。HOST_ADDRESS 取部署宿主的真实可达LAN或公网地址；使用公网入口还需要部署者已经提供相应地址、路由和入站端口。容器须能主动连外部Node的SSH地址/端口，Node不需要回连中心。应用HTTP默认80启用、HTTPS默认443关闭，至少一个必须启用。启用的bind必须显式指定。

历史受限host通过test内独立socket运行；实际旧runtime参数取原Task/固定历史说明，不能照抄为当前NAS操作。普通 `-p` 列配置语义，原#2032未实测映射或公网。

## 显式 HTTPS / JSON

应用HTTPS不生成证书。准备部署者提供的匹配PEM证书/私钥，并只读挂整个TLS目录；本题LAN使用的自签SAN证书只是测试输入。浏览器或CLI须按该证书的真实签名/名称配置测试信任；正式部署使用部署者已提供的证书。

```sh
XUI_TLS=/absolute/deployment/tls
docker run -d --name xui-controller \
  -p 18032:80 -p 18432:443 \
  --mount type=bind,source="$XUI_DATA",target=/var/lib/xui \
  --mount type=bind,source="$XUI_SECRETS/controller-key.b64",target=/run/secrets/xui-controller-secret-key,readonly \
  --mount type=bind,source="$XUI_TLS",target=/run/xui-tls,readonly \
  -e XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 \
  -e XUI_CONTROLLER_HTTPS_ENABLED=true \
  -e XUI_CONTROLLER_HTTPS_BIND_ADDRESS=0.0.0.0 \
  -e XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE=/run/xui-tls/server.crt \
  -e XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE=/run/xui-tls/server.key \
  "$XUI_IMAGE"
```

改成仅HTTPS时明确 `XUI_CONTROLLER_HTTP_ENABLED=false` 并只发布HTTPS端口。配置也可由只读挂载 JSON 后追加 `-config /run/xui-config/controller.json`；全部字段/环境优先级取[原配置与启动合同](workers/controller-runnable-config-startup-contract-640.md)，present-invalid env不会回退。缺失/非法key、已启用HTTPS但缺失/不匹配pair会在DB/监听前失败，日志不包含key。环境 `XUI_CONTROLLER_SECRET_KEY` 是优先且唯一所选key来源，日常建议持久文件便于原样保留。

## 正常控制、停止和替换

在正常 Nodes 创建凭据与外部Node、显式 Test SSH并按实际host-key挑战确认；System明确选择该Node读取available kernels，点击“刷新 apt 索引”返回原Task，打开原Tasks查看真实日志/exit。202只说明接受，OS输出不说明Core ready。浏览器关闭不取消后台Task，unknown不自动重放。

```sh
docker stop --signal SIGTERM --timeout 10 xui-controller
docker inspect --format '{{.State.ExitCode}}' xui-controller
docker rm xui-controller
```

停止后再用同一整data目录、同一key和所需TLS/config执行原 run 命令，可从保存的同image load启动新容器。新浏览器回读同Node/凭据/Task ID及日志；新显式SSH/System/fixedapt证明原凭据仍可解密。原Task不会重放；真实被中断任务按原域分类回读，不从旧payload恢复执行授权。不同有效key会使已有密码的解密/认证失败；恢复原key，不修改原DB凭据。

## 正常页面备份与恢复

[#2133 Controller 恢复](../PM14/workers/controller-recovery.md)沿本部署合同运行：构建含此实现的正常 executable/镜像，目标保持自己的持久 DB 目录、原 SecretCodec key、listen/config 和所需 TLS PEM。上方 #2032 是历史镜像身份，新增能力须从当前源码正常构建。直接 Linux 与 Docker 的部署输入、固定官方代理检查客户端和系统 CA 依赖保持。

1. 打开「系统维护 → 中心备份与恢复」，点「下载中心备份包」。记下附件的 SHA-256（`sha256sum <文件名>`），单独妥善保管配对的 `data/controller-key.b64`。附件包含 `controller.db`、`config.json`、`manifest.json`。完整 SQLite 含身份、绑定、凭据密文、账本、水位、历史、周期、Task/log 和 migration identities，按敏感文件保管。密钥和 TLS PEM 由目标部署另行提供。
2. 若使用独立目标，先保全目标原数据、配钥及部署配置，使用与源兼容的程序。对一个**新建的空项目数据目录**，启动前将源中心的原钥放到目标项目 `./data/controller-key.b64`，目录权限 0700、配钥 0600，保证容器进程可读写自己的数据。目标沿用自己的监听和 TLS 配置。同库或同节点贡献身份只由一个中心活动写入；先停止源中心，再启动目标。
3. 在目标同一页面点「选择原中心备份包」，选回刚才核过摘要的附件，点「预检备份包」。对照文件名、字节数、包时间、来源版本和**包内数据库** SHA-256，展开来源与目标部署配置。预检检查 SQLite 完整性、支持的 schema/migration identities 及全部 SSH/CF 密文，页面显示实际通过的行数。预检期间当前中心库和 Task 保持原状。
4. 点「核对恢复影响」。所示时间点的中心身份、绑定、启停、额度及周期将生效，备份后的中心编辑和手动 B 清零会丢失，资格可能放宽或收紧。节点运行配置、本地 A/到期、累计计数及 ACME 状态保留。核对并接受这些影响后，点一次「确认恢复中心」，记下返回的完整 Task ID。切换期间连接可能中断，随后在 System 点「回读原恢复任务」或在 Tasks 打开同一 ID；关闭页面不取消已受理的恢复。
5. 分别核对 `database_installed`、每个 Node 的补账结果和每个成员/节点的资格同步回执。在新浏览器会话回看原节点、客户端的启用绑定及该节点的配置草稿。一次实测的独立空中心恢复后原数据可见，原 Task 的节点补账仍为 `unknown`，成员资格在 `eligibility` 失败。该节点 SSH 可达，原本没有管理库。[固定成品的恢复实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7266977210)

在另一份已有受管 Xray 节点的工作库中，启动中心前将三个登记的实际端点隔离。浏览器经 SSH 转发到来宾 Unix 套接字，再连中心回环端口。中心只有一条通向 `332c3564` 受管副本 `172.30.218.8:22` 的直连网段。登记 `177704a4` 的 `172.30.218.5:2222` 和 `712035df` 的 `10.1.2.5:22` 均无路由。对 40,635 B 的同一附件完成预检和一次确认后，原任务 `6373ad001de61cd9e31a930dc34fdd51` 显示中心库已安装，整体为 `failed/partial`。

打开该任务的逐节点回执。受管副本的贡献显示 `complete`，有本次接收时间，`Updates=[]`。在「客户端」核成员原账和贡献水位：这次节点累计、中心终身和周期账、水位均为上行 18,238 B、下行 24,806 B，原来的三条贡献历史保留，新增为零。另两条登记均为 `unknown`、贡献为空。受管节点对启用成员的 1 GiB 策略返回 `saved=true`、`applicable`、`execution=complete`，执行修订为 `e442b1bf`。在新会话复核启用绑定、v3 草稿和运行总览中的 Xray 26.11.9。节点进程与修订已单独核过，运行确认窗的原结果为 `window_invalid`。两台原来宾和两项试用均已还场。[三登记恢复、逐项回执和取版命令](https://github.com/wcyws/xui/issues/2318#issuecomment-7267206857)

若用较早的中心备份配较新的同一节点，可以在原恢复任务的逐节点 `Updates` 核对本次实际补入的字节，再到「客户端」选择原成员，对照周期、历史累计、该节点水位以及源记录和中心接收时间。本次从上述同一 40,635 B 附件恢复，目标节点已有后续用量。原任务 `b0481a1f75e472330b13c8c30821aa82` 安装了中心库并补入上传 7,339 B、下载 11,379 B。原三条历史保留，恢复后周期、历史和该节点水位均为 25,577／36,185 B。该行源时间为 03:29:50.163025416 UTC，入账时间为 03:46:26.017781133 UTC。

同一任务随后将备份时点的成员资格同步到唯一绑定节点，显示已保存、可执行、执行完成。中心草稿 v3、最近应用 `e442b1bf`，节点继续运行 `21a9a186`。另两条登记无路由，整项显示「失败／部分完成」。管理员可在「任务记录」用受理时的完整 ID 重开，看到相同回执和空日志。[较旧中心配较新节点的实测和取版命令](https://github.com/wcyws/xui/issues/2318#issuecomment-7268226357)

恢复排空旧 HTTP/SSE、Task、poll/B/proxy 与 SSH，保切换前一致原副本，关旧 DB 后保旧 main/WAL/SHM并安装、按目标配置重开及重建全部依赖。新库安装/重开失败保原件并报告；原服务同样无法重开时退出非0，在目标 DB 相邻 `controller-recovery-*` 内留 `restore-result.json` 及 cause。新服务 listener 失败会将同一 Task 改为 failed/unknown；正常重新启动可回读原记录。`retained_copy` 给出相对目标 DB 目录的原副本位置。

新库先从全部 Node 拉当前累计补账，然后检查周期并按恢复策略同步资格。重复贡献的增量为零，离线或执行失败按实际回执显示 partial/unknown。只支持当前兼容状态包；DD/Node restore 和全部历史 migration 恢复不在本能力内。独立亲验和实际命令/限制以原任务为准。

### 预检和恢复同一节点的自治备份

打开「系统维护」，在「选择节点」选中原节点，核对「节点备份与恢复」显示的节点 ID 和 SSH 端点。点「选择原节点备份包」，选回这个节点原先下载的自治包，再点「预检节点备份包」。核对页面列出的目标 ID、包时间、内核、修订、完整 SHA-256 和成员数。展开「包成员、文件、来源和目标准备信息」可以查看详情。只核兼容性时，点「取消节点恢复」退出结果页。预检期间中心和节点都会暂存文件，中心须能用已保存的认证和主机信任连接原节点。

本版选回 40,373,242 B 的原自治包，SHA-256 为 `e857a6337f353582d00bdedb01b7ec2aef9c43533dbb9305011f871dd848489f`。包时间为 2026-11-29 11:43:53 UTC，包内 Xray 修订为 `21a9a186`。在两个隔离网络空间中，中心只能连接原 Node `332c3564` 的工作副本。该节点收到同一摘要的文件并执行预检，HTTP 200，核过 1 个启用绑定的成员。临时文件已清理。取消前后，节点持续运行 `e442b1bf`，原 Task、绑定和成员累计上行 18,238 B、下行 24,806 B 均保持。该次操作结束于取消。[原文件、远端预检和取消记录](https://github.com/wcyws/xui/issues/2318#issuecomment-7267382530)

要执行恢复，先核清工作目标及可还场的原件，确保同一贡献身份只有这个活动实例。同机恢复会停止当前运行。点「核对节点恢复影响」，核对目标、切点后的用量缺口、当前可读的 A 规则与周期，以及中心保留的身份、绑定和 B 账本。条件满足后勾选「已核对目标准备，并停用将被替代的旧实例」，点一次「确认恢复节点」。记下返回的完整 Task ID，点「回读原节点恢复任务」和「只读核对此次节点恢复」。连接中断时从 Tasks 打开同一 ID 查看事件和实际状态。

固定程序在同机可读的工作副本上恢复该包，原 Task `7e79e96ceedacf5749003215ff4b9082` 成功。实际回执显示旧 Agent、handler、owner、数据库均已退出或排空，已安装节点库及恢复关联。四类累计保全，节点运行包内修订 `21a9a186`，中心最近应用仍为 `e442b1bf`。当时 A 为 3 GiB、成员 B 为 1 GiB，首次配置允许该成员。节点回环上的同修订客户端在恢复后成功收发，简中「客户端」页读回成员周期、历史及该节点水位从 18,238／24,806 B 增至 25,577／36,185 B。原来的三条贡献保留。运行观察仍显示 `window_invalid`。[原 Task、采集切点、实际资格和新增量](https://github.com/wcyws/xui/issues/2318#issuecomment-7267952124)

### 手动整盘重装

需要替换操作系统时，先确认来宾确实从目标整盘引导，已在机外取得可还原的关机基线，并从来宾实测安装器的定位请求和 Debian HTTPS 可达。在「系统维护 → 重装节点系统」选择已保存的 Node，核对 Debian、整盘、本机 API 和 Xray 26.11.9 对应的节点发行 `v0.1.7-pm07.3`。点「核对重装影响」，核 SSH 主机钥、早期备份、最终冻结包和恢复影响。可以先取消；决定清空目标盘后再明确确认一次，记下完整 Task ID，用「回看原 DD 任务」核各阶段和最终包摘要。[同节点自治备份的预检与恢复](#预检和恢复同一节点的自治备份)

固定 v3 已在一块 10 GiB 启动盘上完成 Debian 12 重装。新持久根上已清除旧系统工作目录和旧 Xray 程序。安装器与最终系统的主机钥各有变化，等最终系统启动后，先从机外核对主机钥，再到「节点」核对并确认、重新测试 SSH；回「系统维护」显式继续原 DD。根 Task `a55ced46` 和续 Task `fb7cab02` 使用同一安装 ID。续任务完成六个阶段，同一 Node 恢复最终冻结包的 9 项 XUI 文件和原业务修订。实测客户端上传 7,168 B、下载 13,312 B，节点与中心均记入成员用量。首次现场因来宾 DNS 故障停在准备阶段的记录另存。[新系统、恢复、限制、流量与还场](https://github.com/wcyws/xui/issues/2330#issuecomment-7306582146) · [首次 DNS 失败](https://github.com/wcyws/xui/issues/2330#issuecomment-7305175876) · [早先的清单失败与旧版实证](https://github.com/wcyws/xui/issues/2318#issuecomment-7285580732)

### 恢复后重新下载和核对节点包

重新打开中心后，在「任务记录」按恢复时返回的完整 ID 核对目标、状态和日志。到「系统维护」选中同一节点，点「下载节点备份包」并单独保管下载文件。在同一面板选回该文件并预检，核对节点、包时间、修订、摘要和成员数。点「取消节点恢复」会关闭结果和确认入口，所选文件仍留在页面。

本次原恢复任务和两条日志可从新浏览器回看。恢复后新包为 40,373,658 B，摘要以 `a7c6d411` 开头。包内保有已装的 `21a9a186`、原恢复关联和全部四类累计，成员上传／下载为 25,577／36,185 B。备份短暂停止并重启了 Xray。该文件预检核对了 1 个成员，取消后中心保留 v3 草稿、最近应用 `e442b1bf`、原 9 个任务、27 条日志及四条贡献。[原任务、实际切点与新包核对](https://github.com/wcyws/xui/issues/2318#issuecomment-7268087280)

## Linux executable

已交镜像提取 binary 在 Linux `10.1.2.4:18036` 实际 SPA/API200、SIGTERM exit0。可使用上表保存原件，或在有权限的 Docker Engine 上从同镜像复制（只创建而不启动）：

```sh
XUI_BINARY=/absolute/output/xpanel-controller-b43c6f15
docker create --name xui-controller-extract "$XUI_IMAGE"
docker cp xui-controller-extract:/usr/local/bin/xpanel-controller "$XUI_BINARY"
docker rm xui-controller-extract
chmod 755 "$XUI_BINARY"
sha256sum "$XUI_BINARY"
XUI_CONTROLLER_DB_PATH="$XUI_DATA/controller.db" \
XUI_CONTROLLER_SECRET_KEY_FILE="$XUI_SECRETS/controller-key.b64" \
XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 \
XUI_CONTROLLER_HTTP_PORT=18032 \
  "$XUI_BINARY"
```

不要在同时使用该 SQLite 目录的旧 Controller 尚未停止时启动第二份。需要 HTTPS/JSON 时使用同一原环境合同和 `-config`，直接运行的文件路径取实际宿主路径。当前完整Linux发行用 `bash tools/release/controller/build-artifacts.sh /absolute/output`：产物为 `usr/local/bin/xpanel-controller`、`usr/local/lib/xui/xray`、`INSTALL.txt` 与 `SHA256SUMS`。按原路径安装两个0755文件及系统CA包；固定官方Xray26.7.28用于逐入口检查，构建时校验下载SHA256，运行不下载。仅编译Controller仍可用 `CGO_ENABLED=0 bash web/build-production.sh`，但不能以单binary宣称客户端依赖已交付。当前Dockerfile已打包同版本客户端；上表#2032历史镜像不包含此新增能力。客户端缺失只使代理检查unavailable，不阻断HTTP/SPA。SPA内嵌，不需运行时dist或Node/npm。SIGTERM 走原 Controller/Dispatcher/共享SSH/DB 生命周期，旧 baseline Linux 原件另存，不替代本次镜像证明。

## 本题实际验收和资源限制

实际 LAN UI 是 `http://10.1.2.3:18032/nodes`，HTTPS 是 `https://10.1.2.3:18432/nodes`；目标 `10.1.2.22/root:22` 是外部 Node，原密码只取受限 profile。正常网页创建独立凭据/Node、fresh SSH 四项 true、System 读取真实 available kernels；两次用户显式固定 apt 各返回原202/queued Task，最终均 succeeded/completed/exit0/raw0、各11条日志，SQL=HTTP=SSE=DOM。整目录DB和原key不变，新container/newbrowser回读零POST、原Task/log全字段不变，随后显式新SSH/System/apt成功。错误有效key导致真实500解密失败，恢复原key新容器继续控制；缺/非法key和TLS缺/错pair均在DB/监听前拒绝。所有Controller正常SIGTERM exit0。

历史#2032使用test内独立Docker29.8.2/RootlessKit2.3.5及host-network/AppArmor-unconfined测试runtime，准确命令、当时权限/证明限制保留在[原Task](workers/controller-docker-deployment.md)和[固定历史说明](https://github.com/wcyws/xui/blob/0e390dc9e2ea5d529d919fdbfead40383f452f22/docs/pm/PM00/CONTROLLER_DEPLOYMENT.md)。这些旧配置不作当前NAS可重放步骤；当前现场权限统一取[USER_REQUIREMENTS](../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。

当前Dockerfile的ENTRYPOINT直接运行xpanel-controller，不需systemd、privileged、宿主Docker socket或宿主系统管理权；Dockerfile未声明USER，默认容器root，现有证明不冒非root/最小权限实跑。未来部署按实际必要权限配置，不因此修改产品Dockerfile或另造验证专项。保留复现所需的本地 DB、密钥、原始输入及证据。

原Network证据只证明上述LAN，普通-p映射和公网未实测；测试SAN证书显式信任已验证，不证明生产证书或public客户端信任。公网部署仍须真实可达地址/路由/入站端口、外部SSH出站及正确证书。多架构、公开registry、完整Core/其它业务和旧reboot矩阵不属于原交付；本次只纠正现场权限与历史步骤路由，不扩大部署能力。
