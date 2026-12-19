---
title: "Decorations"
date: "2026-02-20"
tags: ["markdown", "css"]
---

`md` adds markup that `public/style.css` styles, and the icons of the
callouts come from a hook in `hooks/callout.go`.

## Code titles

Write the file name after the language.

```go:pages/posts.go
func Index(r *http.Request) (Node, error) {
	return Layout("Posts", H1(Text("Posts"))), nil
}
```

## Callouts

> [!note] Callouts
>
> A quote whose first line is `[!kind] title` becomes
> `<div class="callout callout-kind">`.

> [!warning]
> With no title, the kind is the title.

> [!success] Nested
>
> > [!quote] Inner
> > Callouts nest like quotes.

## Quotes

> A quote without `[!kind]` stays a `<blockquote>`.
