import type { ReactNode } from "react";

import { NavigationBar } from "@components/NavigationBar";
import { useWindowSize } from "@hooks/useWindowSize";

import { useLayoutContext } from "./LayoutContext";

const Layout = ({ children }: { children: ReactNode }) => {
  const { hideNavigationBar } = useLayoutContext();

  const { elementSize } = useWindowSize(".navigation-bar");

  const navBarH = !hideNavigationBar ? elementSize.height || 0 : 0;

  return (
    <div className="h-svh w-full overflow-hidden">
      <NavigationBar />
      <main className="w-full" style={{ height: `calc(100% - ${navBarH}px)` }}>
        {children}
      </main>
    </div>
  );
};

export { Layout };
