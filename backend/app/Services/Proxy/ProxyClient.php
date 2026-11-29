<?php

namespace App\Services\Proxy;

use App\DTOs\ProxyData;
use Illuminate\Container\Attributes\Config;
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Support\Facades\Http;
use RuntimeException;

class ProxyClient
{
    public function __construct(
        #[Config('proxy.url')] private readonly string $baseUrl,
        #[Config('proxy.timeout')] private readonly int $timeout,
    ) {}

    public function acquire(): ProxyData
    {
        $response = $this->request()->post('/api/proxies/acquire');

        if ($response->status() === 503) {
            throw new RuntimeException('No proxies are currently available.');
        }

        $response->throw();

        return new ProxyData($response->json('id'), $response->json('url'));
    }

    public function report(string $id, string $reason): void
    {
        $this->request()
            ->post('/api/proxies/report', ['proxy_id' => $id, 'reason' => $reason])
            ->throw();
    }

    private function request(): PendingRequest
    {
        return Http::baseUrl($this->baseUrl)
            ->timeout($this->timeout)
            ->acceptJson();
    }
}
