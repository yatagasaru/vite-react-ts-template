import { useCallback, useEffect, useRef } from "react";
import { jwtDecode } from "jwt-decode";
import { useInterval } from "usehooks-ts";

import pb from "@utils/pb";

import type { AuthProps } from "./types";

const Auth = (props: AuthProps) => {
  const { setUser, setAuthLoading, children } = props;

  const hasChecked = useRef(false);

  useEffect(() => {
    if (pb.authStore.isValid && !hasChecked.current) {
      hasChecked.current = true;
      check();
    }

    return pb.authStore.onChange((_, record) => {
      setUser(record);
    });
  }, []);

  const refresh = useCallback(async () => {
    if (!pb.authStore.isValid) return;

    try {
      const decoded = jwtDecode(pb.authStore.token);
      const tokenExpiration = decoded.exp!;
      const currentTime = Date.now() / 1000;
      const buffer = 300;

      if (tokenExpiration < currentTime + buffer) {
        await pb
          .collection("_superusers")
          .authRefresh({ requestKey: "su-refresh-auth" });
      }
    } catch {
      pb.authStore.clear();
    }
  }, []);

  const check = useCallback(async () => {
    try {
      await pb
        .collection("_superusers")
        .authRefresh({ requestKey: "su-refresh-auth" });
    } catch {
      pb.authStore.clear();
    } finally {
      setAuthLoading(false);
    }
  }, [setAuthLoading]);

  useInterval(refresh, pb.authStore.token ? 120000 : null);

  return children;
};

export default Auth;
