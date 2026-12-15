<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/tessera-wordmark-dark.svg">
  <img src="assets/tessera-wordmark.svg" alt="Tessera" width="240">
</picture>

A page builder for Vue where pages are edited by your users and by AI — and every change passes the same validation.

> [!WARNING]
> Early stage: the API may change before 1.0.

## Why

Letting end users edit a page means accepting page data you did not write. The same is true for AI-generated pages and for imported ones. Tessera treats all three as untrusted input: a page is plain JSON, and it is checked against a schema of allowed blocks and props before it is saved or rendered.

## Packages

| Package | What it does |
|---|---|
| [`@thetessera/core`](packages/core) | Checks pages against a schema in browsers and Node, migrates and changes them |
| [`@thetessera/vue`](packages/vue) | Draws pages with your own Vue components, and the editor parts |
| [`tessera`](core/cmd/tessera) | The same checks as a command for your server |
| [`thetessera/laravel`](laravel) | A Laravel validation rule around the command |

```sh
npm install @thetessera/vue @thetessera/core
```

Try it from a clone with `npm install && npm run dev` (needs Go and [TinyGo](https://tinygo.org) to build the checks): a profile page, its schema, broken pages the checks refuse, and the editor ([examples/profile](examples/profile)).

## Check pages on your server

The editor checks pages in the browser, but anyone can send your server a page without it. Check every page again before you store it, with the `tessera` command. Download it for your system from the [releases](https://github.com/thetessera/tessera/releases/latest) (or build it with `make -C core cli`):

```sh
tessera validate --schema schema.json page.json   # or the page on standard input
```

It prints the issues as a JSON array and exits with 0 when the page is valid, 1 when the page has issues, and 2 when the command, the schema or a file is wrong. Any backend that can run a command can use it: Laravel, Django, Spring, .NET and others. For Laravel there is a validation rule: `composer require thetessera/laravel`, see [laravel/](laravel/README.md).

## Change a schema without breaking stored pages

Every page records the schema version it was made for. When you change the schema, raise its `version` and describe in `migrations` how to bring older pages up to it:

```json
"version": 2,
"migrations": [
  { "from": 1, "steps": [
    { "op": "renameProp", "block": "header", "from": "tagline", "to": "bio" },
    { "op": "setDefault", "block": "header", "prop": "size", "value": "small" },
    { "op": "removeBlock", "block": "links" }
  ]}
]
```

The steps are `renameProp`, `removeProp`, `setDefault` (only where the prop is missing), `renameBlock` and `removeBlock` (with the blocks inside it). Each applies to every block of the named type. Migrations are data, so the same steps run in every language:

```sh
tessera migrate --schema schema.json page.json   # prints {"page": ..., "issues": [...]}
```

```js
const validator = await createValidator() // from @thetessera/core
const { page, issues } = validator.migrate(schema, oldPage)
```

The migrated page is checked right away; `page` is null when the page cannot be migrated.

## License

[MIT](LICENSE)
