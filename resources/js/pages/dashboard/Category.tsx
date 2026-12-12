import { DashboardLayout } from "@/components/dashboard/Layout";

export default function CategoryPage({ categories }: { categories: any }) {
  console.log({ categories });
  return (
    <div className="flex flex-col gap-2">
      <div className="mb-4">
        <h1 className="text-xl underline">
          I LOVE <strong>GO</strong> AND <strong>TS</strong>
        </h1>
      </div>

      {categories.map((category: any) => (
        <div key={category.id}>
          <p>{category.title}</p>
          <p>{category?.description ?? ""}</p>
        </div>
      ))}
    </div>
  );
}

CategoryPage.layout = (page: any) => <DashboardLayout>{page}</DashboardLayout>;
