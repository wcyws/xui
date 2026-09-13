PM06 / Function C17-F02 / tracking #298.

Extend CompileInbounds directly to consume typed inbound inputs and explicit persisted ClientStatIdentity values and return CompiledInbounds (JSON, deduplicated ClientIdentities, exact InboundBindings) from one compilation. Join ClientIR.ID to original stable identity; preserve display labels, credentials and input values. Missing required identity/tag or contradictory mapping fails with zero output. VLESS case-fold ambiguity is only rejected within one actual inbound.

Owner/integrator: formal PM06 01a09950-0a1d-7af0-a913-de33177dcd8a; Supervisor 01a09948-5140-7d81-b776-dc265f309646. Fresh baseline 787b36092c537a966290e8b97aa7bbbeef15d064. One formal Worker will be recorded on dispatch; one product branch codex/pm06-c17-f02-stable-identities.

Allowed code: internal/xraymodel/compiler/{inbounds.go,inbounds_test.go,inbounds_identity_test.go,inbounds_identity_integration_test.go}. Allowed docs: docs/pm/PM06/README.md; docs/pm/PM06/workers/c17-f02-stable-identities.md; C17-F02 only in docs/catalog/{FUNCTION_CONTRACTS.md,active_function_ownership.csv}; stable identity mapping only in docs/core/CONFIG_FIELDS.md. PM owns canonical integration; Worker owns code and task evidence.

Acceptance: real PM04 repository/view → typed inbound → actual compiler JSON; two inbound shared identity, label independence, immutable input, conflict/zero-output cases, VLESS/HY2 official Xray 26.7.28 config validation. Load actual compiler output into temporary official Core; returned CoreEmail/tags drive N06-F06 → N04-F08; selected target new authentication fails while control user/unselected inbound remain usable. PM independently reruns and reviews.

Reference decision: https://github.com/wcyws/xui/issues/715#issuecomment-5651474691 . Calls remain existing renderers, no managed parallel API, DB/SSH side effects or new production caller.

Excluded: complete C17-F01, eligibility, N06-F05, Agent, Bundle, Apply, schema/migration changes, business deletion, HY2 enforcement and existing-connection termination claims. No workaround/debt authorized; downstream composition remains outside this bounded Function.

## Worker route and frozen interface

Start only via docs/README.md → user/USER_REQUIREMENTS.md → user/USER_DIALOGUE.md topics → archive/README.md → this task (Worker route). Then read relevant PRODUCT/DELIVERY/GITHUB and C17-F02/C17-F01/direct dependency contracts. Do not load historical tasks except the specified Reviewer comment and relevant existing integration-test evidence.

Implement `CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error)`. Compiler-local input has ClientID/XrayUserStatIdentity; output JSON remains []map[string]any; ClientIdentities has ClientID/CoreEmail; InboundBindings has InboundID/Tag/Protocol/ClientIDs. Protocol uses actual rendered Core protocol (`vless`, `hysteria`). Preserve order; deduplicate client statistics mapping. Same exact identity cannot map to distinct compiled clients; same client cannot resolve to two identity values. Same value repeated in the input identity table may deduplicate. Require tags for compiled inbound targets. Case-fold only for same-inbound VLESS clients. Keep original identity spelling; no defaults, fallback or invented prefix. Copy client slices before assigning their renderer email.

Worker may modify only the four allowed compiler paths and this task file. PM alone updates README and canonical docs. Work solely in your assigned clean worktree, fetch and detach at the PM task bootstrap commit; do not create a second branch/PR. Commit implementation and return SHA to PM; PM integrates into the single product branch. Do not merge.

Stage evidence here: actual source Reference commit/files/adopted/rejected semantics, command/results, real lifecycle facts. Preserve useful evidence, remove stale task instructions when closing, hand off cross-owner current/index/history gaps to PM → Supervisor; no unauthorized archive/index edits. No historical worktree cleanup. Token/credits failure waits for same-user recovery without replacement.
