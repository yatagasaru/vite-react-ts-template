import type { ReactNode } from "react";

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
  headerContent: ReactNode | null;
  hideNavigationBar: boolean;
  setHeaderContent: (content: ReactNode | null) => void;
  setHideNavigationBar: (value: boolean) => void;
};
