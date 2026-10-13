# Controller Docker 与 Linux 运行说明

本题交付 linux/amd64 单 Controller 镜像，生产 SPA 和 API 在同一个新 Go executable 内，节点服务仍运行于外部 Node。实际 source commit、image ID、归档 SHA256、binary SHA256、版本标签和验收结果待 #2033 返回并由 PM 亲验后写入；目前只有 runtime 与原生产构建前提已通过。

## 构建、保存和加载

在本产品源码根目录执行，必须有可运行的 Docker Engine、构建时 npm/Go 依赖网络，以及 Dockerfile 固定的官方 Node/Go/Debian 基底访问。没有宿主 Go/Node/npm 的运行时依赖。实际已验证架构是 linux/amd64。

```sh
XUI_IMAGE=xui-controller:2032-VERSION
XUI_ARCHIVE=/absolute/output/xui-controller-2032-VERSION.tar
docker build --platform linux/amd64 -t "$XUI_IMAGE" .
docker image inspect "$XUI_IMAGE"
docker save --output "$XUI_ARCHIVE" "$XUI_IMAGE"
sha256sum "$XUI_ARCHIVE"
docker load --input "$XUI_ARCHIVE"
```

发布包将把 VERSION 与具体归档路径替换为实际值；来源与二进制/镜像身份分别记录。本题受限测试宿主的 build 显式使用 `--network host`；上面的普通命令使用 Docker 默认构建网络。不要将 key、DB、TLS 私钥或本机 .local 作为 build 输入；本 Docker context 只包含构建需要的 tracked 源码，生产 SPA 总是重新生成。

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

本题受限host的实际测试命令将另列：只通过 `/volume2/docker/test/xui-controller-2032/docker-test` 的独立socket执行，`--network host` 加显式HTTP18032/HTTPS18432，所有输入/data/cache/log/产物在test根内，绝不写默认 `/volume1/@docker`。这不是普通部署的安装要求；普通 `-p` 只列配置语义，当前test未实测映射或公网。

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
docker stop --time 10 xui-controller
docker inspect --format '{{.State.ExitCode}}' xui-controller
docker rm xui-controller
```

停止后再用同一整data目录、同一key和所需TLS/config执行原 run 命令，可从保存的同image load启动新容器。新浏览器回读同Node/凭据/Task ID及日志；新显式SSH/System/fixedapt证明原凭据仍可解密。原Task不会重放；真实被中断任务按原域分类回读，不从旧payload恢复执行授权。不同有效key会使已有密码的解密/认证失败；恢复原key，不修改原DB凭据。

## Linux executable

保留镜像提取的新binary，并注明hash/Go build info和源版本。在目标Linux上准备同DB目录/key/TLS配置，用原 `XUI_CONTROLLER_*` 环境与 `-config` 直接运行。源码构建仍为 `CGO_ENABLED=0 bash web/build-production.sh`，产物 `web/xpanel-controller`；SPA内嵌、不需运行时dist或Node/npm。`SIGTERM` 走原Controller停止/Dispatcher/共享SSH/DB生命周期。本段实际新binary亲验在最终包填入；旧baseline Linux LAN smoke只保其原证明范围。

## 本题实际验收和资源限制

待PM独立填：实际镜像/build/archive/load/start身份，host LAN HTTP+HTTPS与正常UI/API，原共享SSH外部Node、真实fixedapt Task/log，原DB-key新container/newbrowser回读/继续control及旧Task零重放，必要输入失败与SIGTERMexit。网络只证明已记录LAN入口，不声称公网实测。host只能写test、Node任意用途授权不同，无新VM/host平台配置。未覆盖多架构、registry公开发布或其它业务能力。
