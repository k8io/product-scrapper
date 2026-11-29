<?php

namespace App\Http\Controllers;

use App\Models\Product;
use Illuminate\Http\Resources\Json\ResourceCollection;

class ProductController extends Controller
{
    public function index(): ResourceCollection
    {
        return Product::query()
            ->latest()
            ->latest('id')
            ->get()
            ->toResourceCollection();
    }
}
