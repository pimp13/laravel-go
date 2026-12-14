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
      <div className="bg-neutral-200/50 px-10 py-20 rounded-2xl flex items-center gap-4">
        {/* <button
          onClick={handleCreateNewCategory}
          className="cursor-pointer rounded-lg bg-[#193680] px-4 sm:px-5 py-2 sm:py-2.5 text-sm font-medium text-white shadow-sm shadow-[#193680]/20 transition-all duration-200 ease-out hover:bg-[#132a63] hover:shadow-md hover:shadow-[#193680]/30 active:scale-95 disabled:cursor-not-allowed disabled:opacity-60 focus:outline-none focus:ring-2 focus:ring-[#193680]/40 focus:ring-offset-2"
        >
          Create Category
        </button> */}

        <button
          onClick={handleCreateNewCategory}
          className="bg-blue-900 px-4 sm:px-5 py-2 sm:py-2.5 text-sm font-medium rounded-lg text-white hover:bg-blue-800 transition cursor-pointer hover:shadow-md hover:shadow-blue-500/30 active:scale-95 disabled:cursor-not-allowed disabled:opacity-65 focus:outline-none focus:ring-2 focus:ring-blue-800/40 focus:ring-offset-2"
          // disabled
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
