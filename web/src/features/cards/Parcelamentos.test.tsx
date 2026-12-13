import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import TransactionsPage from "../transactions/TransactionsPage";
import CardsPage from "./CardsPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const CARD = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const PLANO = "99999999-9999-4999-8999-999999999999";
const card = {
  id: CARD,
  name: "Nubank Roxo",
  limit: 500000,
  availableLimit: 320000,
  closingDay: 3,
  dueDay: 10,
  paymentAccountId: null,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};
const parcela = {
  id: "22222222-2222-4222-8222-222222222222",
  kind: "expense" as const,
  amount: 33334,
  date: "2026-12-01",
  competencia: "2026-12",
  status: "planned" as const,
  description: "Geladeira 1/3",
  installmentPlanId: PLANO,
  createdAt: "2026-12-01T10:00:00Z",
  updatedAt: "2026-12-01T10:00:00Z",
};

const ok = (data: unknown) => ({ data, response: new Response(null, { status: 200 }) });
const fail = (status: number, body: unknown) => ({ error: body, response: new Response(null, { status }) });
const page = (items: unknown[]) => ok({ items, page: { hasMore: false } });

// R$ 1.000,00 em 3x: o resto (1 centavo) fica na 1ª parcela.
const previa = {
  total: 100000,
  count: 3,
  parts: [
    { number: 1, amount: 33334, competencia: "2026-12" },
    { number: 2, amount: 33333, competencia: "2027-01" },
    { number: 3, amount: 33333, competencia: "2027-02" },
  ],
};

function Toggle() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return (
    <button type="button" onClick={toggleDiscrete} aria-pressed={isDiscrete}>
      Modo discreto
    </button>
  );
}

