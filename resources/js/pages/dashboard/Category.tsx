import { DashboardLayout } from "@/components/dashboard/Layout";

const imageURL =
  "https://mamp.one/wp-content/uploads/2024/09/image-resources2.jpg";

export default function CategoryPage({ categories }: { categories: any }) {
  console.log({ categories });

  const handleCreateNewCategory = () => {
    console.log("Hello World");
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="bg-neutral-200/50 px-10 py-20 rounded-2xl">
        <button
          onClick={handleCreateNewCategory}
          className="bg-blue-800 py-2 px-3 rounded-lg text-neutral-100 hover:bg-blue-900 transition cursor-pointer ring ring-blue-700"
        >
          Create Category
        </button>
      </div>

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
