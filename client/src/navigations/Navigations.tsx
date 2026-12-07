import { BrowserRouter, Routes } from "react-router";

import { Layout, LayoutProvider } from "@components/Layout";
import { useHomeRoutes } from "@pages/home";
import { useLoginRoutes } from "@pages/login";

const Navigations = () => {
  const homeRoutes = useHomeRoutes();
  const loginRoutes = useLoginRoutes();

  return (
    <BrowserRouter>
      <LayoutProvider>
        <Layout>
          <Routes>
            {homeRoutes}
            {loginRoutes}
          </Routes>
        </Layout>
      </LayoutProvider>
    </BrowserRouter>
  );
};

export { Navigations };
