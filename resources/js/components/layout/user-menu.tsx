import { LayoutDashboardIcon, LogOutIcon, UserIcon } from "lucide-react";
import { mediaURL } from "@/lib/api";
// import { useCurrentUser } from "@/features/auth/hooks/use-current-user";
// import { useLogout } from "@/features/auth/hooks/use-logout";
// import { profilePath } from "@/features/profile/types";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { Link, useForm } from "@inertiajs/react";
import { useCurrentUser } from "@/hooks/use-current-user";

function getInitials(name: string) {
  return name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("");
}

export function UserMenu() {
  const { post, processing } = useForm({});
  const { data: userData, isLoading } = useCurrentUser();

  if (isLoading) {
    return <Skeleton className="size-8 rounded-full" />;
  }

  if (!userData || !userData.user) {
    return (
      <Button variant="outline" size="sm" render={<Link href="/login" />}>
        Sign in
      </Button>
    );
  }

  const handleLogout = (e: any) => {
    e.preventDefault();
    post("/logout", {
      // پس از خروج، اینرشیا به‌طور خودکار ریدایرکت بک‌اند را دنبال می‌کند
    });
  };

  const user = userData.user;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="ghost" size="icon" className="rounded-full" />}
      >
        <Avatar size="lg">
          {/* {user.avatar ? (
            <AvatarImage src={mediaURL(user.avatar)} alt={user.name} />
          ) : null} */}
          <AvatarFallback>{getInitials(user.name)}</AvatarFallback>
        </Avatar>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel className="font-normal">
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-medium">{user.name}</span>
              <span className="text-xs text-muted-foreground">
                {/* {user.username ? `@${user.username}` : user.email} */}
                {user.email}
              </span>
            </div>
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem render={<Link href={`/@/${user.name}`} />}>
            <UserIcon />
            Profile
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link href="/dashboard" />}>
            <LayoutDashboardIcon />
            Dashboard
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem
            variant="destructive"
            disabled={processing}
            onClick={handleLogout}
          >
            <LogOutIcon />
            {processing ? "Signing out..." : "Sign out"}
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
