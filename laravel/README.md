# Tessera for Laravel

Checks [Tessera](https://github.com/thetessera/tessera) pages before you store them, with the same rules the editor runs in the browser.

## Install

1. Put the `tessera` command on the server: download it for your system from the [Tessera releases](https://github.com/thetessera/tessera/releases/latest), or build it from the Tessera repository with `make -C core cli`.
2. Add the package and publish its config:

   ```sh
   composer require thetessera/laravel
   php artisan vendor:publish --tag=tessera-config
   ```

3. In `config/tessera.php`, name your schemas, and set `TESSERA_BINARY` in `.env` if the command is not on the `PATH`:

   ```php
   'schemas' => [
       'profile' => resource_path('tessera/profile.json'),
   ],
   ```

## Use

Send the page as JSON text, the way the editor has it:

```js
await fetch('/profile', { method: 'POST', body: JSON.stringify({ page: JSON.stringify(editor.page.value) }), headers: { 'Content-Type': 'application/json' } })
```

Check it with the rule, then store the same text:

```php
use Tessera\Laravel\TesseraPage;

$request->validate(['page' => ['required', 'string', new TesseraPage('profile')]]);
$profile->update(['page' => $request->input('page')]);
```

Each problem becomes an error on the field, such as `root.slots.content[1].props.items[0].href: protocol "javascript" is not one of https, mailto`.

To get the problems as data instead:

```php
$issues = app(\Tessera\Laravel\Tessera::class)->validate('profile', $json);
// [['path' => '…', 'code' => 'url_protocol_not_allowed', 'message' => '…'], …]
```

### Why JSON text and not an array

PHP decodes an empty object `{}` into an empty array `[]`, and encoding it again gives `[]`. The page would then fail for no real reason, so the rule takes the text as it came.

### Errors that are not about the page

An unknown schema name, a broken schema file or a missing command throws `Tessera\Laravel\TesseraException`. These are mistakes on the server's side, so they are not shown to the user as validation errors.
