# ZSB-B33 reference-parser fixtures

Each line below exercises one extraction rule. The build self-test asserts the
exact set of references extracted from this file, proving fenced code, inline
code and commit-URL double counting do not produce false references.

Inline markdown link to an issue: [issue](https://github.com/wcyws/xui/issues/128).
Inline markdown link to a PR: [pr](https://github.com/wcyws/xui/pull/129).
Inline markdown link to a commit: [c](https://github.com/wcyws/xui/commit/0123456789abcdef0123456789abcdef01234567).
Plain URL to an issue: visit https://github.com/wcyws/xui/issues/200 for detail.
Reference definition at line start:
[pr-201]: https://github.com/wcyws/xui/pull/201
Bare 40-hex commit SHA mentioned inline: fedcba9876543210fedcba9876543210fedcba98

Inline code must NOT be a reference: `https://github.com/wcyws/xui/issues/999`.

```
fenced code must NOT be a reference
https://github.com/wcyws/xui/issues/998
```
