import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import CardsPage from "./CardsPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const CARD_A = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const CARD_B = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb";
const CONTA = "11111111-1111-4111-8111-111111111111";

const cardA = {
  id: CARD_A,
  name: "Nubank Roxo",
  brand: "Mastercard",
  limit: 500000,
  availableLimit: 320000,
  closingDay: 3,
  dueDay: 10,
  paymentAccountId: null,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};
const cardB = { ...cardA, id: CARD_B, name: "Itaú Black", brand: "Visa", limit: 1000000, availableLimit: 990000, closingDay: 25, dueDay: 5 };

const account = {
  id: CONTA,
  name: "Conta Corrente BB",
  kind: "checking",
  openingBalance: 0,
  balance: 100000,
  archived: false,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

const invoices = [
  { id: "f1", cardId: CARD_A, competencia: "2026-12", status: "closed", dueDate: "2026-12-10", total: 123456, paidAmount: 23456, openAmount: 100000 },
  { id: "f2", cardId: CARD_A, competencia: "2026-11", status: "paid", total: 50000, paidAmount: 50000, openAmount: 0 },
];

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status: status === 204 ? 200 : status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}
const page = (items: unknown[]) => ok({ items, page: { hasMore: false } });

function routeGet(cards: () => unknown, invoicesResp: () => unknown = () => page(invoices)) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/cards") return cards();
    if (path === "/api/v1/cards/{id}/best-purchase-day") return ok({ day: 4, nextInvoiceCompetencia: "2027-01" });
    if (path === "/api/v1/cards/{id}/invoices") return invoicesResp();
    if (path === "/api/v1/accounts") return page([account]);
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

function linhaDoCartao(nome: string): HTMLElement {
  return screen.getByText(nome).closest("li") as HTMLElement;
}

async function abrirFaturas() {
  await screen.findByText("Nubank Roxo");
  fireEvent.click(screen.getByRole("button", { name: "Faturas de Nubank Roxo" }));
  return screen.findByRole("region", { name: "Faturas de Nubank Roxo" });
}