function renderUi(ui: React.ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <Toggle />
          {ui}
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

async function abrirPainel() {
  await screen.findByText("Nubank Roxo");
  fireEvent.click(screen.getByRole("button", { name: "Compra parcelada em Nubank Roxo" }));
  return screen.findByRole("form", { name: "Compra parcelada em Nubank Roxo" });
}

function preencher(total: string, count: string) {
  fireEvent.change(screen.getByLabelText("Valor total"), { target: { value: total } });
  fireEvent.change(screen.getByLabelText("Total de parcelas (1 a 48)"), { target: { value: count } });
}

describe("Parcelamentos (H10)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/cards") return page([card]);
      if (path === "/api/v1/cards/{id}/best-purchase-day") return ok({ day: 4, nextInvoiceCompetencia: "2027-01" });
      if (path === "/api/v1/transactions") return page([parcela]);
      return page([]);
    });
  });
  afterEach(() => cleanup());

  it("prévia mostra resto na 1ª parcela e esconde valores no modo discreto", async () => {
    apiMock.POST.mockResolvedValue(ok(previa));
    renderUi(<CardsPage />);
    const form = await abrirPainel();
    preencher("1000,00", "3");
    fireEvent.click(within(form).getByRole("button", { name: "Pré-visualizar" }));

    const tabela = await screen.findByRole("region", { name: "Prévia das parcelas" });
    expect(apiMock.POST).toHaveBeenCalledWith(
      "/api/v1/installments/preview",
      { body: { total: 100000, count: 3, startNumber: 1 } },
    );
    const linhas = within(tabela).getAllByRole("row");
    expect(within(linhas[1]!).getByText("1/3")).toBeInTheDocument();
    expect(within(linhas[1]!).getByText("R$ 333,34")).toBeInTheDocument();
    expect(within(linhas[2]!).getByText("R$ 333,33")).toBeInTheDocument();
    expect(tabela).toHaveFocus();

    fireEvent.click(screen.getByRole("button", { name: "Modo discreto" }));
    expect(within(tabela).queryByText("R$ 333,34")).not.toBeInTheDocument();
  });

  it("mudar o formulário descarta a prévia e não deixa confirmar dados antigos", async () => {
    apiMock.POST.mockResolvedValue(ok(previa));
    renderUi(<CardsPage />);
    const form = await abrirPainel();
    preencher("1000,00", "3");
    fireEvent.click(within(form).getByRole("button", { name: "Pré-visualizar" }));
    await screen.findByRole("region", { name: "Prévia das parcelas" });
    preencher("5000,00", "10");

    expect(screen.queryByRole("region", { name: "Prévia das parcelas" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Confirmar compra" })).not.toBeInTheDocument();
  });

  it("criação com erro de validação mostra o erro no campo e não fecha o painel", async () => {
    apiMock.POST.mockImplementation(async (path: string) => {
      if (path === "/api/v1/installments/preview") return ok(previa);
      return fail(422, { error: { code: "validacao", message: "x", fields: [{ field: "firstDate", message: "Data fora do período." }] } });
    });
    renderUi(<CardsPage />);
    const form = await abrirPainel();
    preencher("1000,00", "3");
    fireEvent.click(within(form).getByRole("button", { name: "Pré-visualizar" }));
    await screen.findByRole("region", { name: "Prévia das parcelas" });
    fireEvent.click(screen.getByRole("button", { name: "Confirmar compra" }));

    expect(await screen.findByText("Data fora do período.")).toBeInTheDocument();
    expect(screen.getByRole("form", { name: "Compra parcelada em Nubank Roxo" })).toBeInTheDocument();
  });

  it("valida contagem fora de 1..48 sem chamar a API", async () => {
    renderUi(<CardsPage />);
    const form = await abrirPainel();
    preencher("1000,00", "49");
    fireEvent.click(within(form).getByRole("button", { name: "Pré-visualizar" }));
    expect(await screen.findByText("Use de 1 a 48 parcelas.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("cria a compra e fecha o painel", async () => {
    apiMock.POST.mockImplementation(async (path: string) =>
      path === "/api/v1/installments/preview" ? ok(previa) : ok({ id: PLANO, cardId: CARD, total: 100000, count: 3, startNumber: 1, transactions: [] }),
    );
    renderUi(<CardsPage />);
    const form = await abrirPainel();
    preencher("1000,00", "3");
    fireEvent.click(within(form).getByRole("button", { name: "Pré-visualizar" }));
    await screen.findByRole("region", { name: "Prévia das parcelas" });
    fireEvent.click(screen.getByRole("button", { name: "Confirmar compra" }));
    await waitFor(() =>
      expect(screen.queryByRole("form", { name: "Compra parcelada em Nubank Roxo" })).not.toBeInTheDocument(),
    );
    expect(apiMock.POST).toHaveBeenCalledWith(
      "/api/v1/installments",
      expect.objectContaining({ body: expect.objectContaining({ cardId: CARD, total: 100000, count: 3 }) }),
    );
  });

  it("cancela o plano só depois da confirmação, avisando que parcelas pagas ficam", async () => {
    apiMock.DELETE.mockResolvedValue(ok(undefined));
    renderUi(<TransactionsPage />);
    fireEvent.click(await screen.findByRole("button", { name: "Cancelar parcelamento de Geladeira 1/3" }));
    expect(apiMock.DELETE).not.toHaveBeenCalled();
    expect(screen.getByText(/parcelas já pagas permanecem/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Confirmar cancelamento" }));
    expect(await screen.findByText("Parcelamento cancelado.")).toBeInTheDocument();
    expect(apiMock.DELETE).toHaveBeenCalledWith("/api/v1/installments/{id}", { params: { path: { id: PLANO } } });
  });

  it("mostra erro amigável quando o cancelamento falha", async () => {
    apiMock.DELETE.mockResolvedValue(fail(500, { error: { code: "interno", message: "detalhe interno" } }));
    renderUi(<TransactionsPage />);
    fireEvent.click(await screen.findByRole("button", { name: "Cancelar parcelamento de Geladeira 1/3" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar cancelamento" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("O serviço está indisponível");
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });
});
