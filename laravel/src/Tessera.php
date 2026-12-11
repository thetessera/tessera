<?php

namespace Tessera\Laravel;

use Illuminate\Process\Factory as Process;

/**
 * Checks pages with the tessera command, the same rules the editor runs in the browser.
 *
 *     $issues = app(Tessera::class)->validate('profile', $request->input('page'));
 */
class Tessera
{
    /**
     * @param  array<string, string>  $schemas  schema name => path to its JSON file
     */
    public function __construct(
        private Process $process,
        private string $binary,
        private array $schemas,
        private int $timeout = 5,
    ) {
    }

    /**
     * The problems of a page: an empty list when it is valid.
     *
     * The page is the JSON text as the browser sent it. A decoded PHP array
     * would not do: PHP turns an empty object {} into an empty list [].
     *
     * @return list<array{path: string, code: string, message: string}>
     *
     * @throws TesseraException when the schema is unknown or the command fails
     */
    public function validate(string $schema, string $page): array
    {
        $path = $this->schemas[$schema] ?? throw new TesseraException("Unknown Tessera schema \"{$schema}\": add it to config/tessera.php.");

        $result = $this->process
            ->timeout($this->timeout)
            ->input($page)
            ->run([$this->binary, 'validate', '--schema', $path]);

        // 0: valid, 1: the page has issues, anything else: the command, the schema or a file is wrong.
        if (! in_array($result->exitCode(), [0, 1], true)) {
            $reason = trim($result->errorOutput()) ?: 'exit code '.var_export($result->exitCode(), true);
            throw new TesseraException("The tessera command failed: {$reason}");
        }

        $issues = json_decode($result->output(), true);
        if (! is_array($issues)) {
            throw new TesseraException('The tessera command printed something that is not a list of issues.');
        }

        return $issues;
    }
}
