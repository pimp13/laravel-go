import { useForm, Head } from "@inertiajs/react";

interface Auth {
  created_at: string;
  email: string;
  id: number;
  name: string;
  updated_at: string;
}

type Props = {
  auth: Auth;
  categories: any;
};

export default function Dashboard({ auth, categories }: Props) {
  const { post, processing } = useForm({});

  const handleLogout = (e: any) => {
    e.preventDefault();
    post("/logout", {
      // پس از خروج، اینرشیا به‌طور خودکار ریدایرکت بک‌اند را دنبال می‌کند
    });
  };

  return (
    <>
      <Head title="داشبورد" />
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
                <span className="text-gray-700 ml-4">
                  سلام، {auth?.name || auth?.email || "کاربر"}!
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
          <div className="rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-gray-700 dark:bg-gray-900 flex flex-col gap-2">
            <h6 className="mb-3 text-sm font-semibold text-gray-700 dark:text-gray-200">
              User Information
            </h6>

            <pre className="overflow-x-auto rounded-lg bg-gray-950 p-4 text-sm leading-6 text-green-400">
              <code>{JSON.stringify(auth, null, 2)}</code>
            </pre>

            <pre className="overflow-x-auto rounded-lg bg-gray-950 p-4 text-sm leading-6 text-green-400">
              <code>{JSON.stringify(categories, null, 2)}</code>
            </pre>
          </div>

          <div className="px-4 py-6 sm:px-0">
            <div className="border-4 border-dashed border-gray-200 rounded-lg h-96 flex items-center justify-center">
              <p className="text-gray-500 text-lg">
                محتوای داشبورد شما در اینجا قرار می‌گیرد.
              </p>
            </div>
          </div>
        </main>
      </div>
    </>
  );
}
