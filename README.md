# go-pstachio

## Using pstachio

pstachio turns a flat JSON data document into structured plain text — config
files, docs, generated code scaffolding — without writing a program. It's
logic-less, like Mustache: templates have no conditionals or
loops-with-logic, so the thinking lives in whatever supplies the data, and
the template itself stays something anyone can read and trust at a glance.
It ships as a single dependency-free binary, so handing a template to
someone else doesn't mean handing them a language runtime too.

Two extensions go beyond stock Mustache, both aimed at data-driven output: a
partial path can contain a variable, so a path segment (a client name, a
project id) can come from data — and whatever precedes a partial on a line
becomes a prefix applied to every line that partial renders, which makes
composing indented/nested structures (lists of lists, YAML) reliable.

For more, see [docs/theory-user.md](docs/theory-user.md).

### Render

```
pstachio -template template.pstachio -vals data.json
pstachio -template template.pstachio -vals-str '{"name":"World"}'
pstachio -template template.pstachio -vals data.json -template-dir ./templates
pstachio -template template.pstachio -vals-str '{"name":"World"}' -output result.txt
pstachio -template template.pstachio -vals-str '{"name":"World"}' -delim-open '[[' -delim-close ']]'
```

`-template` is required; without it the CLI prints usage and exits.
`-vals` and `-vals-str` are mutually exclusive. Output goes to stdout unless
`-output` is given. `-template-dir` sets where partial paths are resolved
relative to (default: current directory). Custom delimiters apply to the
entire render — the main template and every partial it pulls in — so you
can't mix delimiter styles within one render.

### Write a template

```
{{! comment }}
{{ var }}
{{# section }} ... {{/ section }}
{{^ inverted-section }} ... {{/ inverted-section }}
{{> partial }}
```

A partial path can contain a variable:

```
{{> some/{{clientid}}/overview.md }}
```

Loop a section over a list to render one partial per item:

```
{{# clientids }}
{{> some/{{.}}/overview.md }}
{{/ clientids }}
```

Whatever precedes a partial on a line becomes a prefix applied to every
line that partial renders:

```
  * {{> list.md }}
```

If `list.md` is `one\ntwo`, this renders as:

```
  * one
  * two
```

Two failure signals worth knowing, since neither raises an error: a partial
path that doesn't resolve to a file renders as an empty string, and a
variable not found anywhere in the data also renders as an empty string. A
malformed tag or a mismatched `{{#name}}`/`{{/name}}` pair, on the other
hand, *does* error — pointing at the exact file, line, and column.

### Supply data

A single JSON document (file via `-vals`, inline via `-vals-str`) whose
shape matches the template's vars and sections. A `{{var}}` looks itself up
by name, walking outward through enclosing sections if not found in the
innermost one. A `{{#section}}` renders once per item for a list, once for
a non-empty single value, and not at all for anything falsy (missing,
`false`, `null`, empty list) — there's no separate conditional, the section
*is* the conditional. `{{^section}}` does the opposite.

For more, see [docs/use-user.md](docs/use-user.md).

## Developing pstachio

go-pstachio exists to avoid the "big footprint" problem of similar tools — e.g.
Node- or Python-based generators that drag a whole language runtime into
anything that embeds them. go-pstachio is a small, dependency-light Go
binary/library: no Python or Node runtime footprint, embeddable in other Go
tools or shipped as a standalone binary. That constraint (small, stdlib-leaning,
embeddable) shapes every design decision below. It's Mustache-*inspired*, not a
Mustache implementation: the `spec/*.json` tests are a regression check, not
the goal, and where spec behavior conflicts with simplicity/predictability/
embeddability, pstachio diverges deliberately (no HTML escaping, variables in
partial paths, prefix-based partial composition replacing Mustache's
standalone-partial whitespace rules).

The engine is four independently configurable stages — resolve/load
(`loader`), lex (`lexer`), parse (`parser`), render (`renderer`) — each
owning its own config struct, composed by `Engine` via an options pattern.
Caching wraps the *parsed* result (after resolution and parsing), so a
cache hit skips re-resolving and re-parsing a dynamic partial path, not
just re-reading a file. Errors carry template location (file, line,
column) end-to-end through lexing and parsing, since partials and dynamic
paths mean a single render can pull in many files. The renderer derives
partial-prefix behavior from rendered output (a line buffer + a
re-emitted prefix), not template structure — the deliberate fix for
Mustache's standalone-tag fragility.

For more, see [docs/theory-developer.md](docs/theory-developer.md).

### Build

```
go build ./cmd/pstachio
```

### Run

```
go run ./cmd/pstachio -template template.pstachio -vals-str '{"name":"World"}'
```

Use `go run` instead of `go build` while editing — it skips the separate
build step, so a code change is reflected on the next invocation with no
intermediate binary to manage. For the full set of flags and their
semantics, see [Using pstachio](#using-pstachio) above.

### Test

```
go test ./...
go test -v ./...
go test ./... -run TestName
go test ./lexer
```

`go test ./...` includes `TestMustacheSpec_*`, which runs the upstream
Mustache spec suites (`spec/*.json`) against the engine. Some subtests
report `SKIP` intentionally (`shouldSkipMustacheTest` skips cases testing
behavior pstachio deliberately diverges from) — that's not a sign of
breakage. A *new* unexpected skip or failure is the real signal to
investigate. When you add a new intentional divergence, add a case to
`shouldSkipMustacheTest` with a one-line reason, rather than letting the
test fail or deleting the spec file.

For more, see [docs/use-developer.md](docs/use-developer.md).
