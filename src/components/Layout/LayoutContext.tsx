import { createContext, useContext } from "react";
import type { ReactNode } from "react";
import type { Teleporter } from "react-teleporter";

type LayoutContextType = {
  NavigationBarTeleport: Teleporter;
  newNavigationBar: ReactNode | null;
  hideNavigationBar: boolean;
  setNewNavigationBar: (content: ReactNode | null) => void;
  setHideNavigationBar: (value: boolean) => void;
};

const LayoutContext = createContext<LayoutContextType | null>(null);

export const useLayoutContext = () => {
  const context = useContext(LayoutContext);
  if (!context) {
    throw new Error("useLayoutContext must be used within a HeaderProvider");
  }
  return context;
};

export { LayoutContext };
