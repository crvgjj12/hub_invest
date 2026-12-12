import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { ToastProvider } from "@/components/ui/Toast";
import { BudgetYearTab } from "./BudgetYearTab";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PUT: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const MERCADO = "cccccccc-cccc-4ccc-8ccc-cccccccccccc";
const ANO = 2026;

function meses(orcado: number, gasto: number) {
  return Array.from({ length: 12 }, (_, idx) => ({
    competencia: `${ANO}-${String(idx + 1).padStart(2, "0")}`,
    orcado: idx === 0 ? orcado : 0,
    gasto,
  }));
}

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status: status === 204 ? 200 : status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function LigarDiscreto() {
  const { toggleDiscrete } = useDiscreteMode();
  return <button onClick={toggleDiscrete}>Alternar discreto</button>;
}

function renderTab() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <LigarDiscreto />
          <BudgetYearTab ano={ANO} />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("BudgetYearTab (HX3-07)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    apiMock.POST.mockResolvedValue(ok(undefined, 204));
  });
  afterEach(() => {
    cleanup();
  });

  it("monta a grade com cabeçalhos de linha e de coluna", async () => {
    apiMock.GET.mockResolvedValue(
      ok({
        ano: ANO,
        linhas: [{ categoryId: MERCADO, categoryName: "Mercado", meses: meses(50000, 45000) }],
      }),
    );
    renderTab();

    expect(await screen.findByRole("rowheader", { name: "Mercado" })).toBeInTheDocument();
    const colunas = screen.getAllByRole("columnheader").map((th) => th.textContent);
    expect(colunas).toEqual([
      "Categoria",
      "jan",
      "fev",
      "mar",
      "abr",
      "mai",
      "jun",
      "jul",
      "ago",
      "set",
      "out",
      "nov",
      "dez",
      "Ação",
    ]);
  });

  it("mostra estado vazio quando o ano não tem orçamento", async () => {
    apiMock.GET.mockResolvedValue(ok({ ano: ANO, linhas: [] }));
    renderTab();

    expect(await screen.findByText("Nenhum orçamento no ano")).toBeInTheDocument();
  });

  it("mostra erro com tentar de novo", async () => {
    apiMock.GET.mockResolvedValue(fail(500, { error: { code: "erro_interno" } }));
    renderTab();

    expect(await screen.findByText("Não foi possível carregar", {}, { timeout: 5000 })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar/i })).toBeInTheDocument();
  });

  it("só repete nos 12 meses depois da confirmação", async () => {
    apiMock.GET.mockResolvedValue(
      ok({
        ano: ANO,
        linhas: [{ categoryId: MERCADO, categoryName: "Mercado", meses: meses(50000, 45000) }],
      }),
    );
    renderTab();

    await screen.findByText("Mercado");
    fireEvent.click(screen.getByRole("button", { name: "Repetir valor nos 12 meses de Mercado" }));

    expect(screen.getByRole("alertdialog")).toHaveTextContent("sobrescreve");
    expect(apiMock.POST).not.toHaveBeenCalled();

    const dialogo = screen.getByRole("alertdialog");
    fireEvent.click(within(dialogo).getByRole("button", { name: "Confirmar" }));

    await waitFor(() => expect(apiMock.POST).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.POST.mock.calls[0]!;
    expect(path).toBe("/api/v1/budgets/fill");
    expect(opcoes.body).toEqual({ categoryId: MERCADO, ano: ANO, amount: 50000, rollover: false });
  });

  it.each([
    ["ligado", true],
    ["desligado", false],
  ])("confirmação de repetir respeita o modo discreto %s", async (_nome, discreto) => {
    apiMock.GET.mockResolvedValue(
      ok({
        ano: ANO,
        linhas: [{ categoryId: MERCADO, categoryName: "Mercado", meses: meses(50000, 45000) }],
      }),
    );
    renderTab();

    await screen.findByText("Mercado");
    if (discreto) fireEvent.click(screen.getByRole("button", { name: "Alternar discreto" }));
    fireEvent.click(screen.getByRole("button", { name: "Repetir valor nos 12 meses de Mercado" }));

    const dialogo = screen.getByRole("alertdialog");
    if (discreto) expect(dialogo.textContent).not.toMatch(/R\$\s*\d/);
    else expect(dialogo.textContent).toMatch(/R\$\s*500,00/);

    fireEvent.click(within(dialogo).getByRole("button", { name: "Confirmar" }));
    await waitFor(() => expect(apiMock.POST).toHaveBeenCalledTimes(1));
    expect(apiMock.POST.mock.calls[0]![1].body.amount).toBe(50000);
  });
});
