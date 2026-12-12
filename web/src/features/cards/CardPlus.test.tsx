import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import CardsPage from "./CardsPage";
import { pctParaBps } from "./pctBps";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const TITULAR = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const ADIC = "cccccccc-cccc-4ccc-8ccc-cccccccccccc";
const ts = { createdAt: "2026-01-01T00:00:00Z", updatedAt: "2026-01-01T00:00:00Z" };

const titular = {
  id: TITULAR,
  name: "Nubank Roxo",
  limit: 500000,
  availableLimit: 320000,
  closingDay: 3,
  dueDay: 10,
  paymentAccountId: null,
  ...ts,
};
const adicional = {
  id: ADIC,
  name: "Nubank Dependente",
  limit: 100000,
  availableLimit: 100000,
  closingDay: 3,
  dueDay: 10,
  parentCardId: TITULAR,
  holderName: "Maria Souza",
  ...ts,
};
const faturaTitular = {
  id: "f1",
  cardId: TITULAR,
  competencia: "2026-12",
  status: "closed",
  total: 123456,
  paidAmount: 0,
  openAmount: 123456,
  additionalCardsTotal: 45000,
};
const faturaAdicional = { ...faturaTitular, id: "f2", cardId: ADIC };

const alerta = {
  asOf: "2026-12-01",
  items: [
    { cardId: TITULAR, cardName: "Nubank Roxo", closingDate: "2026-12-03", dueDate: "2026-12-10", daysUntilClosing: 2, currentInvoiceTotal: 222200 },
    { cardId: ADIC, cardName: "Hoje Card", closingDate: "2026-12-01", dueDate: "2026-12-08", daysUntilClosing: 0, currentInvoiceTotal: 100 },
  ],
};

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}
const page = (items: unknown[]) => ok({ items, page: { hasMore: false } });

function routeGet(opts: { alerts?: () => unknown; cards?: unknown[]; invoices?: unknown[] } = {}) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/cards") return page(opts.cards ?? [titular, adicional]);
    if (path === "/api/v1/cards/closing-alerts") return opts.alerts ? opts.alerts() : ok({ asOf: "2026-12-01", items: [] });
    if (path === "/api/v1/cards/{id}/best-purchase-day") return ok({ day: 4, nextInvoiceCompetencia: "2027-01" });
    if (path === "/api/v1/cards/{id}/invoices") return page(opts.invoices ?? [faturaTitular]);
    return page([]);
  });
}

function ToggleDiscreto() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return (
    <button type="button" onClick={toggleDiscrete} aria-pressed={isDiscrete}>
      Modo discreto
    </button>
  );
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <ToggleDiscreto />
          <CardsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

async function abrirFaturas(nome: string) {
  await screen.findByText(nome);
  fireEvent.click(screen.getByRole("button", { name: `Faturas de ${nome}` }));
  return screen.findByRole("region", { name: `Faturas de ${nome}` });
}

