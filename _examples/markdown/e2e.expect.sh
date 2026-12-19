# checked by scripts/e2e.sh on workerd
expect / 200 '<a href="/posts/2026-02-01/gfm">GitHub Flavored Markdown</a>'
expect /posts/2026-01-10/first-post 200 '<h2>A list</h2>'
expect /posts/2026-02-01/gfm 200 '<td><del>strikethrough</del></td>'
expect /posts/2026-02-01/gfm 200 '<p class="note">Raw HTML is kept as it is.</p>'
expect /posts/draft 404
expect /posts/nope 404
expect /style.css 200 'font-family'
expect /posts/2026-02-20/decorations 200 '<div class="code-title">pages/posts.go</div>'
expect /posts/2026-02-20/decorations 200 '<div class="callout callout-note">'
expect /style.css 200 '.callout-note'
expect /posts/2026-02-20/decorations 200 '<div class="callout-title">✏️ Callouts</div>'
