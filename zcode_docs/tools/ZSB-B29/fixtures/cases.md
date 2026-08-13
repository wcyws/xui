# ZSB-B29 heading/anchor fixture

This file exercises the Markdown-aware heading parser and the GitHub-slugger
anchor rules. Expected anchors are asserted by the build self-test.

# Plain ASCII Heading
## CJK 标题 二
### Punctuation: Dashes — and (parens)
## Has `inline code` here
## Link [text](http://example.invalid/x) kept
## Emphasis *bold* and _under_
## Duplicate
## Duplicate
## Duplicate
## Trailing hashes ##
#NotAHeadingNoSpace

The fenced block below must be skipped: its `#` line is code, not a heading.

```
# Heading inside fence
```

An image-only-ish heading keeps the alt text:

## Picture ![a logo](assets/logo.png) end
