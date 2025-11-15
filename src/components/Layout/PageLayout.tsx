import { Bug, FishSymbol, LoaderPinwheel } from "lucide-react";

import { ScrollArea } from "@ui/scroll-area";
import { cn } from "@utils/cn";

import type { PageLayoutProps, PageLayoutScrollableProps } from "./types";

const PageLayout = (props: PageLayoutProps) => {
  const { className, children } = props;

  return (
    <div className={cn("flex flex-col h-full", className)}>{children}</div>
  );
};

const PageLayoutScrollable = (props: PageLayoutScrollableProps) => {
  const {
    isLoading,
    loadingText,
    isEmpty,
    emptyIcon,
    emptyTitle,
    emptyText,
    isError,
    errorIcon,
    errorText,
    errorTitle,
    children
  } = props;

  if (isError) {
    return (
      <div className="h-full w-full flex justify-center items-center">
        <div className="gap-y-2 flex flex-col items-center">
          {errorIcon || <Bug size={60} className=" text-red-400" />}
          {errorTitle && (
            <div
              className={cn(
                "text-red-400 font-bold text-lg",
                errorText && "mt-4"
              )}
            >
              {errorTitle}
            </div>
          )}
          <div className=" text-red-400">{errorText}</div>
        </div>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="h-full w-full flex justify-center items-center">
        <div className="gap-y-2 flex flex-col items-center">
          <LoaderPinwheel className="animate-spin text-neutral-500" />
          <div className="animate-pulse text-neutral-500">{loadingText}</div>
        </div>
      </div>
    );
  }

  if (isEmpty) {
    return (
      <div className="h-full w-full flex justify-center items-center">
        <div className="gap-y-2 flex flex-col items-center">
          {emptyIcon || <FishSymbol size={60} className=" text-neutral-500" />}
          {emptyTitle && (
            <div
              className={cn(
                "text-neutral-500 font-bold text-lg",
                emptyText && "mt-4"
              )}
            >
              {emptyTitle}
            </div>
          )}
          <div className=" text-neutral-500">{emptyText}</div>
        </div>
      </div>
    );
  }

  return (
    <ScrollArea className={cn("w-full flex-1", props.className)}>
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
        className
      )}
    >
      {children}
    </div>
  );
};

export { PageLayout, PageLayoutScrollable, PageLayoutFooter };
