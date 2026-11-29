<?php

namespace App\Console\Commands;

use App\Actions\Products\ScrapeProductAction;
use Exception;
use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;

#[Signature('products:scrape {urls* : One or more Amazon product page URLs}')]
#[Description('Scrape Amazon product pages and store their title, price and image')]
class ScrapeProductCommand extends Command
{
    public function handle(ScrapeProductAction $scrapeProduct): int
    {
        $failed = 0;

        foreach ($this->argument('urls') as $url) {
            try {
                $product = $scrapeProduct->execute($url);

                $this->info("#{$product->id} {$product->title} — {$product->price}");
            } catch (Exception $exception) {
                $failed++;

                $this->error("{$url}: {$exception->getMessage()}");
            }
        }

        return $failed === 0 ? self::SUCCESS : self::FAILURE;
    }
}
