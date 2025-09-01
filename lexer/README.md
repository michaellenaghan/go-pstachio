## Whitespace in tags

Like Mustache, pstachio allows whitespace just after the opening delimeter and
just before the closing delimeter of a tag -- e.g., `{{ var }}` is equivalent
to `{{var}}`.

The way that happens isn't immediately obvious, because the code isn't all in
one place.

It turns out there are different, intersecting issues:

 * opening delimiter
 * closing delimiter

 * tags that take names: `{{ xxx }}`, `{{# xxx }}`, `{{^ xxx }}`, `{{/ xxx }}`
 * tags that take text: `{{! xxx xxx }}`, `{{> xxx xxx.txt }}`

All of the opening delimiter cases are handled exactly the same way, by skipping
whitespace immediately after reading the delimiter, like this:

```
if tok, ok = l.readLiteral(OPEN_COMMENT, l.open_comment_literal); ok {
	l.SkipWhitespace()  // NEW!
	return tok
}
```

Closing delimiters have to be handled differently for the two kinds of tags,
because whitespace isn't valid in names but is valid in text.

Let's take the names case first:

```
if tok, ok = l.readLiteral(OPEN_VAR, l.open_var_literal); ok {
	l.SkipWhitespace()  // NEW!
	return tok
}
```

Since whitespace is *not* valid for names, we can just skip any whitespace
that happens to follow.

The text case is different because, as I said, whitespace is valid text content:

```
if tok, ok = l.readUntil1(TEXT, []string{l.close_literal, l.open_literal}); ok {
	// If the next token is close, trim the space from the token we just
	// found — e.g. "{{! like here }}" or "{{> like/here.txt }}"
	if strings.HasPrefix(l.input[l.index:], l.close_literal) {
		tok.Value = strings.TrimRight(tok.Value, whitespace)  // NEW!
	}
	return tok
}
```

We read text until we see either an open or close delimiter. If (and only if)
we saw a close delimiter, we trim any space from the right side of the text
token that we just read.

So: not complicated, but also not obvious.