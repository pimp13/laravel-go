import { useForm, Link, Head } from "@inertiajs/react";

export default function Login() {
  const { data, setData, post, processing, errors, reset } = useForm({
    email: "",
    password: "",
    remember: false,
  });

  const submit = (e: any) => {
    e.preventDefault();
    post("/login", {
      onFinish: () => reset("password"), // پاک کردن فیلد پسورد پس از ارسال (موفق یا ناموفق)
    });
  };

  return (
    <>
      <Head title="ورود به حساب کاربری" />
      <div className="min-h-screen flex items-center justify-center bg-gray-100 py-12 px-4 sm:px-6 lg:px-8">
        <div className="max-w-md w-full space-y-8 bg-white p-8 rounded-lg shadow-md">
          <div>
            <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
              ورود به حساب کاربری
            </h2>
          </div>
          <form className="mt-8 space-y-6" onSubmit={submit}>
            {/* فیلد ایمیل */}
            <div>
              <label
                htmlFor="email"
                className="block text-sm font-medium text-gray-700"
              >
                ایمیل
              </label>
              <input
                id="email"
                type="email"
                required
                className="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                value={data.email}
                onChange={(e) => setData("email", e.target.value)}
              />
              {errors.email && (
                <p className="mt-1 text-sm text-red-600">{errors.email}</p>
              )}
            </div>

            {/* فیلد رمز عبور */}
            <div>
              <label
                htmlFor="password"
                className="block text-sm font-medium text-gray-700"
              >
                رمز عبور
              </label>
              <input
                id="password"
                type="password"
                required
                className="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                value={data.password}
                onChange={(e) => setData("password", e.target.value)}
              />
              {errors.password && (
                <p className="mt-1 text-sm text-red-600">{errors.password}</p>
              )}
            </div>

            {/* چک‌باکس مرا به خاطر بسپار */}
            <div className="flex items-center justify-between">
              <div className="flex items-center">
                <input
                  id="remember"
                  type="checkbox"
                  className="h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded transition"
                  checked={data.remember}
                  onChange={(e) => setData("remember", e.target.checked)}
                />
                <label
                  htmlFor="remember"
                  className="ml-2 block text-sm text-gray-900"
                >
                  مرا به خاطر بسپار
                </label>
              </div>
            </div>

            {/* دکمه ارسال */}
            <div className="flex flex-col gap-2">
              <button
                type="submit"
                disabled={processing}
                className="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 transition cursor-pointer"
              >
                {processing ? "در حال ورود..." : "ورود"}
              </button>
            </div>

            {/* لینک ثبت‌نام */}
            <div className="text-sm text-center">
              <Link
                href="/register"
                className="font-medium text-indigo-600 hover:text-indigo-500"
              >
                حساب کاربری ندارید؟ ثبت‌نام کنید
              </Link>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <button
                type="submit"
                onClick={() =>
                  (window.location.href =
                    "http://localhost:8000/api/auth/login?return_to=/dashboard")
                }
                className="group relative w-full flex justify-center py-2 px-4 border border-mist-700 text-sm font-medium rounded-md text-neutral-900 bg-neutral-50 hover:bg-neutral-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 transition cursor-pointer"
              >
                Login with SSO
              </button>

              <button
                type="submit"
                onClick={() =>
                  (window.location.href =
                    "http://localhost:8000/api/auth/login?return_to=/dashboard")
                }
                className="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 transition cursor-pointer"
              >
                Login with SSO
              </button>
            </div>
          </form>
        </div>
      </div>
    </>
  );
}
