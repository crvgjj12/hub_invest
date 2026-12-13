import { QueryClient } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppProviders, AppRoutes } from "./App";
import { setApiAccessToken } from "./api/authBridge";
import { ErrorBoundary } from "./components/ui/ErrorBoundary";
import { AuthContext, type AuthContextValue } from "./contexts/auth";
import { DiscreteModeProvider } from "./contexts/DiscreteModeContext";
import { ThemeProvider } from "./contexts/ThemeContext";
import { ToastProvider } from "./components/ui/Toast";
import { QueryClientProvider } from "@tanstack/react-query";

function mockPublicAndHealth(healthStatus = 200) {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockImplementation((input: RequestInfo | URL) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/config/public")) {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              supabaseUrl: "https://example.supabase.co",
              supabaseAnonKey: "anon-test-key",
            }),
            { status: 200, headers: { "Content-Type": "application/json" } },
          ),
        );
      }
      if (url.includes("/api/health")) {
        return Promise.resolve(
          new Response(
            healthStatus === 200 ? JSON.stringify({ status: "ok", version: "test" }) : null,
            { status: healthStatus, headers: { "Content-Type": "application/json" } },
          ),
        );
      }
      if (url.includes("/api/v1/dashboard")) {
        return Promise.resolve(
          new Response(
            healthStatus === 200
              ? JSON.stringify({
                  competencia: "2026-12",
                  realized: { income: 0, expense: 0, refund: 0, net: 0 },
                  planned: { income: 0, expense: 0, refund: 0, net: 0 },
                  categoryTotals: [],
                  invoices: [],
                  cards: [],
                  accounts: [],
                })
              : null,
            { status: healthStatus, headers: { "Content-Type": "application/json" } },
          ),
        );
      }
      return Promise.resolve(new Response(null, { status: 404 }));
    }),
  );
}

function makeAuthValue(overrides: Partial<AuthContextValue> = {}): AuthContextValue {
  return {
    status: "authenticated",
    configError: null,
    lockReason: null,
    mfaFactorId: null,
    autoLockMinutes: 15,
    setAutoLockMinutes: vi.fn(),
    retryConfig: vi.fn(),
    signInWithPassword: vi.fn(),
    requestPasswordReset: vi.fn(),
    enrollTotp: vi.fn(),
    verifyTotp: vi.fn(),
    applyRecoveryTokens: vi.fn(),
    completePasswordRecovery: vi.fn(),
    lockSession: vi.fn().mockResolvedValue(undefined),
    ...overrides,
  };
}

function renderWithAuth(authValue: AuthContextValue, initialEntries: string[] = ["/"]) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return {
    qc,
    ...render(
      <ErrorBoundary>
        <QueryClientProvider client={qc}>
          <AuthContext.Provider value={authValue}>
            <ThemeProvider>
              <DiscreteModeProvider>
                <ToastProvider>
                  <MemoryRouter initialEntries={initialEntries}>
                    <AppRoutes />
                  </MemoryRouter>
                </ToastProvider>
              </DiscreteModeProvider>
            </ThemeProvider>
          </AuthContext.Provider>
        </QueryClientProvider>
      </ErrorBoundary>,
    ),
  };
}

