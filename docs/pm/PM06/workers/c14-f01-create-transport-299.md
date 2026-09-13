# C14-F01 CreateTransport

`CreateTransport(kind Kind) (Config, error)`返回package-owned typed settings；canonical kind为raw、xhttp、ws、grpc、hysteria。Config.Kind与唯一非nil settings arm相符，未知/空kind返回零Config与package-local error。

默认值：raw/WS/gRPC为空settings；XHTTP mode=auto；Hysteria version=2、udpIdleTimeout=60。纯内存构造，无日志、持久化或外部副作用。

Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/transport_internet.go`和`transport_method.go`确认canonical/default；后续renderer负责tcp/splithttp/websocket等wire映射，不能将构造器视为已完成渲染。

实现路径：`internal/xraymodel/transport`。PR #300记录表驱动五类/唯一arm/default与external consumer测试，`go test -count=1 ./internal/xraymodel/transport`通过。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
