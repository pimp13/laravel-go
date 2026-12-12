import { DashboardLayout } from "@/components/dashboard/Layout";

export default function CategoryPage({ categories }: { categories: any }) {
  console.log({ categories });
  return <div>Hello category</div>;
}

CategoryPage.layout = (page: any) => <DashboardLayout>{page}</DashboardLayout>;
