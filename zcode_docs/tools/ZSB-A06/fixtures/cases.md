# ZSB-A06 link-parser fixtures

Each line below exercises one parser rule. The build self-test asserts the
extracted link destinations, the forbidden false links, the escaped-paren
target, and the GitHub-style heading slugs (including duplicate de-duplication).

## Inline rules

- Relative link to an existing file: [docs index](README.md).
- Relative link to a missing file: [missing](nope/missing.md).
- Pure anchor that resolves to a heading: [section](#some-section).
- Pure anchor that does not resolve: [lost](#no-such-heading).
- External link: [site](https://example.com/page).
- Absolute link: [abs](/abs/path.md).
- Image link: ![alt](img/example.png).
- Link with escaped parens in the destination: [escaped](foo\(bar\).md).

## Reference rules

- Full reference: [ref-text][ref1].
- Collapsed reference: [coll][].
- Shortcut reference: [shortcut-ref].
- Dangling full reference (label undefined): [dead][nope-ref].

[ref1]: ref-target.md
[coll]: coll-target.md
[shortcut-ref]: short-target.md
[ref1]: ref-target-dup.md

## False links

Inline code must NOT be a link: `[fake-inline](fake-inline.md)` and ``[fake-inline2](fake-inline2.md)``.

```
Fenced code must NOT be a link: [fake-fenced](fake-fenced.md)
```

## Some Section

## Dup Heading

## Dup Heading
