export const DEFAULT_AUTOLOCK_MINUTES = 15;
export const MIN_AUTOLOCK_MINUTES = 5;
export const MAX_AUTOLOCK_MINUTES = 60;

export function clampAutoLockMinutes(value: number): number {
  if (!Number.isFinite(value)) return DEFAULT_AUTOLOCK_MINUTES;
  const rounded = Math.round(value);
  return Math.min(MAX_AUTOLOCK_MINUTES, Math.max(MIN_AUTOLOCK_MINUTES, rounded));
}

export function mapAuthError(err: unknown, context: "login" | "mfa" | "reset" = "login"): string {
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    return "Sem conexão com a internet. Verifique sua rede e tente novamente.";
  }

  const rawMessage =
    err instanceof Error
      ? err.message
      : typeof err === "object" && err !== null && "message" in err && typeof err.message === "string"
        ? err.message
        : "";

  const lower = rawMessage.toLowerCase();

  if (
    lower.includes("failed to fetch") ||
    lower.includes("networkerror") ||
    lower.includes("network request failed")
  ) {
    return "Sem conexão com a internet. Verifique sua rede e tente novamente.";
  }

  if (
    lower.includes("paused") ||
    lower.includes("503") ||
    lower.includes("service unavailable") ||
    lower.includes("timeout")
  ) {
    return "O serviço de autenticação está pausado ou temporariamente indisponível. Aguarde alguns instantes e tente novamente.";
  }

  if (context === "mfa") {
    return "Código de verificação inválido ou expirado. Tente novamente.";
  }

  if (context === "reset") {
    return "Não foi possível atualizar a senha. Solicite um novo link de recuperação.";
  }

  // Nunca revelar se o e-mail existe ou não.
  return "E-mail ou senha inválidos.";
}

export type RecoveryPayload =
  | { kind: "session"; accessToken: string; refreshToken: string }
  | { kind: "otp"; tokenHash: string }
  | null;

/**
 * Lê tokens de recuperação da URL e remove imediatamente parâmetros/hash do histórico.
 */
export function extractAndStripRecoveryTokens(): RecoveryPayload {
  if (typeof window === "undefined") return null;

  const hashRaw = window.location.hash.startsWith("#")
    ? window.location.hash.slice(1)
    : window.location.hash;
  const hashParams = new URLSearchParams(hashRaw);
  const searchParams = new URLSearchParams(window.location.search);

  const accessToken = hashParams.get("access_token");
  const refreshToken = hashParams.get("refresh_token");
  const hashType = hashParams.get("type");
  const tokenHash = searchParams.get("token_hash");
  const searchType = searchParams.get("type");

  const hasSensitiveUrlData =
    Boolean(accessToken) ||
    Boolean(refreshToken) ||
    Boolean(tokenHash) ||
    searchParams.has("code");

  if (hasSensitiveUrlData) {
    window.history.replaceState(null, "", window.location.pathname);
  }

  if (hashType === "recovery" && accessToken && refreshToken) {
    return { kind: "session", accessToken, refreshToken };
  }

  if (searchType === "recovery" && tokenHash) {
    return { kind: "otp", tokenHash };
  }

  return null;
}
