# Controller Docker 与 Linux 运行说明

本题交付可 save/load/run 的 `linux/amd64` 单 Controller 镜像。生产 SPA 和 API 在同一个新 Go executable 内，SQLite/凭据 key/TLS 外置，原共享 SSH 连接外部 Node。PM 已独立亲跑正常 LAN UI/API、真实 SSH/System/两次固定 apt、同 DB/key 新容器回读和继续控制、原 Task 不重放，以及 key/TLS 失败和直接 Linux 运行。完整证据见[唯一任务](workers/controller-docker-deployment.md#pm独立验收与收口)。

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

本题实际两次构建复用原 `web/build-production.sh`，固定官方 Node22.23.3/npm10.9.9/Go1.25.14/Debian12，fresh SPA/build；受限测试宿主显式使用 `--network host --security-opt apparmor=unconfined`，上面的普通命令使用 Docker 默认构建网络。新构建须另记实际 image/binary/save 身份，不假定依赖下载与构建输出永远逐字相同。不要将 key、DB、TLS 私钥或本机 .local 作为 build 输入；精确 context allowlist 排除这些文件及旧产物，生产 SPA 总是重新生成。

只加载已交原件时：

```sh
XUI_IMAGE=xui-controller:2033-b43c6f15
XUI_ARCHIVE=/work/xui/.local/pm00-controller-docker-2032/worker/m1-delivered-3dc1350e/artifacts/xui-controller-2033-b43c6f15.tar
sha256sum "$XUI_ARCHIVE"
docker load --input "$XUI_ARCHIVE"
docker image inspect --format '{{.Id}} {{.Os}}/{{.Architecture}}' "$XUI_IMAGE"
```

核上表 save SHA256 和加载的 image ID 后启动。上面所有普通 Docker 命令只用于部署者有相应 daemon 写入权限的环境；用户本题 `10.1.2.3` 默认 daemon 严禁执行这些写操作。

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

上面的生成命令只用于首次新部署；已有数据库必须保留原 key。目录/文件须对运行 Controller 的 UID 可写/可读：本题 rootless daemon 映射到宿主UID1000，权限调整也只在获准 test 目录内执行。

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

本题受限host只通过 test 内独立 socket；实际 host-network 命令见末节。普通 `-p` 列配置语义，本题未实测映射或公网。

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

在 System 的独立 Controller 区下载原 `.tar.gz`，不需要先选择 Node。包恰含 `controller.db`、`config.json`、`manifest.json`；完整 SQLite 包括身份/Binding/密文、账本水位/历史/周期、Task/log 和 migration identities。安全 effective config 与构建版本/依赖是来源说明，整包仍含敏感数据；不包含 SecretCodec key 或 TLS PEM 内容。

先选择原包并预检，服务端实际检查 integrity、当前支持 schema/migration identities 和全部 SSH/CF 密文解密，预检不改当前 DB 或创建 Task。核对包时间、来源与目标配置及恢复影响后明确确认；服务端重新验同一原文件，202 仅为接受，沿原 Task ID 手动回读或打开 Tasks。短时切换断连不自动重发，关闭页面不取消已接受恢复。

恢复排空旧 HTTP/SSE、Task、poll/B/proxy 与 SSH，保切换前一致原副本，关旧 DB 后保旧 main/WAL/SHM并安装、按目标配置重开及重建全部依赖。新库安装/重开失败保原件并报告；原服务同样无法重开时退出非0，在目标 DB 相邻 `controller-recovery-*` 内留 `restore-result.json` 及 cause。新服务 listener 失败会将同一 Task 改为 failed/unknown；正常重新启动可回读原记录。`retained_copy` 给出相对目标 DB 目录的原副本位置。

备份中的中心身份/Binding/enabled/额度/周期重新成为权威，后续中心编辑与手动 B 清零丢失，备份后禁用者可能重新允许。先对全部 Node 纯补账，再运行原周期检查及 F12；重复贡献为零，离线/同步失败如实 partial/unknown。Node 当前运行配置、累计/source/A/到期及 ACME 保持，无隐式 Push/重置/重装。只支持当前兼容状态包；DD/Node restore 和全部历史 migration 恢复不在本能力内。独立亲验和实际命令/限制以原任务为准。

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

仅此宿主允许 `/volume2/docker/test/` 文件写入，默认 Docker29.6.2 `/volume1/@docker` 和四个既有服务只读；与 Node 任意用途授权分开。PM 在 test 内建立独立 Docker29.8.2/RootlessKit2.3.5 runtime，所有data/exec/socket/PID/log/CLI/cache/temp也在test；没有安装宿主包、改宿主网络/权限/服务或新增VM。本题实际 run（仅在这份独立 daemon 已按原材料启动后使用）：

```sh
XUI_TEST_ROOT=/volume2/docker/test/xui-controller-2032
sudo "$XUI_TEST_ROOT/docker-test" load --input "$XUI_TEST_ROOT/worker/artifacts-b43c6f15/xui-controller-2033-b43c6f15.tar"
sudo "$XUI_TEST_ROOT/docker-test" run -d --name pm-2032-controller \
  --network host --security-opt apparmor=unconfined \
  --mount type=bind,source="$XUI_TEST_ROOT/pm-acceptance/data-v1",target=/var/lib/xui \
  --mount type=bind,source="$XUI_TEST_ROOT/pm-acceptance/input-v1/codec-key.b64",target=/run/secrets/xui-controller-secret-key,readonly \
  --mount type=bind,source="$XUI_TEST_ROOT/pm-acceptance/input-v1",target=/run/xui-tls,readonly \
  -e XUI_CONTROLLER_HTTP_BIND_ADDRESS=0.0.0.0 -e XUI_CONTROLLER_HTTP_PORT=18032 \
  -e XUI_CONTROLLER_HTTPS_ENABLED=true \
  -e XUI_CONTROLLER_HTTPS_BIND_ADDRESS=0.0.0.0 -e XUI_CONTROLLER_HTTPS_PORT=18432 \
  -e XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE=/run/xui-tls/cert.pem \
  -e XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE=/run/xui-tls/key.pem \
  xui-controller:2033-b43c6f15
sudo "$XUI_TEST_ROOT/docker-test" stop --signal SIGTERM --timeout 10 pm-2032-controller
sudo "$XUI_TEST_ROOT/docker-test" rm pm-2032-controller
```

本题 host-network/AppArmor unconfined 是受限 runtime 的测试配置；普通产品运行无需 privileged、Docker socket 或 Node 同容器。验收结束保原镜像/DB/key/材料，测试容器停止移除，独立 daemon 的最终停止状态与目录 owner 取 #2032 终包；未运行 daemon 时以上命令不会工作，不调用默认daemon代替。Network只证明上述LAN，普通-p映射和公网未实测；测试SAN证书显式信任已验证，不证明生产证书或public客户端信任。公网部署须由部署者提供真实可达地址/路由/入站端口、外部SSH出站及正确证书；没有本环境公网证明。多架构、公开registry、完整Core/其它业务和旧reboot矩阵不属于此次交付。