describe("AppShell, Auth e rotas F02", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    setApiAccessToken(null);
    window.localStorage.clear();
    window.sessionStorage.clear();
  });

  it("redireciona usuário não autenticado para /login sem tela de cadastro", async () => {
    mockPublicAndHealth();
    render(
      <AppProviders>
        <MemoryRouter initialEntries={["/cartoes"]}>
          <AppRoutes />
        </MemoryRouter>
      </AppProviders>,
    );

    expect(await screen.findByRole("heading", { name: /Entrar na conta/i })).toBeInTheDocument();
    expect(screen.queryByText(/criar conta/i)).toBeNull();
    expect(screen.queryByText(/cadastrar/i)).toBeNull();
  });

  it("exibe o resumo vazio e alterna o modo discreto quando autenticado (aal2)", async () => {
    mockPublicAndHealth(200);
    setApiAccessToken("jwt-test-token");
    renderWithAuth(makeAuthValue(), ["/"]);

    expect(await screen.findByRole("heading", { name: "Resumo do mês" })).toBeInTheDocument();
    expect(await screen.findByText("Nenhum lançamento neste mês")).toBeInTheDocument();

    const toggle = screen.getByRole("button", { name: /ocultar valores/i });
    fireEvent.click(toggle);
    // A máscara do valor é testada em MoneyValue.test.tsx: o resumo ainda não tem valores.
    expect(screen.getByRole("button", { name: /mostrar valores/i })).toHaveAttribute("aria-pressed", "true");

    fireEvent.click(screen.getByRole("button", { name: /mostrar valores/i }));
    expect(screen.getByRole("button", { name: /ocultar valores/i })).toHaveAttribute("aria-pressed", "false");
  });

  it("aciona lockSession ao clicar em Sair / Bloquear sem gravar tokens no storage", async () => {
    mockPublicAndHealth(200);
    const lockSession = vi.fn().mockResolvedValue(undefined);
    renderWithAuth(makeAuthValue({ lockSession }), ["/"]);

    expect(await screen.findByRole("heading", { name: "Resumo do mês" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /sair e bloquear/i }));
    await waitFor(() => {
      expect(lockSession).toHaveBeenCalledWith("manual");
    });

    expect(window.localStorage.length).toBe(0);
    expect(window.sessionStorage.length).toBe(0);
  });

  it("exibe estado de erro com tentar novamente quando a API falha", async () => {
    mockPublicAndHealth(503);
    renderWithAuth(makeAuthValue(), ["/"]);

    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar novamente/i })).toBeInTheDocument();
  });

  it("exibe página 404 para rota desconhecida e navega para cartões", async () => {
    mockPublicAndHealth(200);
    renderWithAuth(makeAuthValue(), ["/rota-inexistente"]);
    expect(await screen.findByText("Página não encontrada (404)")).toBeInTheDocument();

    cleanup();
    renderWithAuth(makeAuthValue(), ["/cartoes"]);
    expect(await screen.findByRole("heading", { name: "Cartões e faturas" })).toBeInTheDocument();
  });

  it("ErrorBoundary não exibe stack trace ou mensagem interna ao usuário", () => {
    const spy = vi.spyOn(console, "error").mockImplementation(() => {});
    function Boom(): never {
      throw new Error("SECRET_STACK_DETAIL_INTERNAL");
    }

    render(
      <ErrorBoundary>
        <Boom />
      </ErrorBoundary>,
    );

    expect(screen.getByText("Algo deu errado ao exibir esta tela")).toBeInTheDocument();
    expect(screen.queryByText(/SECRET_STACK_DETAIL_INTERNAL/)).toBeNull();
    spy.mockRestore();
  });
});

describe("título da aba por tela (#2003)", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    setApiAccessToken(null);
  });

  it.each([
    ["/", "Resumo — hub_invest"],
    ["/orcamento", "Orçamento — hub_invest"],
    ["/nao-existe", "Página não encontrada — hub_invest"],
  ])("rota %s mostra o título certo", async (rota, titulo) => {
    mockPublicAndHealth();
    renderWithAuth(makeAuthValue(), [rota]);
    await waitFor(() => expect(document.title).toBe(titulo));
  });

  it("troca o título ao mudar de rota e volta ao padrão ao desmontar", async () => {
    mockPublicAndHealth();
    const { unmount } = renderWithAuth(makeAuthValue(), ["/"]);
    await waitFor(() => expect(document.title).toBe("Resumo — hub_invest"));

    fireEvent.click(screen.getAllByRole("link", { name: "Transações" })[0]!);
    await waitFor(() => expect(document.title).toBe("Transações — hub_invest"));

    unmount();
    expect(document.title).toBe("hub_invest — Finanças Pessoais");
  });
});

