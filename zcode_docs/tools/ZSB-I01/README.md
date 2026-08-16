# ZSB-I01 tool — Go callable evidence dossier (exact canonical-identity join)

One navigation dossier per accepted production callable (issue #552), combining
four frozen sidecar inputs on the exact canonical callable identity
`package_path|receiver|name|kind|file:line:column` already present in the
inputs. Navigation only — no API, correctness, coverage, ownership or
architecture conclusion. Never a name-only or nearest-location join.

## Frozen inputs (sha256-pinned in `join.py`; any mismatch -> exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-H01 | `zcode_docs/artifacts/ZSB-H01/callable_signatures.json` | `6f15e3b7…eb61` |
| ZSB-H03 | `zcode_docs/artifacts/ZSB-H03/error_sites.json` | `69b5c3c4…ad25` |
| ZSB-H04 | `zcode_docs/artifacts/ZSB-H04/constant_uses.json` | `9db18f22…a193` |
| ZSB-H10 | `zcode_docs/artifacts/ZSB-H10/declarations_provenance.json` | `d6831da0…d78d` |

## Build-time gates (all hard stops: exit 1, nothing written)

1. presence + pinned sha256 of every input (byte-exact, before parsing);
2. parse with duplicate-object-key detection (duplicate canonical key = stop);
3. every key rebuilt from its record fields and compared (H01/H04/H10 canonical
   keys, H04 constant keys, H03 site keys and enclosing canonical keys);
4. every declared counts block independently recomputed and compared;
5. cross-input identity agreement: producer-recorded join targets must exist in
   the H01/H10 universes and producer canonical fields must agree field-by-field
   (H03 enclosing vs H01, H04 vs H01, H10 vs H01, H01 `zsb_g01_facts` vs H10);
6. full accounting: every input record attached to exactly one dossier or
   explicitly listed in `unmatched.json` (attached + unmatched == total).

`--unsafe-skip-hash-pins` exists ONLY so `gate-test.sh` can drive tampered
copies past gate 1 to exercise the deeper gates; every real run pins.

## Join rules

- dossier universe = the 422 ZSB-H01 accepted callables, each keyed exactly once;
- ZSB-H03: a site attaches only via its `enclosing_callable.canonical_key`;
- ZSB-H04: a callable record attaches via its canonical key; a local constant
  declaration attaches via its producer-recorded enclosing-caller
  `g01_canonical_key`; an unresolved dynamic site attaches via its
  producer-recorded callable join; package-level constants cannot be enclosed by
  a callable by construction and go to `unmatched.json`;
- ZSB-H10: provenance attaches via the canonical declaration key (the 422
  callable-kind keys are gate-proven identical to the H01 universe); non-callable
  declarations go to `unmatched.json` verbatim.

## Usage

```sh
zcode_docs/tools/ZSB-I01/run.sh            # regenerate the committed artifacts
zcode_docs/tools/ZSB-I01/gate-test.sh      # 5 negative gates, all must PASS
zcode_docs/tools/ZSB-I01/source-check.sh   # every recorded position at 64499df
```

Outputs: `zcode_docs/artifacts/ZSB-I01/{callable_dossiers,unmatched,summary}.json`
(python3 stdlib only; sorted keys, indent 2, trailing newline; byte-identical on
every fresh run).
