# ZSB-B31 fenced-code inventory fixture

Exercises fenced code block detection (``` and ~~~), info-string language
parsing, longer closing fences, indentation, an unterminated block, and the
distinction from inline code spans. Asserted by the build self-test.

Inline span first: `let x = 1` and a double-backtick `` a ` b `` span.

```python
print("backtick fenced, lang=python")
```

~~~bash
echo "tilde fenced, lang=bash"
~~~

```
no language here
```

```js extra info words
// lang should be js (first word only)
```

Four-backtick open closes with three (invalid: must be >= 4) - block runs on:

````
not closed by the line below
```
still inside
````

Indented three spaces, lang=sql:

   ```sql
   SELECT 1;
   ```

Unterminated fence runs to EOF:

```text
this fence is never closed
