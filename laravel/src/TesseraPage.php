<?php

namespace Tessera\Laravel;

use Closure;
use Illuminate\Contracts\Validation\ValidationRule;

/**
 * A validation rule: the field holds a page that passes the schema.
 *
 *     $request->validate(['page' => ['required', 'string', new TesseraPage('profile')]]);
 *
 * The browser sends the page as JSON text: JSON.stringify(editor.page.value).
 * Each problem becomes one error message on the field.
 */
class TesseraPage implements ValidationRule
{
    public function __construct(private string $schema)
    {
    }

    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (! is_string($value)) {
            $fail('The :attribute must be the page as JSON text.');

            return;
        }

        foreach (app(Tessera::class)->validate($this->schema, $value) as $issue) {
            $where = $issue['path'] === '' ? '' : $issue['path'].': ';
            $fail($where.$issue['message']);
        }
    }
}
