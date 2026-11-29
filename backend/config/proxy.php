<?php

return [

    /*
    |--------------------------------------------------------------------------
    | Proxy Service
    |--------------------------------------------------------------------------
    |
    | The Go service that manages the proxy pool. Laravel only acquires
    | proxies and reports failed ones; rotation and cooldown live there.
    |
    */

    'url' => env('PROXY_SERVICE_URL', 'http://localhost:8080'),

    'timeout' => (int) env('PROXY_SERVICE_TIMEOUT', 2),

];
