import { MainLayout } from "@/components/layout/main-layout";
import { DashboardLayout } from "@/pages/dashboard/layout";

export default function ArticlePage() {
  return <div>Hello world</div>;
}

ArticlePage.layout = [MainLayout, DashboardLayout];
