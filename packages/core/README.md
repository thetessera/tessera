# @thetessera/core

Checks [Tessera](https://github.com/thetessera/tessera) pages against a schema, in browsers and in Node. A page is plain JSON written by your users, by AI or by an import, so Tessera treats it as untrusted: only the blocks and props the schema allows, links only to allowed protocols and hosts, rich text as structure instead of HTML.

The checks are written once in Go and built for WebAssembly, so this package and the `tessera` command on your server give the same answers.

> [!WARNING]
> Early stage: the API may change before 1.0.

```sh
npm install @thetessera/core
```

## Check a page

```js
import { createValidator } from '@thetessera/core'

const validator = await createValidator() // loads tessera.wasm once
const issues = validator.validate(schema, page) // schema and page: JSON text or objects

if (issues.length > 0) {
  // [{ path: 'root.slots.content[1].props.items[0].href', code: 'url_protocol_not_allowed', message: '...' }]
}
```

An empty list means the page is valid. A broken schema throws `SchemaError`: that is a mistake in your code, not in the page.

## Bring old pages up to date

When the schema changes, its `migrations` say how to change older pages. `migrate` applies them and checks the result:

```js
const { page: current, issues } = validator.migrate(schema, storedPage)
// current is null when the page cannot be migrated; issues say why
```

## Change a page

Operations change a page without touching the original. They keep its shape; the validator decides what is allowed.

```js
import { apply, newId } from '@thetessera/core'

const next = apply(page, {
  op: 'insert',
  to: { slot: 'content' },
  index: 1,
  block: { id: newId(), type: 'text', props: {
    body: [{ type: 'paragraph', children: [{ text: 'Hello' }] }],
  } },
})
```

The operations are `insert`, `remove`, `move` and `update`. An operation that does not fit the page, such as an unknown id, throws `OperationError`.

## License

[MIT](https://github.com/thetessera/tessera/blob/main/LICENSE)
