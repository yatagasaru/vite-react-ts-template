import type { AuthRecord } from "pocketbase";

const DefaultNavigationBar = ({ user }: { user: AuthRecord }) => {
  return (
    <div className="navigation-bar container max-w-screen-xl mx-auto px-2 pt-2 space-y-2">
      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            Title in Default NavigationBar
          </h1>
          <p className="text-muted-foreground mt-1">Hi, {user?.email}</p>
        </div>
      </div>
    </div>
  );
};

export { DefaultNavigationBar };
