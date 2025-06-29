import { PageLayout, PageLayoutScrollable } from "@components/Layout";
import { Greetings } from "./components";

const HomePage = () => {
  return (
    <PageLayout>
      <PageLayoutScrollable>
        <div>Home Page</div>
        <Greetings name="ga" />
      </PageLayoutScrollable>
    </PageLayout>
  );
};

export { HomePage };
