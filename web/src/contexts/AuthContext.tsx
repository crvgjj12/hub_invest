import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { Session, SupabaseClient } from "@supabase/supabase-js";
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { setApiAccessToken, setOnUnauthorized } from "@/api/authBridge";
import { apiClient } from "@/api/client";
import {
  AuthContext,
  type AuthStatus,
  type LockReason,
  type TotpEnrollment,
} from "@/contexts/auth";
import {
  clampAutoLockMinutes,
  DEFAULT_AUTOLOCK_MINUTES,
  mapAuthError,
  type RecoveryPayload,
} from "@/features/auth/authUtils";
import { createSupabaseAuthClient } from "@/features/auth/supabase";

const AUTOLOCK_PREF_KEY = "hub_invest_autolock_min";

function readAutoLockMinutes(): number {
  try {
    const raw = window.localStorage.getItem(AUTOLOCK_PREF_KEY);
    if (raw !== null) return clampAutoLockMinutes(Number(raw));
  } catch {
    // Sem storage disponível; usa padrão.
  }
  return DEFAULT_AUTOLOCK_MINUTES;
}

type SessionStage = "unauthenticated" | "mfa_enroll" | "mfa_verify" | "authenticated";

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const supabaseRef = useRef<SupabaseClient | null>(null);
  const lastActivityRef = useRef<number>(0);

  const [sessionStage, setSessionStage] = useState<SessionStage>("unauthenticated");
  const sessionStageRef = useRef<SessionStage>("unauthenticated");
  const [lockReason, setLockReason] = useState<LockReason>(null);
  const [mfaFactorId, setMfaFactorId] = useState<string | null>(null);
  const [autoLockMinutes, setAutoLockMinutesState] = useState<number>(readAutoLockMinutes);

  const configQuery = useQuery({
    queryKey: ["public-config"],
    queryFn: async () => {
      const { data, error, response } = await apiClient.GET("/api/config/public");
      if (error || !data) {
        if (response.status === 503) {
          throw new Error(
            "Configuração do Supabase indisponível (503). Verifique o servidor local.",
          );
        }
        throw new Error("Não foi possível carregar a configuração de autenticação.");
      }
      return data;
    },
    retry: false,
    staleTime: Infinity,
  });

  const status: AuthStatus = configQuery.isPending
    ? "booting"
    : configQuery.isError || !configQuery.data
      ? "config_error"
      : sessionStage;

  useEffect(() => {
    sessionStageRef.current = sessionStage;
  }, [sessionStage]);

  const evaluateSession = useCallback(async (client: SupabaseClient, session: Session | null) => {
    if (!session) {
      setApiAccessToken(null);
      setMfaFactorId(null);
      setSessionStage("unauthenticated");
      return;
    }

    const { data: aalData, error: aalError } =
      await client.auth.mfa.getAuthenticatorAssuranceLevel();
    if (aalError) {
      setApiAccessToken(null);
      setSessionStage("unauthenticated");
      return;
    }

    if (aalData.currentLevel === "aal2") {
      setApiAccessToken(session.access_token);
      setLockReason(null);
      setSessionStage("authenticated");
      return;
    }

    setApiAccessToken(null);
    const { data: factorsData } = await client.auth.mfa.listFactors();
    const verifiedTotp = factorsData?.totp?.find((f) => f.status === "verified");
    if (verifiedTotp) {
      setMfaFactorId(verifiedTotp.id);
      setSessionStage("mfa_verify");
      return;
    }

    setMfaFactorId(null);
    setSessionStage("mfa_enroll");
  }, []);

  useEffect(() => {
    if (!configQuery.data) return;

    const client =
      supabaseRef.current ??
      createSupabaseAuthClient(configQuery.data.supabaseUrl, configQuery.data.supabaseAnonKey);
    supabaseRef.current = client;

    const {
      data: { subscription },
    } = client.auth.onAuthStateChange((_event, session) => {
      if (session?.access_token && sessionStageRef.current === "authenticated") {
        setApiAccessToken(session.access_token);
      }
    });

    return () => {
      subscription.unsubscribe();
    };
  }, [configQuery.data]);

  const lockSession = useCallback(
    async (reason: Exclude<LockReason, null> = "manual") => {
      setApiAccessToken(null);
      setMfaFactorId(null);
      setSessionStage("unauthenticated");
      setLockReason(reason);
      queryClient.clear();
      try {
        await supabaseRef.current?.auth.signOut({ scope: "local" });
      } catch {
        // Ignora erro de signOut local; sessão em memória já foi limpa.
      }
    },
    [queryClient],
  );

  useEffect(() => {
    setOnUnauthorized(() => {
      void lockSession("unauthorized");
    });
    return () => setOnUnauthorized(null);
  }, [lockSession]);

  useEffect(() => {
    if (status !== "authenticated" && status !== "mfa_verify" && status !== "mfa_enroll") {
      return;
    }

    lastActivityRef.current = Date.now();
    let timerId: number | undefined;

    const resetTimer = () => {
      if (timerId !== undefined) window.clearTimeout(timerId);
      timerId = window.setTimeout(() => {
        void lockSession("inactivity");
      }, autoLockMinutes * 60_000);
    };

    const onActivity = () => {
      const now = Date.now();
      if (now - lastActivityRef.current < 1000) return;
      lastActivityRef.current = now;
      resetTimer();
    };

    resetTimer();
    const events = ["pointerdown", "keydown", "scroll", "focus"] as const;
    for (const ev of events) {
      window.addEventListener(ev, onActivity, { passive: true });
    }

    return () => {
      if (timerId !== undefined) window.clearTimeout(timerId);
      for (const ev of events) {
        window.removeEventListener(ev, onActivity);
      }
    };
  }, [autoLockMinutes, lockSession, status]);

  const setAutoLockMinutes = useCallback((minutes: number) => {
    const clamped = clampAutoLockMinutes(minutes);
    setAutoLockMinutesState(clamped);
    try {
      window.localStorage.setItem(AUTOLOCK_PREF_KEY, String(clamped));
    } catch {
      // Sem persistência disponível; segue em memória.
    }
  }, []);

  const requireClient = (): SupabaseClient => {
    const client = supabaseRef.current;
    if (!client) {
      throw new Error("Serviço de autenticação indisponível.");
    }
    return client;
  };

  const signInWithPassword = async (email: string, password: string) => {
    const client = requireClient();
    const { data, error } = await client.auth.signInWithPassword({ email, password });
    if (error || !data.session) {
      throw new Error(mapAuthError(error, "login"));
    }
    setLockReason(null);
    await evaluateSession(client, data.session);
  };

  const requestPasswordReset = async (email: string) => {
    const client = requireClient();
    const { error } = await client.auth.resetPasswordForEmail(email, {
      redirectTo: `${window.location.origin}/redefinir-senha`,
    });
    if (error) {
      const msg = error.message.toLowerCase();
      if (msg.includes("fetch") || msg.includes("paused") || msg.includes("503")) {
        throw new Error(mapAuthError(error, "reset"));
      }
    }
  };

  const enrollTotp = async (): Promise<TotpEnrollment> => {
    const client = requireClient();
    const { data, error } = await client.auth.mfa.enroll({
      factorType: "totp",
      friendlyName: "hub_invest",
    });
    if (error || !data) {
      throw new Error(mapAuthError(error, "mfa"));
    }
    setMfaFactorId(data.id);
    return {
      factorId: data.id,
      qrCode: data.totp.qr_code,
      secret: data.totp.secret,
    };
  };

  const verifyTotp = async (factorId: string, code: string) => {
    const client = requireClient();
    const { error } = await client.auth.mfa.challengeAndVerify({
      factorId,
      code: code.trim(),
    });
    if (error) {
      throw new Error(mapAuthError(error, "mfa"));
    }
    const { data: sessionData } = await client.auth.getSession();
    await evaluateSession(client, sessionData.session);
  };

  const applyRecoveryTokens = async (payload: RecoveryPayload) => {
    if (!payload) return;
    const client = requireClient();
    if (payload.kind === "session") {
      const { error } = await client.auth.setSession({
        access_token: payload.accessToken,
        refresh_token: payload.refreshToken,
      });
      if (error) throw new Error(mapAuthError(error, "reset"));
      return;
    }
    const { error } = await client.auth.verifyOtp({
      type: "recovery",
      token_hash: payload.tokenHash,
    });
    if (error) throw new Error(mapAuthError(error, "reset"));
  };

  const completePasswordRecovery = async (newPassword: string) => {
    const client = requireClient();
    const { error } = await client.auth.updateUser({ password: newPassword });
    if (error) {
      throw new Error(mapAuthError(error, "reset"));
    }
    await lockSession("manual");
  };

  const configError =
    configQuery.isError && configQuery.error instanceof Error
      ? configQuery.error.message
      : configQuery.isError
        ? "Configuração de autenticação indisponível."
        : null;

  return (
    <AuthContext.Provider
      value={{
        status,
        configError,
        lockReason,
        mfaFactorId,
        autoLockMinutes,
        setAutoLockMinutes,
        retryConfig: () => void configQuery.refetch(),
        signInWithPassword,
        requestPasswordReset,
        enrollTotp,
        verifyTotp,
        applyRecoveryTokens,
        completePasswordRecovery,
        lockSession,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
