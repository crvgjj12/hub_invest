import { Navigate, Outlet, useLocation } from "react-router";
import { LoadingSkeleton } from "@/components/ui/StateViews";
import { useAuth } from "@/contexts/auth";

export function RequireAuth() {
  const { status } = useAuth();
  const location = useLocation();

  if (status === "booting") {
    return (
      <div className="mx-auto max-w-md p-6">
        <LoadingSkeleton lines={4} label="Verificando sessão" />
      </div>
    );
  }

  if (status !== "authenticated") {
    const from = `${location.pathname}${location.search}`;
    return <Navigate to="/login" state={{ from }} replace />;
  }

  return <Outlet />;
}
