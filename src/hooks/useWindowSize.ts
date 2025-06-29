import { useEffect, useState } from "react";

type WindowSize = {
  width?: number;
  height?: number;
};

const useWindowSize = (extraElement?: string) => {
  const [windowSize, setWindowSize] = useState<WindowSize>({
    width: undefined,
    height: undefined,
  });
  const [elementSize, setElementSize] = useState<WindowSize>({
    width: undefined,
    height: undefined,
  });

  useEffect(() => {
    const onResize = () => {
      setWindowSize({
        width: window.innerWidth,
        height: window.innerHeight,
      });
      if (extraElement) {
        const el = document.querySelector(extraElement);
        if (el) {
          setElementSize({
            width: el.clientWidth,
            height: el.clientHeight,
          });
        }
      }
    };

    onResize();

    window.addEventListener("resize", onResize);

    return () => window.removeEventListener("resize", onResize);
  }, []);

  return {
    windowSize,
    elementSize,
  };
};

export { useWindowSize };
