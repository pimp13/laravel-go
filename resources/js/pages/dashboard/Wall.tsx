import { MainLayout } from "@/components/layout/main-layout";
import { useForm, Head, usePage } from "@inertiajs/react";
import { useEffect, useState } from "react";
import { DashboardLayout } from "./layout";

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
  cardText: string;
};

export default function Dashboard({ cardText, userSession }: any) {
  console.log({ cardText, userSession });
  const [show, setShow] = useState<boolean>(true);
  const { post, processing } = useForm({});
  const { flash } = usePage();

  useEffect(() => {
    fetch("http://localhost:8000/api/auth/me", {
      method: "GET",
      credentials: "include",
    })
      .then((res) => res.json())
      .then((data) => console.log(data))
      .catch(console.log);
  }, []);

  const msgFromGo = flash.message;
  console.log(msgFromGo);

  const handleLogout = (e: any) => {
    e.preventDefault();
    post("/logout", {
      // پس از خروج، اینرشیا به‌طور خودکار ریدایرکت بک‌اند را دنبال می‌کند
    });
  };

  const handleLogoutSSO = () => {
    fetch("http://localhost:8000/api/auth/logout", {
      method: "POST",
      credentials: "include",
    })
      .then((res) => res.json())
      .then((data) => console.log(data))
      .catch((err) => console.log("err", err));
  };

  return (
    <>
      <Head title="داشبورد" />
      <div className="rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-gray-700 dark:bg-gray-900 flex flex-col gap-2">
        <h6 className="mb-3 text-sm font-semibold text-gray-700 dark:text-gray-200">
          User Information
        </h6>

        <pre className="overflow-x-auto rounded-lg bg-gray-950 p-4 text-sm leading-6 text-green-400">
          {/* <code>{JSON.stringify(auth, null, 2)}</code> */}
        </pre>

        <pre className="overflow-x-auto rounded-lg bg-gray-950 p-4 text-sm leading-6 text-green-400">
          {/* <code>{JSON.stringify(categories, null, 2)}</code> */}
        </pre>
      </div>

      <div className="px-4 py-6 sm:px-0">
        <div className="border-4 border-dashed border-gray-200 rounded-lg h-96 flex items-center justify-center">
          <p className="text-gray-500 text-lg">
            محتوای داشبورد شما در اینجا قرار می‌گیرد.
          </p>
        </div>
      </div>

      <div>
        <button
          onClick={handleLogoutSSO}
          className="bg-blue-500 px-3.5 py-2.5 text-neutral-50 rounded-lg"
        >
          click me
        </button>

        <button
          className="bg-red-500 text-white"
          onClick={() => {
            console.log("Hello");
          }}
        >
          Click me2
        </button>
      </div>
    </>
  );
}

Dashboard.layout = [MainLayout, DashboardLayout];
