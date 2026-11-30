import { Products } from "./products";

export default function ProductsPage() {
  return (
    <main className="mx-auto w-full max-w-6xl p-8">
      <h1 className="mb-8 text-2xl font-semibold">Products</h1>
      <Products />
    </main>
  );
}
