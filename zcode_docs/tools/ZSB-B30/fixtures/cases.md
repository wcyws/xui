# ZSB-B30 external URL/domain fixture

Exercises extraction of http(s) URLs from inline links, angle-bracket
autolinks and bare prose URLs; proves fenced/inline-code skipping and trailing
punctuation stripping. Asserted by the build self-test.

Inline link: [Example](https://example.com/a) here.

Bare URL in prose: see https://bare.example.org/x for details.

Autolink: <https://auto.example.net>.

Trailing punctuation stripped: visit https://trailing.example.com).

Second link on the same domain: [Example2](https://example.com/b).

mailto:foo@example.invalid and ftp://files.example.invalid must be excluded.

URLs inside code must be skipped:

```
https://fenced.example.com/inside
```

and inline `https://inline.example.com/inside` too.
