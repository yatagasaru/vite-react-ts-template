import type { ReactNode } from "react";

export type PageLayoutProps = {
  className?: string;
  children: ReactNode;
  sidebar?: boolean;
};

export type PageLayoutScrollableProps = PageLayoutProps & {
  isEmpty?: boolean;
  isLoading?: boolean;
  emptyTitle?: string;
  emptyText?: string;
  emptyIcon?: ReactNode;
};
