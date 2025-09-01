# use-developer

**Build:**
```
go build ./cmd/pstachio
```

**Run:**
```
go run ./cmd/pstachio -template template.pstachio -vals-str '{"name":"World"}'
```

Use `go run` instead of `go build` while editing — it skips the separate
build step, so a code change is reflected on the next invocation with no
intermediate binary to manage.

**Test:**
```
go test ./...
go test -v ./...
go test ./... -run TestName
go test ./lexer
```

`go test ./...` includes `TestMustacheSpec_*` (in `engine_test.go`), which
runs the actual upstream Mustache spec test suites (`spec/*.json`) against
the engine. Some subtests report `SKIP` — that's intentional
(`shouldSkipMustacheTest` skips cases that test behavior pstachio
deliberately diverges from, like HTML escaping or standalone-partial
whitespace), not a sign something's broken. A *new* unexpected skip or
failure is the real signal to investigate. When you intentionally add a
*new* divergence from spec behavior, add a case to `shouldSkipMustacheTest`
(matched by test name, template content, or expected-output substring) with
a one-line reason, rather than letting the test fail or deleting the spec
file.
