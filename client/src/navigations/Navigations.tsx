import { BrowserRouter, Routes } from "react-router";

import { Layout } from "@components/Layout";
import { useHomeRoutes } from "@pages/home";
import { useLoginRoutes } from "@pages/login";

const Navigations = () => {
  const homeRoutes = useHomeRoutes();
  const loginRoutes = useLoginRoutes();

  return (
    <BrowserRouter>
      <Layout>
        <Routes>
          {homeRoutes}
          {loginRoutes}
        </Routes>
      </Layout>
    </BrowserRouter>
  );
};

export { Navigations };
