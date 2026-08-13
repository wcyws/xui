# ZSB-B32 Markdown table inventory fixture

Exercises GFM table detection: a clean 2-column table, a 3-column table with
two cell-count mismatches (recorded raw), an escaped-pipe cell, a fenced
pseudo-table that must be skipped, and a dangling delimiter with no header.
Asserted by the build self-test.

## Table 1 (clean, 2 columns)

| H1 | H2 |
|----|----|
| a  | b  |
| c  | d  |

## Table 2 (3 columns, two mismatched rows)

| A | B | C |
|---|---|---|
| 1 | 2 | 3 |
| 4 | 5 |
| 6 | 7 | 8 | 9 |

## Table 3 (escaped pipe in a cell)

| x \| y | z |
|--------|---|
| p      | q |

## Fenced pseudo-table (must be skipped)

```
| not | a | table |
|-----|---|-------|
| aa  | bb | cc   |
```

## Dangling delimiter with no pipe header (not a table)

plain text with no pipe
|---|---|
