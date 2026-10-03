# C05-F03 CloseConnection

输入：exact non-empty/untrimmed Node ID；输出error。ConnectionManager在并发保护内递增该Node generation（无cache也执行），摘除对应cached `*SSHConnection`及snapshot，释放保护后调用幂等Close。

missing/repeated/concurrent Close成功；同一连接最多一次底层Close，相邻Node不受影响。Close失败保留cause，连接仍保持evicted，不回池。

实现路径：`internal/controller/sshtransport/manager.go`。Node PATCH、显式SSH test、同源确认提交后共用此入口；pool publish校验generation，拒绝旧in-flight发布。已借出的远端命令可能失败/unknown，不撤销或重放。完整健康探测、同ID credential事件映射仍不在本题；不能据本接口声明这些全链完成。

必要证明：focused tests证明exact target、邻节点隔离、重复/并发、cause与permanent eviction。交付PR #294，merge `8979f8e0952d31efb235650496152ed2114d66f2`记录 `go test -count=1 ./internal/controller/sshtransport`通过。

上述验证属于原交付版本；#1817真实late-dial/旧cache与race证据见 [PM02任务](../../PM02/workers/node-onboarding.md)。当前分工和产品语义见 [PM README](../README.md)。
