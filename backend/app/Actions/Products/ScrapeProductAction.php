<?php

namespace App\Actions\Products;

use App\Models\Product;
use App\Services\Scraping\ProductScraper;
use Closure;
use RuntimeException;

class ScrapeProductAction
{
    public function __construct(
        private readonly ProductScraper $scraper,
    ) {}

    public function execute(string $url, ?Closure $onAttempt = null): Product
    {
        $url = $this->canonicalUrl($url);
        $data = $this->scraper->scrape($url, $onAttempt);
        $hash = hash('sha256', $url);

        Product::upsert([
            [
                'source_url' => $url,
                'source_hash' => $hash,
                'title' => $data->title,
                'price' => $data->price,
                'image_url' => $data->imageUrl,
            ],
        ], uniqueBy: ['source_hash'], update: ['title', 'price', 'image_url']);

        return Product::firstWhere('source_hash', $hash);
    }

    // Different links to the same product become one URL: https://www.amazon.com/dp/<ASIN>
    private function canonicalUrl(string $url): string
    {
        $pattern = '~^https?://(?:www\.)?(amazon\.[a-z.]+)/(?:[^?#]*/)?(?:dp|gp/product)/([a-z0-9]{10})(?=[/?#]|$)~i';

        if (! preg_match($pattern, $url, $matches)) {
            throw new RuntimeException('The URL is not an Amazon product page.');
        }

        return 'https://www.'.strtolower($matches[1]).'/dp/'.strtoupper($matches[2]);
    }
}
