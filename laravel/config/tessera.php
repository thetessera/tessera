<?php

return [
    // The tessera command. Build it with `make -C core cli`, or download it from the releases.
    'binary' => env('TESSERA_BINARY', 'tessera'),

    // Seconds to wait for the command before giving up.
    'timeout' => 5,

    // Schemas by name: new TesseraPage('profile') checks against the "profile" file.
    'schemas' => [
        // 'profile' => resource_path('tessera/profile.json'),
    ],
];
