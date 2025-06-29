import { BrowserRouter, Routes } from "react-router";

import { Layout } from "@components/Layout";
import { useHomeRoutes } from "@pages/home";

const Navigations = () => {
  const homeRoutes = useHomeRoutes();

  return (
    <BrowserRouter>
      <Layout>
        <Routes>{homeRoutes}</Routes>
      </Layout>
    </BrowserRouter>
  );
};

export { Navigations };
