import { afterEach, describe, expect, it, vi } from "vitest";
import { setOnUnauthorized } from "@/api/authBridge";
import { apiClient } from "@/api/client";

async function chamar(corpo: string) {
  const sair = vi.fn();
  setOnUnauthorized(sair);
  vi.stubGlobal("fetch", async () =>
    new Response(corpo, { status: 401, headers: { "Content-Type": "application/json" } }),
  );
  const { error } = await apiClient.DELETE("/api/v1/privacy/account", {
    params: { header: { "Idempotency-Key": "k" } },
    body: { confirmation: "EXCLUIR TUDO" },
  });
  return { sair, error };
}

describe("apiClient: 401 reauth_necessaria", () => {
  afterEach(() => {
    setOnUnauthorized(null);
    vi.unstubAllGlobals();
  });

  it("não derruba a sessão e deixa o corpo legível para a tela", async () => {
    const { sair, error } = await chamar('{"error":{"code":"reauth_necessaria","message":"x"}}');
    expect(sair).not.toHaveBeenCalled();
    expect(error).toMatchObject({ error: { code: "reauth_necessaria" } });
  });

  it("outro código ou corpo ilegível seguem encerrando a sessão", async () => {
    expect((await chamar('{"error":{"code":"nao_autenticado","message":"x"}}')).sair).toHaveBeenCalled();
    setOnUnauthorized(null);
    const sair = vi.fn();
    setOnUnauthorized(sair);
    vi.stubGlobal("fetch", async () => new Response("<html>", { status: 401 }));
    await apiClient.GET("/api/config/public").catch(() => {});
    expect(sair).toHaveBeenCalled();
  });
});
