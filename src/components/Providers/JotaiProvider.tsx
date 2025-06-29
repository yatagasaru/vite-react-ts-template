import type { ReactNode } from "react";
import { Provider } from "jotai";
import { Outlet } from "react-router";

const JotaiProvider = ({ children }: { children?: ReactNode }) => {
  return <Provider>{children || <Outlet />}</Provider>;
};

export { JotaiProvider };