describe("Cartoes+ (HX5-05)", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => cleanup());

  it("pctParaBps converte % a.m. em bps inteiros, sem float", () => {
    expect(pctParaBps("2,5")).toBe(250);
    expect(pctParaBps("12.34")).toBe(1234);
    expect(pctParaBps("0,07")).toBe(7);
    expect(pctParaBps("1,005")).toBeNull();
    expect(pctParaBps("abc")).toBeNull();
  });

  it("alertas de fechamento: 'Fecha em N dias', 'Fecha hoje', vencimento e total", async () => {
    routeGet({ alerts: () => ok(alerta) });
    renderPage();
    const secao = await screen.findByRole("region", { name: "Alertas de fechamento" });
    expect(within(secao).getByText("Fecha em 2 dias")).toBeInTheDocument();
    expect(within(secao).getByText("Fecha hoje")).toBeInTheDocument();
    expect(within(secao).getByText("vence 2026-12-10")).toBeInTheDocument();
    expect(within(secao).getByText("R$ 2.222,00")).toBeInTheDocument();
  });

  it("sem alertas não mostra banner vazio; com erro mostra retry sem mensagem crua", async () => {
    routeGet();
    renderPage();
    await screen.findByText("Nubank Roxo");
    expect(screen.queryByRole("region", { name: "Alertas de fechamento" })).not.toBeInTheDocument();
    cleanup();
    routeGet({ alerts: () => fail(403, { error: { code: "proibido", message: "detalhe interno" } }) });
    renderPage();
    expect(await screen.findByText("Não foi possível carregar os alertas de fechamento")).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });

  it("agrupa o adicional sob o titular com selo, portador, sublimite e limite compartilhado", async () => {
    routeGet();
    renderPage();
    await screen.findByText("Nubank Dependente");
    const linhas = screen.getAllByRole("listitem").filter((li) => li.querySelector("dl"));
    expect(linhas.map((li) => li.querySelector("p")?.textContent)).toEqual([
      expect.stringContaining("Nubank Roxo"),
      expect.stringContaining("Nubank Dependente"),
    ]);
    const a = within(linhas[1] as HTMLElement);
    expect(a.getByText("Adicional")).toBeInTheDocument();
    expect(a.getByText("Portador: Maria Souza")).toBeInTheDocument();
    expect(a.getByText("Sublimite")).toBeInTheDocument();
    expect(a.getByText("R$ 1.000,00")).toBeInTheDocument();
    expect(a.getByText("Disponível compartilhado")).toBeInTheDocument();
    expect(a.getByText("R$ 3.200,00")).toBeInTheDocument();
  });

  it("modo discreto oculta valores de alertas e do adicional", async () => {
    routeGet({ alerts: () => ok(alerta) });
    renderPage();
    await screen.findByText("Nubank Dependente");
    fireEvent.click(screen.getByRole("button", { name: "Modo discreto" }));
    expect(screen.queryByText("R$ 2.222,00")).not.toBeInTheDocument();
    expect(screen.queryByText("R$ 3.200,00")).not.toBeInTheDocument();
    expect(screen.queryByText("R$ 1.000,00")).not.toBeInTheDocument();
  });

  it("criar adicional envia parentCardId, portador e sublimite herdando o fechamento", async () => {
    routeGet({ cards: [titular] });
    apiMock.POST.mockResolvedValue(ok(adicional, 201));
    renderPage();
    await screen.findByText("Nubank Roxo");
    fireEvent.click(screen.getByRole("button", { name: "Novo cartão" }));
    await screen.findByRole("option", { name: "Nubank Roxo" });
    fireEvent.change(screen.getByLabelText("Cartão adicional de (opcional)"), { target: { value: TITULAR } });
    expect(screen.queryByLabelText("Dia de fechamento")).not.toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Dependente" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "1.000,00" } });
    fireEvent.change(screen.getByLabelText("Nome do portador"), { target: { value: "Maria Souza" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards", {
        body: {
          name: "Dependente",
          limit: 100000,
          closingDay: 3,
          dueDay: 10,
          parentCardId: TITULAR,
          holderName: "Maria Souza",
        },
      }),
    );
  });

  it("sublimite acima do limite do titular é barrado sem chamar a API", async () => {
    routeGet({ cards: [titular] });
    renderPage();
    await screen.findByText("Nubank Roxo");
    fireEvent.click(screen.getByRole("button", { name: "Novo cartão" }));
    await screen.findByRole("option", { name: "Nubank Roxo" });
    fireEvent.change(screen.getByLabelText("Cartão adicional de (opcional)"), { target: { value: TITULAR } });
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Dep" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "5.000,01" } });
    fireEvent.change(screen.getByLabelText("Nome do portador"), { target: { value: "Maria" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("O sublimite não pode passar do limite do titular.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("alerta de fechamento no formulário: 0 a 15 dias vai no corpo; 16 é barrado", async () => {
    routeGet({ cards: [] });
    apiMock.POST.mockResolvedValue(ok(titular, 201));
    renderPage();
    await screen.findByText("Nenhum cartão cadastrado");
    fireEvent.click(screen.getByRole("button", { name: "Novo cartão" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "N" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "100,00" } });
    fireEvent.change(screen.getByLabelText("Dia de fechamento"), { target: { value: "3" } });
    fireEvent.change(screen.getByLabelText("Dia de vencimento"), { target: { value: "10" } });
    fireEvent.change(screen.getByLabelText("Alertar fechamento (dias antes: 0 a 15)"), { target: { value: "16" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Use um número de 0 a 15 dias.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Alertar fechamento (dias antes: 0 a 15)"), { target: { value: "0" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards", {
        body: { name: "N", limit: 10000, closingDay: 3, dueDay: 10, closingAlertDays: 0 },
      }),
    );
  });

  it("excluir titular com adicionais (409) mostra feedback claro", async () => {
    routeGet();
    apiMock.DELETE.mockResolvedValue(fail(409, { error: { code: "conflito", message: "detalhe interno" } }));
    renderPage();
    await screen.findByText("Nubank Roxo");
    fireEvent.click(screen.getByRole("button", { name: "Excluir Nubank Roxo" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar exclusão" }));
    expect(await screen.findByText("Este cartão titular tem adicionais. Exclua os adicionais antes.")).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });

  it("fatura do titular mostra subtotal dos adicionais e o adicional não tem Pagar", async () => {
    routeGet({ invoices: [faturaTitular] });
    renderPage();
    const painel = await abrirFaturas("Nubank Roxo");
    expect(await within(painel).findByText(/inclui adicionais/)).toBeInTheDocument();
    expect(within(painel).getByText("R$ 450,00")).toBeInTheDocument();
    expect(within(painel).getByRole("button", { name: "Pagar fatura 2026-12" })).toBeInTheDocument();
    cleanup();
    routeGet({ invoices: [faturaAdicional] });
    renderPage();
    const p2 = await abrirFaturas("Nubank Dependente");
    await within(p2).findByText("2026-12");
    expect(within(p2).queryByRole("button", { name: /Pagar fatura/ })).not.toBeInTheDocument();
    expect(within(p2).getByRole("button", { name: "Simular fatura 2026-12" })).toBeInTheDocument();
  });

  it("simulador rotativo: taxa % vira bps, mostra cronograma, totais e aviso educativo", async () => {
    routeGet();
    apiMock.POST.mockResolvedValue(
      ok({
        schedule: [{ number: 1, amount: 50000, interest: 2500, balanceAfter: 75000 }],
        totalPaid: 52500,
        totalInterest: 2500,
        notice: "x",
      }),
    );
    renderPage();
    const painel = await abrirFaturas("Nubank Roxo");
    fireEvent.click(await within(painel).findByRole("button", { name: "Simular fatura 2026-12" }));
    fireEvent.change(screen.getByLabelText("Taxa mensal (% a.m.)"), { target: { value: "2,5" } });
    fireEvent.change(screen.getByLabelText("Meses no rotativo"), { target: { value: "3" } });
    fireEvent.change(screen.getByLabelText("Pagamento inicial (opcional)"), { target: { value: "500,00" } });
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards/{id}/invoices/{competencia}/simulate", {
        params: { path: { id: TITULAR, competencia: "2026-12" } },
        body: { months: 3, revolvingRateBp: 250, paidNow: 50000 },
      }),
    );
    expect(await screen.findByText("Simulação educativa; não inclui IOF nem tarifas do banco")).toBeInTheDocument();
    expect(screen.getByText("Total pago")).toBeInTheDocument();
    expect(screen.getByText("R$ 525,00")).toBeInTheDocument();
    expect(screen.getByText("Total de juros")).toBeInTheDocument();
  });

  it("simulador rotativo: 37 meses é barrado sem POST e 36 passa", async () => {
    routeGet();
    apiMock.POST.mockResolvedValue(ok({ schedule: [], totalPaid: 0, totalInterest: 0, notice: "x" }));
    renderPage();
    const painel = await abrirFaturas("Nubank Roxo");
    fireEvent.click(await within(painel).findByRole("button", { name: "Simular fatura 2026-12" }));
    fireEvent.change(screen.getByLabelText("Meses no rotativo"), { target: { value: "37" } });
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    expect(await screen.findByText("Use de 1 a 36 meses.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Meses no rotativo"), { target: { value: "36" } });
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards/{id}/invoices/{competencia}/simulate", {
        params: { path: { id: TITULAR, competencia: "2026-12" } },
        body: { months: 36, revolvingRateBp: 0, paidNow: 0 },
      }),
    );
  });

  it("simulador parcelamento envia installments, taxa em bps e entrada; valida 2 a 36", async () => {
    routeGet();
    apiMock.POST.mockResolvedValue(ok({ schedule: [], totalPaid: 0, totalInterest: 0, notice: "x" }));
    renderPage();
    const painel = await abrirFaturas("Nubank Roxo");
    fireEvent.click(await within(painel).findByRole("button", { name: "Simular fatura 2026-12" }));
    fireEvent.click(screen.getByRole("radio", { name: "Parcelamento" }));
    fireEvent.change(screen.getByLabelText("Taxa mensal (% a.m.)"), { target: { value: "1,99" } });
    fireEvent.change(screen.getByLabelText("Número de parcelas"), { target: { value: "37" } });
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    expect(await screen.findByText("Use de 2 a 36 parcelas.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Número de parcelas"), { target: { value: "12" } });
    fireEvent.change(screen.getByLabelText("Entrada (opcional)"), { target: { value: "100,00" } });
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards/{id}/invoices/{competencia}/simulate", {
        params: { path: { id: TITULAR, competencia: "2026-12" } },
        body: { months: 1, installments: 12, installmentRateBp: 199, downPayment: 10000 },
      }),
    );
  });

  it("simulador: erro 422 mostra mensagem do campo e erro 500 não vaza detalhe", async () => {
    routeGet();
    apiMock.POST.mockResolvedValueOnce(
      fail(422, { error: { code: "validacao", message: "x", fields: [{ field: "paidNow", message: "Entrada maior que a fatura." }] } }),
    );
    renderPage();
    const painel = await abrirFaturas("Nubank Roxo");
    fireEvent.click(await within(painel).findByRole("button", { name: "Simular fatura 2026-12" }));
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    expect(await screen.findByText("Entrada maior que a fatura.")).toBeInTheDocument();
    apiMock.POST.mockResolvedValueOnce(fail(500, { error: { code: "interno", message: "detalhe interno" } }));
    fireEvent.click(screen.getByRole("button", { name: "Simular" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("O serviço está indisponível no momento");
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });
});
