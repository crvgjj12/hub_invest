import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import BillsPage from "./BillsPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const base = {
  tipo: "pagar",
  origem: "transaction",
  diasAtraso: 0,
  multa: 0,
  juros: 0,
};

const mes = {
  competencia: "2026-12",
  aPagar: 90000,
  aReceber: 0,
  atrasado: 10500,
  itens: [
    { ...base, id: "i1", descricao: "Aluguel", valor: 10000, vencimento: "2026-12-05", status: "atrasado", diasAtraso: 6, multa: 200, juros: 300, totalDevido: 10500 },
    { ...base, id: "i2", descricao: "Internet", valor: 12000, vencimento: "2026-12-15", status: "agendado", agendadoPara: "2026-12-14", totalDevido: 12000 },
    { ...base, id: "i3", descricao: "Fatura Nubank", origem: "invoice", valor: 60000, vencimento: "2026-12-15", status: "pendente", totalDevido: 60000, cardId: "c1" },
    { ...base, id: "i4", descricao: "Energia", valor: 8000, vencimento: "2026-12-02", status: "pago", pagoEm: "2026-12-01", totalDevido: 8000 },
  ],
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <MemoryRouter>
          <BillsPage />
        </MemoryRouter>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("BillsPage (HX4-07)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-11T12:00:00"));
  });
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("mostra carregando", () => {
    apiMock.GET.mockImplementation(() => new Promise(() => {}));
    renderPage();
    expect(screen.getByRole("status", { name: "Carregando vencimentos" })).toBeInTheDocument();
  });

  it("lista 4 itens por dia, com totais e selo em texto", async () => {
    apiMock.GET.mockResolvedValue(ok(mes));
    renderPage();
    await screen.findByText("Aluguel");

    expect(apiMock.GET).toHaveBeenCalledWith("/api/v1/bills", {
      params: { query: { competencia: "2026-12" } },
    });
    expect(screen.getAllByRole("listitem")).toHaveLength(4);

    const totais = screen.getByLabelText("Totais do mês");
    expect(within(totais).getByText("A pagar").nextElementSibling).toHaveTextContent("900,00");
    expect(within(totais).getByText("A receber").nextElementSibling).toHaveTextContent("0,00");
    expect(within(totais).getByText("Em atraso").nextElementSibling).toHaveTextContent("105,00");

    const aluguel = screen.getByText("Aluguel").closest("li") as HTMLElement;
    expect(within(aluguel).getByText("Atrasado")).toBeVisible();
    expect(aluguel).toHaveTextContent("6 dias de atraso");
    expect(aluguel).toHaveTextContent("multa");
    expect(aluguel).toHaveTextContent("2,00");
    expect(aluguel).toHaveTextContent("3,00");
    expect(aluguel).toHaveTextContent("105,00");

    const internet = screen.getByText("Internet").closest("li") as HTMLElement;
    expect(within(internet).getByText("Agendado")).toBeVisible();
    expect(internet).toHaveTextContent("Agendado para 14/12/2026");

    const fatura = screen.getByText("Fatura Nubank").closest("li") as HTMLElement;
    expect(within(fatura).getByText("Pendente")).toBeVisible();
    expect(within(fatura).getByRole("link", { name: "Ver fatura em Cartões" })).toHaveAttribute(
      "href",
      "/cartoes",
    );

    const energia = screen.getByText("Energia").closest("li") as HTMLElement;
    expect(within(energia).getByText("Pago")).toBeVisible();

    // agrupado por dia, em ordem
    const dias = screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent);
    expect(dias).toEqual(["02/12/2026", "05/12/2026", "15/12/2026"]);
  });

  it("todo item tem selo com texto (nunca só cor)", async () => {
    apiMock.GET.mockResolvedValue(ok(mes));
    renderPage();
    await screen.findByText("Aluguel");
    for (const li of screen.getAllByRole("listitem")) {
      expect(li.textContent).toMatch(/Pendente|Agendado|Atrasado|Pago/);
    }
  });

  it("navega entre meses", async () => {
    apiMock.GET.mockResolvedValue(ok(mes));
    renderPage();
    await screen.findByText("Aluguel");
    fireEvent.click(screen.getByRole("button", { name: "Próximo mês" }));
    await waitFor(() =>
      expect(apiMock.GET).toHaveBeenLastCalledWith("/api/v1/bills", {
        params: { query: { competencia: "2027-01" } },
      }),
    );
    expect(screen.getByRole("heading", { name: "janeiro de 2027" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Mês anterior" }));
    fireEvent.click(screen.getByRole("button", { name: "Mês anterior" }));
    await waitFor(() =>
      expect(apiMock.GET).toHaveBeenLastCalledWith("/api/v1/bills", {
        params: { query: { competencia: "2026-11" } },
      }),
    );
  });

  it("mês vazio mostra estado vazio", async () => {
    apiMock.GET.mockResolvedValue(ok({ ...mes, aPagar: 0, atrasado: 0, itens: [] }));
    renderPage();
    expect(await screen.findByText("Nenhuma conta neste mês")).toBeInTheDocument();
  });

  it("erro 500 mostra erro e permite tentar de novo", async () => {
    apiMock.GET.mockResolvedValue({
      error: { code: "internal", message: "falhou" },
      response: new Response(null, { status: 500 }),
    });
    renderPage();
    expect(await screen.findByRole("alert", {}, { timeout: 6000 })).toHaveTextContent("Não foi possível carregar");
    apiMock.GET.mockResolvedValue(ok(mes));
    fireEvent.click(screen.getByRole("button", { name: /Tentar novamente/ }));
    expect(await screen.findByText("Aluguel")).toBeInTheDocument();
  }, 12000);

  it("links e botões ficam na ordem de tabulação (teclado)", async () => {
    apiMock.GET.mockResolvedValue(ok(mes));
    renderPage();
    await screen.findByText("Aluguel");
    const focaveis = [
      screen.getByRole("button", { name: "Mês anterior" }),
      screen.getByRole("button", { name: "Próximo mês" }),
      screen.getByRole("link", { name: "Ver fatura em Cartões" }),
    ];
    for (const el of focaveis) {
      el.focus();
      expect(el).toHaveFocus();
      expect(el).not.toHaveAttribute("tabindex", "-1");
    }
  });
});
