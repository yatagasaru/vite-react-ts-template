import { ScrollArea } from "@ui/scroll-area";
import { cn } from "@utils/cn";

import type { PageLayoutProps, PageLayoutScrollableProps } from "./types";

const PageLayout = (props: PageLayoutProps) => {
  const { className, children } = props;

  return (
    <div
      className={cn(
        "container mx-auto max-w-screen-xl px-2 pt-2 flex flex-col h-full",
        className,
      )}
    >
      {children}
    </div>
  );
};

const PageLayoutScrollable = (props: PageLayoutScrollableProps) => {
  const { isEmpty, isLoading, emptyIcon, emptyTitle, emptyText, children } =
    props;

  if (isLoading) {
    return (
      <div className="h-full w-full flex justify-center items-center bg-neutrals-20">
        <div className="space-y-2">
          <img width={100} src="/assets/images/doggo-loading.gif" />
          <div className="text-center animate-pulse text-gray-400">
            Loading...
          </div>
        </div>
      </div>
    );
  }

  if (isEmpty === true) {
    return (
      <div className="h-full flex flex-col justify-center bg-neutrals-20 gap-y-2">
        <div className="w-full flex justify-center">{emptyIcon}</div>
        <div className="text-center mt-lg">
          <p className="text-primary font-bold">{emptyTitle}</p>
          <p className="mt-sm text-primary">{emptyText}</p>
        </div>
      </div>
    );
  }
  return (
    <ScrollArea className={cn("bg-neutrals-20 w-full flex-1", props.className)}>
      {children}
    </ScrollArea>
  );
};

const PageLayoutFooter = (props: PageLayoutProps) => {
  const { className, children } = props;

  return (
    <div
      className={cn(
        "w-full flex mt-auto justify-center h-[66px] z-10",
        className,
      )}
    >
      {children}
    </div>
  );
};

export { PageLayout, PageLayoutScrollable, PageLayoutFooter };
