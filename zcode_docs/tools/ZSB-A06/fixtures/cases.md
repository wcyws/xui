# ZSB-A06 link-parser fixtures

Each line below exercises one parser rule. The build self-test asserts the exact
set of link destinations extracted from this file, proving fenced code, inline
code and escaped parentheses do not produce false links.

Real relative link to an existing file: [docs index](README.md).
Real relative link to a missing file: [missing](nope/missing.md).
Anchor-only link: [section](#some-section).
External link: [site](https://example.com/page).
Absolute link: [abs](/abs/path.md).
Image link: ![alt](img/example.png).
Link with escaped parens in the destination: [escaped](foo\(bar\).md).

Inline code must NOT be a link: `[fake-inline](fake-inline.md)` and ``[fake-inline2](fake-inline2.md)``.

```
text
Fenced code must NOT be a link: [fake-fenced](fake-fenced.md)
```
