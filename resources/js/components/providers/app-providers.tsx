import { TooltipProvider } from "@/components/ui/tooltip";
import { Toaster } from "@/components/ui/sonner";
import { QueryProvider } from "@/components/providers/query-provider";
import { ThemeProvider } from "./theme-provider";

export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <ThemeProvider defaultTheme="system" storageKey="go-laravel-theme">
      <QueryProvider>
        <TooltipProvider delay={200}>
          {children}
          <Toaster
            richColors
            position="top-center"
            // closeButton
            duration={4000}
          />
        </TooltipProvider>
      </QueryProvider>
    </ThemeProvider>
  );
}
