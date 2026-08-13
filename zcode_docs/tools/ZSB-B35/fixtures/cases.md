# ZSB-B35 image-parser fixtures

Each line below exercises one image rule. The build self-test asserts the exact
set of image references extracted from this file, proving fenced code and inline
code do not produce false images.

Inline image to a local file: ![real](img/a.png).
External image: ![logo](https://example.com/logo.png).
Full reference image: ![refimg][rid].
Collapsed reference image: ![colimg][].

[rid]: img/ref.png
[colimg]: img/collapsed.png

Inline code must NOT be an image: `![fake](img/inline.png)`.

```
fenced code must NOT be an image
![fake](img/fenced.png)
```
