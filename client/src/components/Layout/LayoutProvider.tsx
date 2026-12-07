import { useState } from "react";
import { createTeleporter } from "react-teleporter";
import type { ReactNode } from "react";

import { LayoutContext } from "./LayoutContext";

type LayoutProviderProps = {
  children: ReactNode;
};

const LayoutProvider = ({ children }: LayoutProviderProps) => {
  const [newNavigationBar, setNewNavigationBar] = useState<ReactNode | null>(
    null
  );
  const [hideNavigationBar, setHideNavigationBar] = useState(false);
  const [NavigationBarTeleport] = useState(() => createTeleporter());

  return (
    <LayoutContext.Provider
      value={{
        NavigationBarTeleport,
        newNavigationBar,
        hideNavigationBar,
        setNewNavigationBar,
        setHideNavigationBar
      }}
    >
      {children}
    </LayoutContext.Provider>
  );
};

export { LayoutProvider };
