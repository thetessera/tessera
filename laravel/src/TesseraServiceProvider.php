<?php

namespace Tessera\Laravel;

use Illuminate\Process\Factory as Process;
use Illuminate\Support\ServiceProvider;

class TesseraServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->mergeConfigFrom(__DIR__.'/../config/tessera.php', 'tessera');

        $this->app->singleton(Tessera::class, fn ($app) => new Tessera(
            $app->make(Process::class),
            $app['config']->get('tessera.binary'),
            $app['config']->get('tessera.schemas', []),
            (int) $app['config']->get('tessera.timeout', 5),
        ));
    }

    public function boot(): void
    {
        $this->publishes([__DIR__.'/../config/tessera.php' => config_path('tessera.php')], 'tessera-config');
    }
}
