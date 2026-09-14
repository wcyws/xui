# C02-F73 HandleGetCredential

bodyless GET /api/v1/credentials/{id} 只读 r.PathValue("id")，不读 body/query、不 fallback。NewHandler 注入 CredentialReader.GetCredential(ctx,id)，HandleGetCredential 返回 error，ServeHTTP 提供标准 http.Handler 适配。

exact context/ID 传给 reader 一次，success/error 用 WriteAPIResultContext；success 的[现行 API 目标](../../../catalog/API_COMMANDS.md#http)为 `id/name/type/updated_at`。当前仍只有 `name/type/updated_at`，缺少 `id`，见 [C04-F05 实现差距](c04-f05-mask-credential-87.md)。reader error identity 和 writer error 均保留，双失败 errors.Join。该 adapter 无 DB、transaction、write/cache 或 route lifecycle。

验证来源：GREEN `f9f8a18`，helper consolidation `7ce0ae7`。真实 persistence→C04-F08→handler→common serializer 证明旧三字段 exact data 和无 secret；panic-on-read body 证明不读 GET body，query 作为干扰，mapping/cause/replay tests 通过。focused/race/vet 和当次全量测试通过；不证明含 `id` 的目标已完成。

交付来源：[PR #93](https://github.com/wcyws/xui/pull/93)。