describe("CardsPage (H04)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });
  afterEach(() => {
    cleanup();
  });

  it("mostra carregando enquanto a lista não chega", () => {
    apiMock.GET.mockImplementation(() => new Promise(() => {}));
    renderPage();
    expect(screen.getByRole("status", { name: "Carregando cartões" })).toBeInTheDocument();
  });

  it("mostra estado vazio sem cartões", async () => {
    routeGet(() => page([]));
    renderPage();
    expect(await screen.findByText("Nenhum cartão cadastrado")).toBeInTheDocument();
  });

  it("mostra erro com tentar de novo e sem a mensagem crua da API", async () => {
    routeGet(() => fail(403, { error: { code: "proibido", message: "detalhe interno" } }));
    renderPage();
    expect(await screen.findByText("Não foi possível carregar")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar/i })).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });

  it("lista 2 cartões com limite, disponível, fechamento, vencimento e melhor dia", async () => {
    routeGet(() => page([cardA, cardB]));
    renderPage();
    await screen.findByText("Nubank Roxo");
    expect(screen.getByText("Itaú Black")).toBeInTheDocument();
    const a = within(linhaDoCartao("Nubank Roxo"));
    expect(a.getByText("R$ 5.000,00")).toBeInTheDocument();
    expect(a.getByText("R$ 3.200,00")).toBeInTheDocument();
    expect(a.getByText("dia 3")).toBeInTheDocument();
    expect(a.getByText("dia 10")).toBeInTheDocument();
    expect(await a.findByText("Melhor dia de compra: dia 4")).toBeInTheDocument();
  });

  it("nome hostil do cartão aparece como texto", async () => {
    routeGet(() => page([{ ...cardA, name: '<img src=x onerror="alert(1)">' }]));
    const { container } = renderPage();
    expect(await screen.findByText('<img src=x onerror="alert(1)">')).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
  });

  it("criar envia o corpo certo em centavos, com a conta de pagamento", async () => {
    routeGet(() => page([]));
    apiMock.POST.mockResolvedValue(ok(cardA, 201));
    renderPage();
    await screen.findByText("Nenhum cartão cadastrado");
    fireEvent.click(screen.getByRole("button", { name: "Novo cartão" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: " Nubank Roxo " } });
    fireEvent.change(screen.getByLabelText("Bandeira (opcional)"), { target: { value: "Mastercard" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "5.000,50" } });
    fireEvent.change(screen.getByLabelText("Dia de fechamento"), { target: { value: "3" } });
    fireEvent.change(screen.getByLabelText("Dia de vencimento"), { target: { value: "10" } });
    await screen.findByRole("option", { name: "Conta Corrente BB" });
    fireEvent.change(screen.getByLabelText("Conta de pagamento (opcional)"), { target: { value: CONTA } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));

    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards", {
        body: {
          name: "Nubank Roxo",
          brand: "Mastercard",
          limit: 500050,
          closingDay: 3,
          dueDay: 10,
          paymentAccountId: CONTA,
        },
      }),
    );
  });

  it("formulário inválido: erro ligado por aria-describedby, foco no 1º campo, sem chamar a API", async () => {
    routeGet(() => page([]));
    renderPage();
    await screen.findByText("Nenhum cartão cadastrado");
    fireEvent.click(screen.getByRole("button", { name: "Novo cartão" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "X" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "12,345" } });
    fireEvent.change(screen.getByLabelText("Dia de fechamento"), { target: { value: "32" } });
    fireEvent.change(screen.getByLabelText("Dia de vencimento"), { target: { value: "10" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));

    const limite = screen.getByLabelText("Limite");
    await waitFor(() => expect(limite).toHaveFocus());
    expect(limite).toHaveAttribute("aria-invalid", "true");
    expect(limite).toHaveAccessibleDescription("Use um valor como 5.000,00.");
    expect(screen.getByLabelText("Dia de fechamento")).toHaveAccessibleDescription("Use um dia entre 1 e 31.");
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("editar envia o corpo certo (PATCH com os campos alterados)", async () => {
    routeGet(() => page([cardA]));
    apiMock.PATCH.mockResolvedValue(ok(cardA));
    renderPage();
    await screen.findByText("Nubank Roxo");
    fireEvent.click(screen.getByRole("button", { name: "Editar Nubank Roxo" }));
    expect(screen.getByLabelText("Limite")).toHaveValue("R$ 5.000,00");
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Nubank Ultravioleta" } });
    fireEvent.change(screen.getByLabelText("Limite"), { target: { value: "8.000" } });
    fireEvent.change(screen.getByLabelText("Dia de vencimento"), { target: { value: "12" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));

    await waitFor(() =>
      expect(apiMock.PATCH).toHaveBeenCalledWith("/api/v1/cards/{id}", {
        params: { path: { id: CARD_A } },
        body: {
          name: "Nubank Ultravioleta",
          brand: "Mastercard",
          closingDay: 3,
          dueDay: 12,
          paymentAccountId: null,
          limit: 800000,
        },
      }),
    );
  });

  it("excluir pede confirmação e só chama a API depois de confirmar", async () => {
    routeGet(() => page([cardA]));
    apiMock.DELETE.mockResolvedValue(ok(undefined, 204));
    renderPage();
    await screen.findByText("Nubank Roxo");
    fireEvent.click(screen.getByRole("button", { name: "Excluir Nubank Roxo" }));
    expect(apiMock.DELETE).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(apiMock.DELETE).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Excluir Nubank Roxo" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar exclusão" }));
    await waitFor(() =>
      expect(apiMock.DELETE).toHaveBeenCalledWith("/api/v1/cards/{id}", {
        params: { path: { id: CARD_A } },
      }),
    );
  });

  it("abrir cartão mostra faturas por competência com total, pago, em aberto e status", async () => {
    routeGet(() => page([cardA]));
    renderPage();
    const painel = within(await abrirFaturas());
    const dez = within((await painel.findByText("2026-12")).closest("tr") as HTMLElement);
    expect(dez.getByText("Fechada")).toBeInTheDocument();
    expect(dez.getByText("R$ 1.234,56")).toBeInTheDocument();
    expect(dez.getByText("R$ 234,56")).toBeInTheDocument();
    expect(dez.getByText("R$ 1.000,00")).toBeInTheDocument();
    const nov = within(painel.getByText("2026-11").closest("tr") as HTMLElement);
    expect(nov.getByText("Paga")).toBeInTheDocument();
    expect(nov.queryByRole("button", { name: /Pagar/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Faturas de Nubank Roxo" })).toHaveAttribute("aria-expanded", "true");
  });

  it("faturas: estado vazio e erro legíveis", async () => {
    routeGet(() => page([cardA]), () => page([]));
    renderPage();
    expect(await within(await abrirFaturas()).findByText("Nenhuma fatura ainda")).toBeInTheDocument();
    cleanup();

    routeGet(() => page([cardA]), () => fail(403, { error: { code: "proibido", message: "x" } }));
    renderPage();
    const painel = within(await abrirFaturas());
    expect(await painel.findByText("Não foi possível carregar as faturas")).toBeInTheDocument();
  });

  it("pagar envia os campos de InvoicePaymentCreate com a conta do mock de contas", async () => {
    routeGet(() => page([cardA]));
    apiMock.POST.mockResolvedValue(ok({ ...invoices[0], paidAmount: 123456, openAmount: 0, status: "paid" }));
    renderPage();
    const painel = within(await abrirFaturas());
    fireEvent.click(await painel.findByRole("button", { name: "Pagar fatura 2026-12" }));
    expect(screen.getByLabelText("Valor")).toHaveValue("R$ 1.000,00");
    await screen.findByRole("option", { name: "Conta Corrente BB" });
    fireEvent.change(screen.getByLabelText("Conta"), { target: { value: CONTA } });
    fireEvent.change(screen.getByLabelText("Valor"), { target: { value: "400,10" } });
    fireEvent.change(screen.getByLabelText("Data"), { target: { value: "2026-12-09" } });
    fireEvent.click(screen.getByRole("button", { name: "Confirmar pagamento" }));

    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/cards/{id}/invoices/{competencia}/pay", {
        params: { path: { id: CARD_A, competencia: "2026-12" } },
        body: { accountId: CONTA, amount: 40010, date: "2026-12-09" },
      }),
    );
    // invalida faturas e cartões: a lista é pedida de novo
    await waitFor(() =>
      expect(apiMock.GET.mock.calls.filter(([p]) => p === "/api/v1/cards/{id}/invoices").length).toBeGreaterThan(1),
    );
    expect(apiMock.GET.mock.calls.filter(([p]) => p === "/api/v1/cards").length).toBeGreaterThan(1);
  });

  it("pagar sem conta mostra erro ligado ao campo e não chama a API", async () => {
    routeGet(() => page([cardA]));
    renderPage();
    const painel = within(await abrirFaturas());
    fireEvent.click(await painel.findByRole("button", { name: "Pagar fatura 2026-12" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar pagamento" }));
    const conta = screen.getByLabelText("Conta");
    await waitFor(() => expect(conta).toHaveFocus());
    expect(conta).toHaveAccessibleDescription("Escolha a conta que paga a fatura.");
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("modo discreto esconde limite, disponível, valores das faturas e o limite na edição", async () => {
    routeGet(() => page([cardA]));
    renderPage();
    const painel = within(await abrirFaturas());
    await painel.findByText("2026-12");
    fireEvent.click(screen.getByRole("button", { name: "Modo discreto" }));

    await waitFor(() => expect(screen.queryByText("R$ 5.000,00")).toBeNull());
    for (const v of ["R$ 3.200,00", "R$ 1.234,56", "R$ 234,56", "R$ 1.000,00"]) {
      expect(screen.queryByText(v)).toBeNull();
    }
    expect(screen.getAllByText("Valor oculto pelo modo discreto").length).toBeGreaterThanOrEqual(8);

    fireEvent.click(screen.getByRole("button", { name: "Editar Nubank Roxo" }));
    const limite = screen.getByLabelText("Limite");
    expect(limite).toHaveValue("");
    expect(limite).toHaveAttribute("placeholder", "Valor oculto");

    fireEvent.click(screen.getByRole("button", { name: "Pagar fatura 2026-12" }));
    expect(screen.getByLabelText("Valor")).toHaveValue("");
    expect(document.body.innerHTML).not.toContain("5.000,00");
    expect(document.body.innerHTML).not.toContain("1.000,00");
  });
});
