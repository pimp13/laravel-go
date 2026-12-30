import { ReactNode } from "react";

type MainLayoutProps = {
  children: Readonly<ReactNode>;
};

export function MainLayout({ children }: MainLayoutProps) {
  console.log("Hello wrld main layout");
  return (
    <section className="min-h-full flex flex-col bg-background font-sans text-foreground">
      {children}
    </section>
  );
}
