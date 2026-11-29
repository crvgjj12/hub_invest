import { createContext, useContext } from "react";
import type { RecoveryPayload } from "@/features/auth/authUtils";

export type AuthStatus =
  | "booting"
  | "config_error"
  | "unauthenticated"
  | "mfa_enroll"
  | "mfa_verify"
  | "authenticated";

export type LockReason = "manual" | "inactivity" | "unauthorized" | null;

export interface TotpEnrollment {
  factorId: string;
  qrCode: string;
  secret: string;
}

export interface AuthContextValue {
  status: AuthStatus;
  configError: string | null;
  lockReason: LockReason;
  mfaFactorId: string | null;
  autoLockMinutes: number;
  setAutoLockMinutes: (minutes: number) => void;
  retryConfig: () => void;
  signInWithPassword: (email: string, password: string) => Promise<void>;
  requestPasswordReset: (email: string) => Promise<void>;
  enrollTotp: () => Promise<TotpEnrollment>;
  verifyTotp: (factorId: string, code: string) => Promise<void>;
  applyRecoveryTokens: (payload: RecoveryPayload) => Promise<void>;
  completePasswordRecovery: (newPassword: string) => Promise<void>;
  lockSession: (reason?: Exclude<LockReason, null>) => Promise<void>;
}

export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth deve ser usado dentro de AuthProvider");
  return ctx;
}
