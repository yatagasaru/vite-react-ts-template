import { Button } from "@ui/button";
import { PageLayout, PageLayoutScrollable } from "@components/Layout";
import { useAuth } from "@components/Auth";

import { Greetings } from "./components";

const HomePage = () => {
  const { logout } = useAuth();

  return (
    <PageLayout>
      <PageLayoutScrollable>
        <div>Home Page</div>
        <Greetings name="ga" />
        <Button onClick={logout}>Logout</Button>
      </PageLayoutScrollable>
    </PageLayout>
  );
};

export { HomePage };
