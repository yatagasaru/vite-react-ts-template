import { type ReactNode, useMemo, useState } from "react";
import type { RecordModel } from "pocketbase";

import { pb } from "@utils/pb";
import { AuthContext } from "./AuthContext";
import Auth from "./Auth";

const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [user, setUser] = useState<RecordModel | null>(pb.authStore.record);
  const [authLoading, setAuthLoading] = useState(true);

  const value = useMemo(() => ({ user, authLoading }), [user, authLoading]);

  return (
    <AuthContext.Provider value={value}>
      <Auth setAuthLoading={setAuthLoading} setUser={setUser}>
        {children}
      </Auth>
    </AuthContext.Provider>
  );
};

export { AuthProvider };
