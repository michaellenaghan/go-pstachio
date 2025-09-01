# use-user

## Render (CLI)

```
pstachio -template template.pstachio -vals data.json
pstachio -template template.pstachio -vals-str '{"name":"World"}'
pstachio -template template.pstachio -vals data.json -template-dir ./templates
pstachio -template template.pstachio -vals-str '{"name":"World"}' -output result.txt
pstachio -template template.pstachio -vals-str '{"name":"World"}' -delim-open '[[' -delim-close ']]'
```

`-template` is required; without it the CLI prints usage and exits.
`-vals` and `-vals-str` are mutually exclusive — supplying both is an
error. Output goes to stdout unless `-output` is given. `-template-dir`
sets where partial paths are resolved relative to (default: current
directory). Custom delimiters apply to the entire render — the main
template *and* every partial it pulls in, not just the file passed to
`-template` — so you can't mix delimiter styles within one render.

## Write a template

Contract-shaped: author a `.pstachio` file using Mustache-style tags.

```
{{! comment }}
{{ var }}
{{# section }} ... {{/ section }}
{{^ inverted-section }} ... {{/ inverted-section }}
{{> partial }}
```

Two extensions beyond stock Mustache: a partial path can contain a variable
(`{{> some/{{clientid}}/overview.md }}`), and whatever precedes a partial
on a line becomes a prefix applied to every line that partial renders
(`  * {{> list.md }}` prefixes each line of `list.md` with `  * `).

The variable-in-path extension is what makes "one file per item" practical —
loop a section over a list and let each iteration's value fill the path:

```
{{# clientids }}
{{> some/{{.}}/overview.md }}
{{/ clientids }}
```

Failure signal: a malformed tag or a section whose `{{#name}}` and
`{{/name}}` don't match produces an error naming the exact template file,
line, and column — that's how you find the broken tag without any other
tooling.

A second, silent failure signal: a partial path that doesn't resolve to an
existing file renders as an empty string — no error, no warning. A typo'd
partial path, or the wrong `-template-dir`, looks exactly like a partial
that's legitimately empty.

## Supply data

Contract-shaped: provide a single JSON document (file via `-vals`, or
inline via `-vals-str`) whose shape matches the template's vars and
sections.

A `{{var}}` looks itself up by name in the JSON, walking outward through
enclosing sections if not found in the innermost one. A `{{#section}}`
renders once per item if given a list, once if given a non-empty single
value, and not at all if the value is missing, `false`, `null`, or an empty
list — there's no separate conditional, the section itself is the
conditional. A `{{^section}}` (inverted) does the opposite: renders only
when the value is falsy.

Failure signal: a variable that isn't found anywhere in the data renders as
an empty string — silently, with no error. This is one of two places
(alongside a missing partial, above) where mistakes — a typo'd key, a
missing field — don't surface as an error; the output simply has a blank
where you expected text.
