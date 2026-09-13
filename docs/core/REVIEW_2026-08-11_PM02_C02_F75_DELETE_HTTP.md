# PM02 C02-F75 delete credential HTTP contract review (2026-08-11)

## Frozen minimal handler contract

The narrow service seam is compatible with merged C04-F03:

```go
type CredentialDeleter interface {
	DeleteCredential(context.Context, string) (credentials.DeleteReport, error)
}
```

1. Canonical request is bodyless. Read no body and call no decoder. Read the ID exactly once from `r.PathValue("id")`; do not trim, normalize, read query, accept a body ID, or add fallback extraction.
2. Retain exact `r.Context()` and pass it with the exact path ID to C04-F03 exactly once on the valid dependency path. C04-F03 owns context/ID validation, repository delegation, deletion semantics and `DeleteReport{ID}`.
3. A nil/non-usable response writer or nil request follows the existing credential-handler preamble and must not panic. A nil/typed-nil deleter is the only adapter-owned dependency failure: use event `API_CREDENTIAL_DELETE`, operation `httpapi.credentials.HandleDeleteCredential`, phase `dependencies`, and safe `credential_id` context.
4. On service success, write the exact returned `DeleteReport` once through `common.WriteAPIResultContext(w,ctx,result.Ok(report))` and return its writer error, if any.
5. On dependency or service failure, write exactly one typed `result.Err[DeleteReport]` through the same serializer. Return the original primary cause when writing succeeds; when both primary and writer fail, preserve both through the existing package `joinErrors` behavior.
6. Do not access a repository, DB, transaction, SQLite error, node reference or driver code. Do not reclassify errors or duplicate the merged C04-F03 mapping from repository `CodeConflict` to service `CREDENTIAL_IN_USE`; pass the service error unchanged to C02-F03 and let existing `MapDomainError` own wire translation.
7. Do not add route/process registration, SSH invalidation, event-source wiring, credential-to-node lookup, common refactors, new DTO frameworks or adjacent Function behavior.

Constructor and `ServeHTTP` selector mechanics may extend the existing package shape, but cannot alter this observable contract.

## Minimal focused verification boundary

The future Worker should add only the smallest focused C02-F75 handler cases needed to prove:

- body is not read; exact path ID/context reach C04-F03 once; success serializes exact `DeleteReport`;
- dependency diagnostics use the frozen event/operation/phase and perform zero service calls;
- a representative service error, including existing `CREDENTIAL_IN_USE`, is passed unchanged to the serializer and returned unchanged when writing succeeds;
- one broken-writer case preserves both a service cause and writer cause through existing `joinErrors`.

Do not repeat repository/SQLite/FK integration already proven by C04-F03, and do not inherit the source catalog's generic stream-disconnect/replay/broad error matrix as a mandatory suite. Nil request/writer mechanics need no combinatorial expansion beyond the existing handler pattern.

## Fresh Reviewer verification

- startup/base: remote root Linux, clean detached worktree, `HEAD==origin/main==9d76cc7479d403601049b95c1d8c7ff8c759b3c7` before branch creation;
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`: 22/22 PASS, source call edges remain 641;
- `(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)`: 23/23 OK; source diff against `origin/main` empty;
- `git diff --check`: PASS; exact changed paths are the two active catalogs, this review, `docs/core/STATUS.md`, and `docs/pm/PM02/README.md`;
- no product tests, full/race/vet/security/build/coverage or unrelated gates were run because this is a docs/catalog-only conflict correction.
