## Prefixes in partials

### The introduction

pstachio's rules for partials are significantly different from Mustache's.

Mustache's rules are described in https://github.com/mustache/spec/blob/master/specs/partials.yml:

> Partial tags SHOULD be treated as standalone when appropriate. If this tag is used standalone, any whitespace preceding the tag should treated as indentation, and prepended to each line of the partial before rendering.

(There's a PR at https://github.com/mustache/spec/pull/197 that tries to further clarify and summarize the whitespace rules.)

### The problem

From my perspective, Mustache's rules produce many surprising results.

#### Example 1

Let's try an example:

; template1

```
    {{> template2 }}
```

; template2

```
one
two
```

That renders to:

```
    one
    two
```

In other words, each line of template2 is indented by 4 characters. Good, that makes sense!

Now let's modify template1:

; template1

```
  *  {{> template2 }}
```

That renders to:

```
  *  one two
```

The presence of the non-whitespace "\*" means that `{{> template2 }}` is no longer "standalone". And because it's no longer standalone it no longer prefixes each line of template2.

#### Example 2

Let's try another example:

; template1

```
    {{> template2 }}
```

; template2

```
one
two
```

That renders to:

```
    one
    two
```

But now add a comment:

; template1

```
    {{> template2 }}{{! comment }}
```

That renders to:

```
    one
two
```

Adding the comment made `{{> template2 }}` no longer standalone -- so it no longer prefixes each line of template2.

#### Example 3

OK, last one:

; template1

```
    {{> template2 }}
```

; template2

```
{{> template3 }}
{{> template3 }}
```

; template3

```
one
```

That renders to:

```
    one    one
```

template2 contains two standalone partials, and standalone partials don't preserve their whitespace. But each line of template2 gets the prefix from template1.

Very strange.

### The solution

In pstachio:

* partial tags are never standalone; and
* partial tags always prefix each line with whatever came before them on the line.

Let's run through some examples to understand the implications.

; template1

```
    {{> template2 }}
```

; template2

```
one
two
```

That renders to:

```
    one
    two
```

Now let's add an asterisk to template1:

; template1

```
  *  {{> template2 }}
```

That renders to:

```
  *  one
  *  two
```

Now let's add a var to template1 (where `bullet="*"`):

; template1

```
  {{ bullet }}  {{> template2 }}
```

That renders to:

```
  *  one
  *  two
```

Now let's add a partial to template1 (where `bullet="*"`):

; template1

```
  {{> bullet }}  {{> template2 }}
```

That renders to:

```
  *  one
  *  two
```

Note that the output of the first partial, `{{> bullet }}`, becomes part of the prefix to each line of `{{> template2 }}` -- exactly as the var, `{{ bullet }}`, did.

Also note that in this example there's no newline after the "\*" in the partial; if there were, the newline would also become part of the prefix.

### The complications

Unfortunately, there are many possible complications. Consider these examples:

```
  {{ bullet }}  {{#items}}  {{> template2 }}{{/items}}
```

We're iterating over `items`. What if there are no items? (We still want to
output `{{ bullet }}`.)

```
  {{#items}}  {{ bullet }}  {{> template2 }}{{/items}}
```

We're iterating over `items`. What if `bullet` changes with each iteration?

```
  {{ bullet }}  {{!

  	This is a multi-line comment.

  }}{{> template2 }}
```

`{{ bullet }}` and `{{> template2 }}` are on different *physical* lines, but
they're on the same *logical* line. So `{{ bullet }}` is still a prefix for
`{{> template2 }}`.

### The implementation

The implementation lives entirely in the renderer's write layer; prefixes are
derived from *rendered output*, not from template structure. That's what makes
all of the complications above fall out naturally: vars, partials and sections
contribute to a prefix through what they actually write, and comments don't
contribute at all because they write nothing.

The renderer tracks two things:

* `line`: everything written to the current output line so far (reset
  on every newline); and
* `linePrefix`: the prefix written at the start of every new line (empty at
  the top level).

When a partial begins rendering, the current line becomes the line prefix
(the old prefix is restored when the partial finishes). Whenever a newline is
written, `linePrefix` is written immediately after it.

Nested partials compose for free: by the time an inner partial starts, the
outer partial's prefix has already been re-written onto the current line, so
it's already part of `line` -- and therefore part of the inner
partial's prefix.
