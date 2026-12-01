import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import AccountsPage from "./AccountsPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const account = {
  id: "11111111-1111-4111-8111-111111111111",
  name: "Nubank",
  kind: "checking",
  institution: "Nu",
  openingBalance: 100000,
  balance: 123456,
  archived: false,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <AccountsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

function routeGet(accountsResponse: () => unknown) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/accounts") return accountsResponse();
    return ok({ items: [], page: { hasMore: false } });
  });
}

describe("AccountsPage (F03)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    cleanup();
  });

  it("lista contas da API com saldo, sem arquivadas por padrão", async () => {
    routeGet(() => ok({ items: [account], page: { hasMore: false } }));
    renderPage();

    expect(await screen.findByText("Nubank")).toBeInTheDocument();
    expect(apiMock.GET).toHaveBeenCalledWith(
      "/api/v1/accounts",
      expect.objectContaining({
        params: { query: expect.objectContaining({ includeArchived: false }) },
      }),
    );
  });

  it("pede includeArchived=true ao marcar 'Mostrar arquivadas'", async () => {
    routeGet(() => ok({ items: [account], page: { hasMore: false } }));
    renderPage();
    await screen.findByText("Nubank");

    fireEvent.click(screen.getByLabelText("Mostrar arquivadas"));

    await waitFor(() =>
      expect(apiMock.GET).toHaveBeenCalledWith(
        "/api/v1/accounts",
        expect.objectContaining({
          params: { query: expect.objectContaining({ includeArchived: true }) },
        }),
      ),
    );
  });

  it("mostra recuperação quando a API responde cursor_invalido", async () => {
    routeGet(() =>
      fail(400, {
        error: { code: "cursor_invalido", message: "Cursor inválido." },
      }),
    );
    renderPage();

    expect(await screen.findByText("A lista expirou")).toBeInTheDocument();
    expect(screen.getByText(/Recarregue a lista/)).toBeInTheDocument();
  });

  it("não mostra a mensagem crua da API em erro 500", async () => {
    routeGet(() =>
      fail(500, {
        error: { code: "interno", message: "detalhe interno do servidor" },
      }),
    );
    renderPage();

    expect(
      await screen.findByText("O serviço está indisponível no momento. Tente novamente.", undefined, {
        timeout: 5000,
      }),
    ).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno do servidor/)).not.toBeInTheDocument();
  });

  it("mostra erro por campo vindo da API ao criar conta", async () => {
    routeGet(() => ok({ items: [account], page: { hasMore: false } }));
    apiMock.POST.mockResolvedValue(
      fail(400, {
        error: {
          code: "validacao",
          message: "Dados inválidos.",
          fields: [{ field: "name", message: "Nome já usado nesta conta." }],
        },
      }),
    );
    renderPage();
    await screen.findByText("Nubank");

    fireEvent.click(screen.getByRole("button", { name: "Nova conta" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Nubank" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));

    expect(await screen.findByText("Nome já usado nesta conta.")).toBeInTheDocument();
    expect(apiMock.POST).toHaveBeenCalledWith(
      "/api/v1/accounts",
      expect.objectContaining({ body: { name: "Nubank", kind: "checking" } }),
    );
  });
});
