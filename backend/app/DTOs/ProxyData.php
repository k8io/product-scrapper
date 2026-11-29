<?php

namespace App\DTOs;

final readonly class ProxyData
{
    public function __construct(
        public string $id,
        public string $url,
    ) {}
}
