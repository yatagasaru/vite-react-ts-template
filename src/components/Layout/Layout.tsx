import type { ReactNode } from "react";

import { useAuth } from "@components/Auth";
import { NavigationBar } from "@components/NavigationBar";
import { useWindowSize } from "@hooks/useWindowSize";

const Layout = ({ children }: { children: ReactNode }) => {
  const { user } = useAuth();

  const { elementSize } = useWindowSize(".navigation-bar");

  const navBarH = elementSize.height || 0;

  return (
    <div className="h-svh w-full overflow-hidden">
      {user?.id ? <NavigationBar /> : null}
      <main className="w-full" style={{ height: `calc(100% - ${navBarH}px)` }}>
        {children}
      </main>
    </div>
  );
};

export { Layout };
