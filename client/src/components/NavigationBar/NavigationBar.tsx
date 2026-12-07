import { Activity } from "react";

import { useAuth } from "@components/Auth";
import { useLayoutContext } from "@components/Layout";

import { DefaultNavigationBar } from "./DefaultNavigationBar";

const NavigationBar = () => {
  const { NavigationBarTeleport, newNavigationBar, hideNavigationBar } =
    useLayoutContext();
  const { user } = useAuth();

  if (user?.id) {
    return (
      <>
        <Activity
          mode={!hideNavigationBar && !newNavigationBar ? "visible" : "hidden"}
        >
          <DefaultNavigationBar user={user} />
        </Activity>
        <Activity
          mode={!hideNavigationBar && newNavigationBar ? "visible" : "hidden"}
        >
          <NavigationBarTeleport.Target />
        </Activity>
      </>
    );
  }

  return null;
};

export { NavigationBar };
