<?php

namespace App\DTOs;

final readonly class ProductData
{
    public function __construct(
        public string $title,
        public string $price,
        public ?string $imageUrl,
    ) {}
}
