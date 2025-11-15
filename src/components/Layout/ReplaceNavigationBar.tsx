import { cloneElement, isValidElement, useEffect } from "react";
import type { ReactNode, ReactElement } from "react";

import { cn } from "@utils/cn";

import { useLayoutContext } from "./LayoutContext";

type ReplaceNavigationBarProps = {
  children?: ReactNode;
  hideNavigationBar?: boolean;
};

const ReplaceNavigationBar = ({
  children,
  hideNavigationBar = false
}: ReplaceNavigationBarProps) => {
  const {
    setNewNavigationBar,
    setHideNavigationBar,
    newNavigationBar,
    NavigationBarTeleport
  } = useLayoutContext();

  useEffect(() => {
    if (
      children != null &&
      children !== false &&
      children !== undefined &&
      !hideNavigationBar
    ) {
      if (isValidElement(children)) {
        const element = children as ReactElement<{ className?: string }>;

        setNewNavigationBar(
          cloneElement(element, {
            className: cn(element.props.className, "navigation-bar")
          })
        );
      } else {
        setNewNavigationBar(<div className="navigation-bar">{children}</div>);
      }
    } else {
      setNewNavigationBar(null);
      setHideNavigationBar(hideNavigationBar);
    }

    return () => {
      setNewNavigationBar(null);
      setHideNavigationBar(false);
    };
  }, [children, hideNavigationBar, setNewNavigationBar, setHideNavigationBar]);

  return (
    <NavigationBarTeleport.Source>
      {newNavigationBar}
    </NavigationBarTeleport.Source>
  );
};

export { ReplaceNavigationBar };
