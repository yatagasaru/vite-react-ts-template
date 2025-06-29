import { Route } from "react-router";

import { ProtectedRoute } from "@components/Routes";

import { HomePage } from "./HomePage";

const useHomeRoutes = () => {
  return (
    <Route path="/" element={<ProtectedRoute />}>
      <Route index element={<HomePage />} />
    </Route>
  );
};

export { useHomeRoutes };
