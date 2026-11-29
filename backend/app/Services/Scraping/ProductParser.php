<?php

namespace App\Services\Scraping;

use App\DTOs\ProductData;
use DOMDocument;
use DOMXPath;
use RuntimeException;

class ProductParser
{
    public function parse(string $html): ProductData
    {
        $document = new DOMDocument;
        libxml_use_internal_errors(true);
        $document->loadHTML('<?xml encoding="UTF-8">'.$html);

        $xpath = new DOMXPath($document);

        $title = trim($xpath->evaluate('string(//span[@id="productTitle"])'));
        $price = $xpath->evaluate('string(//div[@id="corePrice_feature_div"]//span[contains(@class, "a-offscreen")])');
        $price = str_replace(',', '', preg_replace('/[^\d.,]/', '', $price));
        $image = $xpath->evaluate('string(//img[@id="landingImage"]/@data-old-hires)')
            ?: $xpath->evaluate('string(//img[@id="landingImage"]/@src)');

        if ($title === '' || ! is_numeric($price)) {
            throw new RuntimeException('Product title or price was not found on the page.');
        }

        return new ProductData($title, $price, $image ?: null);
    }
}