describe("HAUD-02: nav mobile, sidebar agrupada e zero a button (#2538)", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    setApiAccessToken(null);
  });

  it("barra mobile tem 5 itens em 1 linha, abre gaveta Mais com Privacidade e Bloqueio e fecha com Escape", async () => {
    mockPublicAndHealth(200);
    renderWithAuth(makeAuthValue(), ["/"]);

    const mobileNav = screen.getByRole("navigation", { name: "Navegação móvel" });
    expect(mobileNav.className).toContain("grid-cols-5");
    expect(mobileNav.className).toContain("h-16");
    expect(mobileNav.querySelectorAll("a, button")).toHaveLength(5);

    const maisBtn = screen.getByRole("button", { name: "Mais opções" });
    expect(maisBtn).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(maisBtn);
    expect(maisBtn).toHaveAttribute("aria-expanded", "true");

    const dialog = screen.getByRole("dialog", { name: "Mais opções e navegação" });
    expect(dialog).toBeInTheDocument();
    expect(dialog.querySelector('a[href="/privacidade"]')).not.toBeNull();
    expect(screen.getByLabelText("Bloqueio automático")).toBeInTheDocument();

    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Mais opções e navegação" })).toBeNull();
  });

  it.each([
    ["Escape", () => fireEvent.keyDown(document.activeElement!, { key: "Escape" })],
    ["botão Fechar", () => fireEvent.click(screen.getByRole("button", { name: "Fechar menu" }))],
    ["clique no fundo", () => fireEvent.click(screen.getByRole("dialog").previousElementSibling!)],
  ])("gaveta Mais prende o foco e, ao fechar por %s, devolve o foco ao Mais", async (_nome, fechar) => {
    mockPublicAndHealth(200);
    renderWithAuth(makeAuthValue(), ["/"]);

    const maisBtn = await screen.findByRole("button", { name: "Mais opções" });
    maisBtn.focus();
    fireEvent.click(maisBtn);

    const dialog = screen.getByRole("dialog", { name: "Mais opções e navegação" });
    const fecharBtn = screen.getByRole("button", { name: "Fechar menu" });
    const ultimo = screen.getByLabelText("Bloqueio automático");
    expect(fecharBtn).toHaveFocus();
    expect(dialog).toContainElement(document.activeElement as HTMLElement);

    ultimo.focus();
    fireEvent.keyDown(ultimo, { key: "Tab" });
    expect(fecharBtn).toHaveFocus();
    fireEvent.keyDown(fecharBtn, { key: "Tab", shiftKey: true });
    expect(ultimo).toHaveFocus();

    fechar();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(maisBtn).toHaveFocus();
  });

  it("sidebar desktop agrupa rotas em Dia a dia, Planejamento e Ferramentas", () => {
    mockPublicAndHealth(200);
    renderWithAuth(makeAuthValue(), ["/"]);

    const desktopNav = screen.getByRole("navigation", { name: "Navegação principal" });
    expect(desktopNav).toHaveTextContent("Dia a dia");
    expect(desktopNav).toHaveTextContent("Planejamento");
    expect(desktopNav).toHaveTextContent("Ferramentas");
  });

  it("não aninha button dentro de link (zero 'a button') no Dashboard e na página 404", async () => {
    mockPublicAndHealth(200);
    const { container } = renderWithAuth(makeAuthValue(), ["/"]);
    await screen.findByText("Saldo em contas");
    expect(container.querySelectorAll("a button")).toHaveLength(0);

    cleanup();
    const notFound = renderWithAuth(makeAuthValue(), ["/rota-inexistente"]);
    expect(await screen.findByText("Página não encontrada (404)")).toBeInTheDocument();
    expect(notFound.container.querySelectorAll("a button")).toHaveLength(0);
  });
});
