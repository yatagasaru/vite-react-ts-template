import { Navigate, Outlet, useLocation } from "react-router";

import { useAuth } from "@components/Auth";

const ProtectedRoute = () => {
  const { user, authLoading } = useAuth();
  const location = useLocation();

  if (!user && !authLoading) {
    return (
      <Navigate
        to={{ pathname: "/login" }}
        state={{ from: location }}
        replace
      />
    );
  }

  return <Outlet />;
};

export { ProtectedRoute };
