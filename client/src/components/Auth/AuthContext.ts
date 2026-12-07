import { createContext, useContext } from "react";

import type { AuthProviderContext } from "./types";

export const AuthContext = createContext<AuthProviderContext | undefined>(
  undefined
);

export const useAuthContext = () => {
  const context = useContext(AuthContext);

  if (context === undefined) {
    throw new Error("Auth services must be used inside the Auth provider");
  }

  return context;
};
