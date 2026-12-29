# checked by scripts/e2e.sh on workerd
expect / 200 '<skellig-island name="Counter" src="/_skellig/islands/Counter.js"'
expect / 200 '<script type="module" src="/_skellig/scripts/menu.js"></script>'
expect /posts/hello 200 '<h1>hello</h1>'
expect /posts/nope 404
expect /api/hello 200 'hello from Go'
expect /style.css 200 'font-family'
expect /_skellig/loader.js 200 'customElements.define'
expect /_skellig/islands/Counter.js 200 'mount'
expect /_skellig/scripts/menu.js 200 'aria-expanded'
