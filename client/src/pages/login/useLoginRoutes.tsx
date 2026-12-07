import { Route } from "react-router";

import { AuthenticationRoute } from "@components/Routes";

import { LoginPage } from "./LoginPage";

const useLoginRoutes = () => {
  return (
    <Route path="/login" element={<AuthenticationRoute />}>
      <Route index element={<LoginPage />} />
    </Route>
  );
};

export { useLoginRoutes };
