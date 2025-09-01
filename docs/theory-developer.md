# theory-developer

## 1 — Who

A developer reading/editing go-pstachio. Baseline: comfortable with Go and
with template engines generally, but not assumed to know Mustache's spec in
detail — pstachio deliberately diverges from it, and those divergences are
argued from first principles (see `renderer/README.md`) rather than assumed
knowledge.

## 2 — Why

Avoiding the "big footprint" problem of similar tools — e.g. Node- or
Python-based generators that drag a whole language runtime into anything that
embeds them. go-pstachio is a small, dependency-light Go binary/library: no
Node or Python runtime footprint, embeddable directly into other Go tools
(e.g. a code-generation pipeline, an LLM-workflow CLI) or shipped as a single
standalone binary. Keeping the engine small, stdlib-leaning, and embeddable is
a hard constraint on every design decision that follows, not a nice-to-have.

## 3 — What

go-pstachio is a Mustache-*inspired* plain-text template engine, not a
Mustache implementation; fidelity to the Mustache spec is a subordinate
means (the `spec/*.json` tests are a reference/regression check), not the
goal. Where spec behavior conflicts with the developer Why (simplicity,
predictability, embeddability), pstachio diverges deliberately: no HTML
escaping, variables permitted inside partial paths, and partial-prefix
semantics that replace Mustache's "standalone partial" whitespace rules
outright.

## 4 — How

The engine is organized as four independently configurable stages —
resolve/load (`loader`), lex (`lexer`), parse (`parser`), render
(`renderer`) — each owning its own config struct (`LoaderConfig`,
`ParserConfig`, `RendererConfig`) and composed by `Engine` via an options
pattern (`WithFileLoader`, `WithDelimiters`, `WithCacher`, etc.). This
separation is a decision, not just a convenience: each stage can be swapped
or wrapped independently (a file loader vs. a memory loader; a caching
wrapper around resolve+load+parse) without the other stages knowing. The
package boundaries are expected to mirror this directly — a reader should be
able to predict which package a change belongs in from which stage of the
pipeline it affects.

Caching wraps the *parsed* result, not the raw loaded string: `NewCacher`
operates at the `ResolveAndLoadAndParseFunc` level, after resolution and
parsing are both done, so a cache hit skips re-resolving a dynamic
(variable-containing) partial path and re-parsing it, not just re-reading a
file. Loading itself is split into two independently optional steps,
`Resolve` then `Load`, each defaulting to a no-op when unset — that's what
lets the memory loader skip resolution entirely while still composing with
the same pipeline as the file loader.

The renderer is the sole owner of partial-prefix semantics, and it derives
them from rendered output, not from template AST structure: a `line`
buffer (reset on every newline) and a `linePrefix` (re-emitted after every
newline) track what's actually been written. This is the deliberate fix for
Mustache's surprising behavior — Mustache derives indentation from whether a
partial tag is structurally "standalone," which breaks the moment a comment
or extra character sits on the same line. Deriving from output instead means
vars, partials, and nested sections compose into prefixes for free, and
comments contribute nothing because they write nothing.

Errors carry template location (file, line, column) end-to-end through
lexing and parsing — `TokenError` and `NameError` are typed specifically so a
section/end-section name mismatch or a malformed token can be traced back to
where it occurred in the source template, not just that parsing failed. This
matters because partials and dynamic paths mean a single render can pull in
many template files; without location info, an error wouldn't tell you which
file or line owns the problem.
