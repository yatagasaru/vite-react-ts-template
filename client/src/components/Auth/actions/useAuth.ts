import { useState } from "react";
import { ClientResponseError } from "pocketbase";

import { pb } from "@utils/pb";

import { useAuthContext } from "../AuthContext";

const useAuth = () => {
  const { user, authLoading } = useAuthContext();

  const [isLoginLoading, setIsLoginLoading] = useState(false);
  const [isLogoutLoading, setIsLogoutLoading] = useState(false);
  const [loginError, setLoginError] = useState("");

  const login = async (email: string, password: string) => {
    try {
      setIsLoginLoading(true);
      setLoginError("");

      await pb.collection("_superusers").authWithPassword(email, password);

      return Promise.resolve(true);
    } catch (error) {
      if (error instanceof ClientResponseError) {
        setLoginError(error.response.message);
      } else {
        setLoginError(JSON.stringify(error));
      }

      return Promise.resolve(false);
    } finally {
      setIsLoginLoading(false);
    }
  };

  const relog = async () => {
    return await pb.collection("_superusers").authRefresh();
  };

  const logout = () => {
    setIsLogoutLoading(true);
    pb.authStore.clear();
  };

  return {
    login,
    logout,
    relog,
    user,
    authLoading,
    isLoginLoading,
    isLogoutLoading,
    loginError
  };
};

export { useAuth };
