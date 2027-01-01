import { ApiError, apiFetchRaw } from "@/lib/api";
import { queryKeys } from "@/lib/query/keys";
import { useQuery } from "@tanstack/react-query";
import { toast } from "sonner";

export interface MeResponseFromGo {
  data: {
    user: UserSession;
  };
  appEnv: string;
  success: boolean;
  authenticated: boolean;
  message?: string;
}

export interface UserSession {
  id: string;
  sso_subject: string;
  email: string;
  name: string;
  role: string;
  permissions: string[];
  status: string;
}

const getMe = async () => {
  return apiFetchRaw<MeResponseFromGo>("/api/auth/me", { method: "GET" });
};

export function useCurrentUser() {
  return useQuery({
    queryKey: queryKeys.auth.me,
    queryFn: async () => {
      const response = await getMe();
      if (!response.authenticated)
        throw new Error(response?.message || "authenticated is required");
      if (!response.success)
        throw new Error(
          response?.message || "authenticated is required no success response",
        );
      return response.data ?? null;
    },
    retry: (failureCount, error) => {
      toast.error(error.message || "server error!");
      if (error instanceof ApiError && error.status === 401) return false;
      return failureCount < 1;
    },
  });
}
