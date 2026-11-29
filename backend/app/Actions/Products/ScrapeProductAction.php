<?php

namespace App\Actions\Products;

use App\Models\Product;
use App\Services\Scraping\ProductScraper;
use Closure;

class ScrapeProductAction
{
    public function __construct(
        private readonly ProductScraper $scraper,
    ) {}

    public function execute(string $url, ?Closure $onAttempt = null): Product
    {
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
}
