import { MainLayout } from "@/components/layout/main-layout";
import { DashboardLayout } from "./dashboard/layout";

export default function AboutPage({ testProp }: { testProp: string }) {
  return (
    <div>
      <h1>Hello this is about page</h1>

      <h2>I love Golang And Laravel</h2>

      <h2>
        Prop: <strong className="text-amber-950">{testProp}</strong>
      </h2>
    </div>
  );
}

AboutPage.layout = [MainLayout, DashboardLayout];
