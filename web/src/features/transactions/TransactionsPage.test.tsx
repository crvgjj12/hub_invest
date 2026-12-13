import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import TransactionsPage from "./TransactionsPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const sampleTransaction = {
  id: "22222222-2222-4222-8222-222222222222",
  kind: "expense" as const,
  amount: 4590,
  date: "2026-12-01",
  competencia: "2026-12",
  status: "posted" as const,
  description: "Mercado central",
  accountId: "11111111-1111-4111-8111-111111111111",
  createdAt: "2026-12-01T10:00:00Z",
  updatedAt: "2026-12-01T10:00:00Z",
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function DiscreteToggleHelper() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return (
    <button type="button" onClick={toggleDiscrete}>
      {isDiscrete ? "Mostrar valores" : "Ocultar valores"}
    </button>
  );
}

function renderPage(withDiscreteToggle = false) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        {withDiscreteToggle && <DiscreteToggleHelper />}
        <TransactionsPage />
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("TransactionsPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    cleanup();
  });

  it("lista transações da API com descrição, tipo, status e valor", async () => {
    apiMock.GET.mockResolvedValue(
      ok({ items: [sampleTransaction], page: { hasMore: false } }),
    );
    renderPage();

    expect(screen.getByRole("heading", { level: 1, name: "Transações" })).toBeInTheDocument();
    expect(await screen.findByText("Mercado central")).toBeInTheDocument();
    expect(screen.getByText(/45,90/)).toBeInTheDocument();
    expect(screen.getByText(/Data: 01\/12\/2026 · Competência: 2026-12/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Editar Mercado central/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Excluir Mercado central/ })).toBeInTheDocument();
    expect(apiMock.GET).toHaveBeenCalledWith(
      "/api/v1/transactions",
      expect.objectContaining({
        params: { query: expect.objectContaining({ limit: 50 }) },
      }),
    );
  });

  it("exibe estado vazio quando a API retorna lista vazia", async () => {
    apiMock.GET.mockResolvedValue(ok({ items: [], page: { hasMore: false } }));
    renderPage();

    expect(await screen.findByText("Nenhuma transação registrada")).toBeInTheDocument();
    expect(screen.getByText(/Quando houver lançamentos/)).toBeInTheDocument();
  });

  it("não mostra a mensagem crua da API em erro 5xx", async () => {
    apiMock.GET.mockResolvedValue(
      fail(500, {
        error: { code: "interno", message: "segredo-sql-interno-nao-exibir" },
      }),
    );
    renderPage();

    expect(
      await screen.findByText("O serviço está indisponível no momento. Tente novamente.", undefined, {
        timeout: 5000,
      }),
    ).toBeInTheDocument();
    expect(screen.queryByText(/segredo-sql-interno-nao-exibir/)).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toBeInTheDocument();
  });

  it("oculta valores no modo discreto", async () => {
    apiMock.GET.mockResolvedValue(
      ok({ items: [sampleTransaction], page: { hasMore: false } }),
    );
    renderPage(true);

    await screen.findByText("Mercado central");
    expect(screen.getByText(/45,90/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Ocultar valores" }));

    expect(screen.queryByText(/45,90/)).not.toBeInTheDocument();
    expect(screen.getByText("Valor oculto pelo modo discreto")).toBeInTheDocument();
  });

  it("associa labels aos filtros, envia parâmetros e devolve foco ao limpar filtros", async () => {
    apiMock.GET.mockResolvedValue(ok({ items: [], page: { hasMore: false } }));
    renderPage();
    await screen.findByText("Nenhuma transação registrada");

    const competenciaInput = screen.getByLabelText("Competência");
    const kindSelect = screen.getByLabelText("Tipo");
    const statusSelect = screen.getByLabelText("Status");

    fireEvent.change(competenciaInput, { target: { value: "2026-12" } });
    fireEvent.change(kindSelect, { target: { value: "expense" } });
    fireEvent.change(statusSelect, { target: { value: "posted" } });

    await waitFor(() =>
      expect(apiMock.GET).toHaveBeenLastCalledWith(
        "/api/v1/transactions",
        expect.objectContaining({
          params: {
            query: expect.objectContaining({
              competencia: "2026-12",
              kind: "expense",
              status: "posted",
            }),
          },
        }),
      ),
    );

    const clearButtons = screen.getAllByRole("button", { name: "Limpar filtros" });
    fireEvent.click(clearButtons[0]!);

    expect(competenciaInput).toHaveFocus();
    expect(competenciaInput).toHaveValue("");
  });

  it("formata data ISO em DD/MM/AAAA na linha da transação", async () => {
    apiMock.GET.mockResolvedValue(
      ok({ items: [{ ...sampleTransaction, date: "2026-12-13" }], page: { hasMore: false } }),
    );
    renderPage();
    expect(await screen.findByText(/Data: 13\/12\/2026 · Competência: 2026-12/)).toBeInTheDocument();
  });
});
