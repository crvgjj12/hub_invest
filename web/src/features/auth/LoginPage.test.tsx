import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AuthContext, type AuthContextValue } from "@/contexts/auth";
import { ToastProvider } from "@/components/ui/Toast";
import LoginPage from "./LoginPage";

function renderLogin(authOverrides: Partial<AuthContextValue>) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const value: AuthContextValue = {
    status: "unauthenticated",
    configError: null,
    lockReason: null,
    mfaFactorId: null,
    autoLockMinutes: 15,
    setAutoLockMinutes: vi.fn(),
    retryConfig: vi.fn(),
    signInWithPassword: vi.fn().mockResolvedValue(undefined),
    requestPasswordReset: vi.fn().mockResolvedValue(undefined),
    enrollTotp: vi.fn().mockResolvedValue({
      factorId: "factor-1",
      qrCode: "data:image/svg+xml;utf8,<svg></svg>",
      secret: "JBSWY3DPEHPK3PXP",
    }),
    verifyTotp: vi.fn().mockResolvedValue(undefined),
    applyRecoveryTokens: vi.fn().mockResolvedValue(undefined),
    completePasswordRecovery: vi.fn().mockResolvedValue(undefined),
    lockSession: vi.fn().mockResolvedValue(undefined),
    ...authOverrides,
  };

  return {
    value,
    ...render(
      <QueryClientProvider client={qc}>
        <AuthContext.Provider value={value}>
          <ToastProvider>
            <MemoryRouter initialEntries={["/login"]}>
              <LoginPage />
            </MemoryRouter>
          </ToastProvider>
        </AuthContext.Provider>
      </QueryClientProvider>,
    ),
  };
}

describe("LoginPage e MFA TOTP (F02)", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it.each([
    ["unauthenticated", "Entrar na conta"],
    ["mfa_verify", "Verificação em duas etapas (MFA)"],
    ["booting", "hub_invest"],
    ["config_error", "hub_invest"],
  ] as const)("tem um único h1 no estado %s", (status, nome) => {
    renderLogin({ status });

    const titulos = screen.getAllByRole("heading", { level: 1 });
    expect(titulos).toHaveLength(1);
    expect(titulos[0]?.textContent).toBe(nome);
  });

  it("envia login com e-mail e senha e alterna visibilidade da senha", async () => {
    const signInWithPassword = vi.fn().mockResolvedValue(undefined);
    renderLogin({ signInWithPassword });

    const emailInput = screen.getByLabelText("E-mail");
    const passInput = screen.getByLabelText("Senha");
    expect(passInput).toHaveAttribute("type", "password");

    fireEvent.click(screen.getByRole("button", { name: "Mostrar senha" }));
    expect(passInput).toHaveAttribute("type", "text");

    fireEvent.change(emailInput, { target: { value: "usuario@exemplo.test" } });
    fireEvent.change(passInput, { target: { value: "SenhaForte123!" } });
    fireEvent.click(screen.getByRole("button", { name: "Entrar" }));

    await waitFor(() => {
      expect(signInWithPassword).toHaveBeenCalledWith("usuario@exemplo.test", "SenhaForte123!");
    });
  });

  it("exibe tela de cadastro TOTP com aviso de códigos de recuperação", async () => {
    renderLogin({ status: "mfa_enroll" });

    expect(
      await screen.findByText(/Guarde os códigos de recuperação do Supabase/i),
    ).toBeInTheDocument();
    expect(screen.getByText("JBSWY3DPEHPK3PXP")).toBeInTheDocument();
    expect(screen.getByAltText(/QR Code/i)).toBeInTheDocument();
  });

  it("verifica código TOTP de 6 dígitos em mfa_verify", async () => {
    const verifyTotp = vi.fn().mockResolvedValue(undefined);
    renderLogin({ status: "mfa_verify", mfaFactorId: "factor-99", verifyTotp });

    fireEvent.change(screen.getByLabelText(/Código do autenticador/i), {
      target: { value: "123456" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Confirmar" }));

    await waitFor(() => {
      expect(verifyTotp).toHaveBeenCalledWith("factor-99", "123456");
    });
  });

  it("mostra mensagem neutra na recuperação de senha sem revelar existência do e-mail", async () => {
    const requestPasswordReset = vi.fn().mockResolvedValue(undefined);
    renderLogin({ requestPasswordReset });

    fireEvent.click(screen.getByRole("button", { name: /Esqueci minha senha/i }));
    fireEvent.change(screen.getByLabelText("E-mail"), {
      target: { value: "qualquer@exemplo.test" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Enviar link de recuperação/i }));

    expect(
      await screen.findByText(/Se o e-mail estiver cadastrado, enviaremos um link/i),
    ).toBeInTheDocument();
  });
  it("o botao de mostrar senha tem 44px no celular (Task #29 item 5)", async () => {
    renderLogin({});
    const botao = await screen.findByRole("button", { name: /mostrar senha|ocultar senha/i });
    expect(botao.className).toMatch(/min-h-11/);
    expect(botao.className).toMatch(/min-w-11/);
  });
});
