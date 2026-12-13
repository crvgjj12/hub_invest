import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import RecurrencesPage from "./RecurrencesPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), PUT: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const lista = {
  items: [
    {
      id: "r1",
      kind: "expense",
      amount: 150000,
      description: "Aluguel",
      dayOfMonth: 5,
      startCompetencia: "2026-01",
      active: true,
      createdAt: "2026-01-01T00:00:00Z",
      updatedAt: "2026-01-01T00:00:00Z",
    },
  ],
  page: {},
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <RecurrencesPage />
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("RecurrencesPage: multa e juros (HX4-08)", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(cleanup);

  it("mostra vazio quando nao ha recorrencias e sem jargao etapa F05", async () => {
    apiMock.GET.mockResolvedValue(ok({ items: [], page: {} }));
    const { container } = renderPage();
    expect(await screen.findByText("Nenhuma recorrência cadastrada")).toBeInTheDocument();
    expect(container.textContent).not.toMatch(/etapa F0\d/i);
  });

  it("salva multa 2% e juros 0,5% como 200 e 50 bp", async () => {
    apiMock.GET.mockResolvedValue(ok(lista));
    apiMock.PUT.mockResolvedValue(ok({ lateFeeBp: 200, interestMonthBp: 50 }));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Multa e juros de Aluguel" }));
    const dialog = screen.getByRole("dialog", { name: "Multa e juros: Aluguel" });
    fireEvent.change(within(dialog).getByLabelText(/^Multa \(%\)/), { target: { value: "2" } });
    fireEvent.change(within(dialog).getByLabelText(/^Juros ao mês/), { target: { value: "0,5" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));
    await waitFor(() =>
      expect(apiMock.PUT).toHaveBeenCalledWith("/api/v1/recurrences/{id}/charges", {
        params: { path: { id: "r1" } },
        body: { lateFeeBp: 200, interestMonthBp: 50 },
      }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.getByRole("status")).toHaveTextContent("atualizados");
  });
});
