<?php

namespace App\Console\Commands;

use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;

#[Signature('cmd:wrk')]
#[Description('Command description')]
class WorkCommand extends Command
{
    /**
     * Execute the console command.
     */
    public function handle(): int
    {
        $result = $this->normalizeUrl('https://amazon.com/some/url?staff=thing&hello=1');

        $this->info($result);

        return self::SUCCESS;
    }

    private function normalizeUrl(string $url): string
    {
        $url = trim($url);
        $parts = parse_url($url);

        if (! filter_var($url, FILTER_VALIDATE_URL) || ! isset($parts['scheme'], $parts['host'])) {
            $this->error('The given value is not a valid URL.');
        }

        $scheme = strtolower($parts['scheme']);
        $query = isset($parts['query']) ? '?'.$parts['query'] : '';

        return $scheme.'://'.strtolower($parts['host']).($parts['path'] ?? '/').$query;
    }
}
