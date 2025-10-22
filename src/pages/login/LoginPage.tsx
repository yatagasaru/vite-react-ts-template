import { Button } from "@ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@ui/card";
import { Input } from "@ui/input";

import { useHandleLogin } from "./action";

const LoginPage = () => {
  const { onLoginSubmit, isLoginLoading } = useHandleLogin();

  return (
    <div className="w-full h-svh flex">
      <Card className="m-auto max-w-sm">
        <CardHeader>
          <CardTitle>Login</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={onLoginSubmit} className="space-y-6">
            <Input name="email" type="email" placeholder="Email" />
            <Input name="password" type="password" placeholder="Password" />
            <Button
              type="submit"
              loading={isLoginLoading}
              disabled={isLoginLoading}
              size="lg"
              className="w-full mt-4"
            >
              {isLoginLoading ? "Signing in..." : "Sign In"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
};

export { LoginPage };
