"use client";

import Image from "next/image";
import useSWR from "swr";

type Product = {
  id: number;
  title: string;
  price: string;
  image_url: string | null;
  created_at: string;
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8000";

async function fetchProducts(url: string): Promise<Product[]> {
  const response = await fetch(url);
  if (!response.ok) throw new Error("Failed to load products");

  const { data } = await response.json();
  return data;
}

export function Products() {
  const { data: products, error, isLoading } = useSWR(
    `${API_URL}/api/products`,
    fetchProducts,
    { refreshInterval: 30_000 },
  );

  if (error) return <p className="text-red-600">Failed to load products.</p>;
  if (isLoading) return <p>Loading products...</p>;
  if (!products?.length) return <p>No products yet.</p>;

  return (
    <ul className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
      {products.map((product) => (
        <li key={product.id} className="flex flex-col rounded-lg border border-zinc-200 p-4">
          {product.image_url && (
            <Image
              src={product.image_url}
              alt={product.title}
              width={300}
              height={300}
              className="mx-auto h-48 w-auto object-contain"
            />
          )}
          <h2 className="mt-4 line-clamp-2 text-sm font-medium">{product.title}</h2>
          <p className="mt-auto pt-2 text-lg font-semibold">${product.price}</p>
        </li>
      ))}
    </ul>
  );
}
