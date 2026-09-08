# 2026-09-08 Node 修改合同用户裁决

## 选择语境

Supervisor 说明 `C03-F02 UpdateNode(nodeID, patch)` 尚缺两项用户可见行为：空 patch 如何处理，以及 Node 已
保存但旧 pooled SSH connection 清理失败时如何返回。用户先选择空 patch 返回错误，并追问保存 Node 与关闭
SSH 的关联。Supervisor 进一步说明：Controller 会按 Node 缓存 SSH connection，只有 Host、SSHPort 或
CredentialID 变化时才需移除旧连接，以便下次按新资料重连；Alias-only 不需要关闭。现有 provider 会先从
cache 移除旧连接再尝试底层 close，因此 close 失败也不会继续复用旧连接。Supervisor 据此建议保存仍返回
成功、close 失败只记录 warning。

## 用户原始表达

> A,  但是第二点什么意思? 节点保存为什么要关闭SSH? 有什么关联?

在收到上述关联说明与建议后，用户回复：

> 可以

## current 归一化

归一化产品合同见 [`../core/PRODUCT.md`](../core/PRODUCT.md#node-修改合同)。
