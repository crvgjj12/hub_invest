import { afterEach, describe, expect, it } from "vitest";
import {
  clampAutoLockMinutes,
  extractAndStripRecoveryTokens,
  mapAuthError,
} from "./authUtils";

describe("authUtils", () => {
  afterEach(() => {
    window.history.replaceState(null, "", "/");
  });

  it("limita o tempo de auto-lock entre 5 e 60 minutos", () => {
    expect(clampAutoLockMinutes(Number.NaN)).toBe(15);
    expect(clampAutoLockMinutes(1)).toBe(5);
    expect(clampAutoLockMinutes(15)).toBe(15);
    expect(clampAutoLockMinutes(120)).toBe(60);
  });

  it("não revela existência de e-mail em erros de login e trata rede/pausa", () => {
    expect(mapAuthError(new Error("User not found"), "login")).toBe("E-mail ou senha inválidos.");
    expect(mapAuthError(new Error("Invalid login credentials"), "login")).toBe(
      "E-mail ou senha inválidos.",
    );
    expect(mapAuthError(new Error("Failed to fetch"), "login")).toMatch(/Sem conexão/i);
    expect(mapAuthError(new Error("Project is paused (503)"), "login")).toMatch(/pausado/i);
  });

  it("extrai tokens de recuperação da URL e remove hash/query imediatamente", () => {
    window.history.replaceState(
      null,
      "",
      "/redefinir-senha#access_token=tok123&refresh_token=ref456&type=recovery",
    );
    const payload = extractAndStripRecoveryTokens();
    expect(payload).toEqual({
      kind: "session",
      accessToken: "tok123",
      refreshToken: "ref456",
    });
    expect(window.location.hash).toBe("");
    expect(window.location.pathname).toBe("/redefinir-senha");
  });

  it("extrai token_hash da query e limpa a URL", () => {
    window.history.replaceState(null, "", "/redefinir-senha?token_hash=abc999&type=recovery");
    const payload = extractAndStripRecoveryTokens();
    expect(payload).toEqual({ kind: "otp", tokenHash: "abc999" });
    expect(window.location.search).toBe("");
  });
});
