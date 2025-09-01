# theory-user

## 1 — Who

A person who authors `.pstachio` template files and supplies JSON data to
render them — via the CLI or through a tool/workflow built on top of the
engine — but is not assumed to know Go, or even general programming. They
are assumed to know Mustache-style templating concepts (`{{var}}`, sections)
at a basic level, or to be able to pick them up from the README's examples
alone.

## 2 — Why

A way to turn a flat, simple data model (e.g. a list of clients, projects,
or other entities — supplied as plain JSON) into structured, predictable
text output — config files, docs, generated code scaffolding — without
writing a program. The two recurring needs this serves: parameterizing
*where* output goes (a path can depend on the data, e.g. one file per
client) and composing *indented/nested* structures (lists-of-lists, YAML)
reliably.

Logic-lessness (inherited from Mustache) is a deliberate simplicity bar, not
a limitation imposed only on non-technical users: by keeping templates free
of conditionals/expressions/loops-with-logic, the "thinking" is forced into
the code or process that supplies the data, and the template itself stays
something anyone — technical or not — can read and trust at a glance.

Being a single, dependency-free binary is itself part of the user-facing
value, not just a developer convenience: the alternatives (Node- or
Python-based generators) are hard to hand to someone else — they require
installing and maintaining a whole language environment just to render a
template. A single binary removes that barrier entirely.

## 3 — What

A logic-less, Mustache-style template syntax — comments, vars, sections,
inverted sections, partials — rendered as plain text with no HTML escaping,
plus two extensions aimed squarely at the data-driven-output use case:
variables allowed inside partial paths (so a path segment like a client or
project name can come from data), and prefix-based partial composition
(whatever precedes a partial on a line becomes the indentation/bullet/prefix
for every line that partial renders, accumulating through nested partials).
This rule change from stock Mustache exists because predictable composition
isn't just convenient — for some outputs (well-formed YAML, nested lists)
it's a *requirement*, not a nice-to-have — and a single, consistent rule
("whatever's on the line becomes the prefix") is a simpler mental model than
Mustache's standalone-partial whitespace rules either way. It's delivered as
a dependency-free CLI that takes a template file and JSON data and writes
rendered text — no programming required to use it.

## 4 — How

The user supplies one entry-point template and a JSON data document; the
engine walks the template top to bottom, resolving each `{{var}}` and
`{{#section}}` against the JSON by looking it up on a context stack —
innermost (most recently entered section) wins, falling back outward to
enclosing sections and finally the top-level data, same as standard Mustache
name resolution. Partials are just other template files, pulled in by
name/path and rendered in place; sections iterate when given a list, render
once for a single object, and render not at all for anything falsy
(missing, `false`, `null`, or an empty list) — there's no separate "if"
construct, the section *is* the conditional.

A partial path is resolved relative to the template that includes it, not
relative to where the CLI was invoked or the root template's location — so
a template can reference `../shared/header.md` and that reference keeps
working no matter how deep it's nested or which template started the
render. Combined with variables-in-paths, this is what makes the "one file
per client" pattern practical: a top-level template iterates over clients
and includes a per-client partial, and that partial can itself reference
further relative partials without knowing or caring where the whole render
started.

Custom delimiters (`-delim-open`/`-delim-close`, or `WithDelimiters` when
embedded) apply uniformly to the entire template tree for a render — the
main template and every partial it pulls in — rather than being settable
per file. A user can't mix delimiter styles within one render; choosing
non-default delimiters is an all-or-nothing decision made once, up front.

When a template has a problem — a malformed tag, a section whose opening
and closing names don't match — the error reported points to the exact
file, line, and column where it occurred, not just "parsing failed." For a
user without a debugger or Go tooling, this is the entire debugging
experience: precise location is what makes it possible to find and fix a
broken template by hand.

The prefix rule has real edge cases worth knowing: if a prefix itself comes
from inside a section, it's re-evaluated on every iteration (so a per-item
bullet or label can change each time the partial is included), and a
comment doesn't break a prefix even if it spans multiple physical lines —
`{{bullet}}{{! ...multi-line... }}{{>partial}}` is still one logical line,
so `bullet` still becomes the prefix. The underlying rule stays the one
already stated: it's whatever was actually written on the line *before* the
partial that counts, not the template's visual layout.
