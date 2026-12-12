import { Link, useForm, usePage } from "@inertiajs/react";
import { BoxDashedIcon } from "lucide-react";
import React from "react";

interface Auth {
  created_at: string;
  email: string;
  id: number;
  name: string;
  updated_at: string;
}

type Props = {
  children: Readonly<React.ReactNode>;
};

const menus = [
  {
    label: "داشبورد",
    href: "/dashboard",
    icon: BoxDashedIcon,
  },
  {
    label: "درباره ی ما",
    href: "/about",
    icon: BoxDashedIcon,
  },
  {
    label: "دسته بندی",
    href: "/dashboard/category",
    icon: BoxDashedIcon,
  },
];

export function DashboardLayout({ children }: Props) {
  const { auth } = usePage().props;
  const { url } = usePage();
  const { post, processing } = useForm({});

  const handleLogout = (e: any) => {
    e.preventDefault();
    post("/logout", {
      // پس از خروج، اینرشیا به‌طور خودکار ریدایرکت بک‌اند را دنبال می‌کند
    });
  };

  return (
    <>
      <div className="min-h-screen bg-gray-100">
        {/* هدر ساده */}
        <nav className="bg-white shadow-sm">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div className="flex justify-between h-16">
              <div className="flex items-center">
                <span className="text-xl font-bold text-gray-800">
                  پنل مدیریت
                </span>
              </div>

              <div className="flex items-center">
                <ul className="flex items-center gap-4">
                  {menus.map((menu) => {
                    const Icon = menu.icon;
                    const active = url === menu.href;
                    return (
                      <li key={menu.href}>
                        <Link
                          className={`flex items-center gap-1 hover:text-neutral-500 transition text-sm ${active && "text-red-500"}`}
                          href={menu.href}
                        >
                          <span>{menu.label}</span>
                          <Icon className="size-3 text-neutral-400" />
                        </Link>
                      </li>
                    );
                  })}
                </ul>

                <span className="text-gray-700 ml-4">
                  سلام،{" "}
                  {(auth as Auth)?.name || (auth as Auth)?.email || "کاربر"}!
                </span>
                <button
                  onClick={handleLogout}
                  disabled={processing}
                  className="ml-4 px-4 py-2 text-sm font-medium text-white bg-red-600 rounded-md hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 disabled:opacity-50"
                >
                  {processing ? "در حال خروج..." : "خروج"}
                </button>
              </div>
            </div>
          </div>
        </nav>

        {/* محتوای اصلی */}
        <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
          {children}
        </main>
      </div>
    </>
  );
}
