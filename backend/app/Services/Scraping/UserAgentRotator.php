<?php

namespace App\Services\Scraping;

use Illuminate\Container\Attributes\Config;
use Illuminate\Support\Arr;

class UserAgentRotator
{
    public function __construct(
        #[Config('scraping.user_agents')]
        private readonly array $userAgents,
    ) {}

    public function random(): string
    {
        return Arr::random($this->userAgents);
    }
}
