import type { RecordModel } from "pocketbase";

export type AuthRecord = RecordModel | null;

export type AuthProps = {
  setUser: React.Dispatch<React.SetStateAction<AuthRecord>>;
  setAuthLoading: React.Dispatch<React.SetStateAction<boolean>>;
  children: React.ReactNode;
};

export type AuthProviderContext = {
  user: AuthRecord;
  authLoading: boolean;
};
