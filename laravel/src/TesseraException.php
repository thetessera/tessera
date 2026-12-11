<?php

namespace Tessera\Laravel;

use RuntimeException;

/**
 * Something is wrong on the server's side: the command, the configuration or a
 * schema. It is not about the page, so it is not shown to the user as a
 * validation error.
 */
class TesseraException extends RuntimeException
{
}
