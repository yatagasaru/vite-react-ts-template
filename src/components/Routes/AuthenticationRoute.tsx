import { Navigate, Outlet } from "react-router";

import { useAuth } from "@components/Auth";

const AuthenticationRoute = () => {
  const { user } = useAuth();

  if (user) {
    return <Navigate to={{ pathname: "/" }} replace />;
  }

  return <Outlet />;
};

export { AuthenticationRoute };
