import type { ReactNode } from "react";
import type { Teleporter } from "react-teleporter";

export type PageLayoutProps = {
  className?: string;
  children: ReactNode;
  sidebar?: boolean;
};

export type PageLayoutScrollableProps = PageLayoutProps & {
  isLoading?: boolean;
  loadingText?: string;
  isEmpty?: boolean;
  emptyTitle?: string;
  emptyText?: string;
  emptyIcon?: ReactNode;
  isError?: boolean;
  errorTitle?: string;
  errorText?: string;
  errorIcon?: ReactNode;
};

export type LayoutContextType = {
  NavigationBarTeleport: Teleporter;
  newNavigationBar: ReactNode | null;
  hideNavigationBar: boolean;
  setNewNavigationBar: (content: ReactNode | null) => void;
  setHideNavigationBar: (value: boolean) => void;
};
