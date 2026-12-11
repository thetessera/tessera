<?php

namespace Tessera\Laravel\Tests;

use Illuminate\Support\Facades\Validator;
use Orchestra\Testbench\TestCase;
use Tessera\Laravel\Tessera;
use Tessera\Laravel\TesseraException;
use Tessera\Laravel\TesseraPage;
use Tessera\Laravel\TesseraServiceProvider;

class TesseraPageTest extends TestCase
{
    private const EXAMPLE = __DIR__.'/../../examples/profile/';

    protected function getPackageProviders($app): array
    {
        return [TesseraServiceProvider::class];
    }

    protected function defineEnvironment($app): void
    {
        $app['config']->set('tessera.binary', realpath(__DIR__.'/../'.env('TESSERA_BINARY')) ?: env('TESSERA_BINARY'));
        $app['config']->set('tessera.schemas', ['profile' => self::EXAMPLE.'schema.json']);
    }

    private function check(mixed $page): \Illuminate\Validation\Validator
    {
        return Validator::make(['page' => $page], ['page' => ['required', new TesseraPage('profile')]]);
    }

    public function test_a_valid_page_passes(): void
    {
        $this->assertTrue($this->check(file_get_contents(self::EXAMPLE.'page.json'))->passes());
    }

    public function test_each_problem_is_an_error_on_the_field(): void
    {
        $validator = $this->check(file_get_contents(self::EXAMPLE.'invalid/javascript-url.json'));

        $this->assertTrue($validator->fails());
        $this->assertSame(
            ['root.slots.content[1].props.items[0].href: protocol "javascript" is not one of https, mailto'],
            $validator->errors()->get('page'),
        );
    }

    public function test_broken_json_is_an_error_not_an_exception(): void
    {
        $this->assertTrue($this->check('{')->fails());
    }

    public function test_a_decoded_array_is_refused(): void
    {
        $validator = $this->check(json_decode(file_get_contents(self::EXAMPLE.'page.json'), true));

        $this->assertSame(['The page must be the page as JSON text.'], $validator->errors()->get('page'));
    }

    public function test_the_service_returns_the_issues(): void
    {
        $issues = app(Tessera::class)->validate('profile', file_get_contents(self::EXAMPLE.'invalid/unknown-block.json'));

        $this->assertNotEmpty($issues);
        $this->assertArrayHasKey('code', $issues[0]);
    }

    public function test_an_unknown_schema_is_a_server_error(): void
    {
        $this->expectException(TesseraException::class);
        $this->expectExceptionMessage('Unknown Tessera schema "blog"');

        app(Tessera::class)->validate('blog', '{}');
    }

    public function test_a_broken_schema_file_is_a_server_error(): void
    {
        config()->set('tessera.schemas', ['profile' => self::EXAMPLE.'page.json']);
        $this->app->forgetInstance(Tessera::class);

        $this->expectException(TesseraException::class);
        $this->expectExceptionMessage('schema');

        app(Tessera::class)->validate('profile', '{}');
    }

    public function test_a_missing_command_is_a_server_error(): void
    {
        config()->set('tessera.binary', '/nowhere/tessera');
        $this->app->forgetInstance(Tessera::class);

        $this->expectException(TesseraException::class);

        app(Tessera::class)->validate('profile', '{}');
    }
}
