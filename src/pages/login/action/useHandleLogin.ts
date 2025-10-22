import type { FormEvent } from "react";
import { useLocation, useNavigate } from "react-router";

import { useAuth } from "@components/Auth";

const useHandleLogin = () => {
  const { login, isLoginLoading } = useAuth();
  const { state: locationState } = useLocation();
  const navigate = useNavigate();

  const onLoginSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    const form = new FormData(e.currentTarget);

    if (
      await login(form.get("email") as string, form.get("password") as string)
    ) {
      if (locationState) {
        const { from } = locationState;
        navigate(`${from.pathname}${from.search}`, { replace: true });
      } else navigate("/", { replace: true });
    }
  };

  return {
    onLoginSubmit,
    isLoginLoading
  };
};

export { useHandleLogin };
