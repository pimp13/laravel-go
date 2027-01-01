import { ReactNode } from "react";
import { AppProviders } from "../providers/app-providers";

type MainLayoutProps = {
  children: Readonly<ReactNode>;
};

export function MainLayout({ children }: MainLayoutProps) {
  console.log("Hello wrld main layout");
  return (
    <div className="h-full antialiased">
      <section className="min-h-full flex flex-col bg-background font-sans text-foreground">
        <AppProviders>{children}</AppProviders>
      </section>
    </div>
  );
}
