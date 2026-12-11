import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import GoalsPage from "./GoalsPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const meta = {
  id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
  kind: "goal",
  name: "Viagem ao Japão",
  targetAmount: 1000000,
  currentAmount: 750000,
  monthlyRequired: 125000,
  progressBp: 7500,
  reachedMilestones: [25, 50, 75],
  nextMilestone: 100,
  roundingStepCents: 0,
};
const cofrinho = {
  id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
  kind: "piggy_bank",
  name: "Cofrinho do troco",
  targetAmount: 50000,
  currentAmount: 0,
  monthlyRequired: 0,
  progressBp: 0,
  reachedMilestones: [],
  nextMilestone: 25,
  roundingStepCents: 100,
};
const marcos = [25, 50, 75, 100];

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function Toggle() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return (
    <button type="button" onClick={toggleDiscrete} aria-pressed={isDiscrete}>
      Modo discreto
    </button>
  );
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <Toggle />
        <GoalsPage />
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("GoalsPage (HX6-06)", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => cleanup());

  it("mostra carregando enquanto a lista não chega", () => {
    apiMock.GET.mockImplementation(() => new Promise(() => {}));
    renderPage();
    expect(screen.getByRole("status", { name: "Carregando metas…" })).toBeInTheDocument();
  });

  it("meta a 75%: barra acessível, valores, mensal e marcos 25/50/75 ativos", async () => {
    apiMock.GET.mockResolvedValue(ok({ itens: [meta, cofrinho], marcos }));
    renderPage();
    const card = (await screen.findByText("Viagem ao Japão")).closest("li") as HTMLElement;
    const bar = within(card).getByRole("progressbar", { name: "Viagem ao Japão" });
    expect(bar).toHaveAttribute("aria-valuenow", "75");
    expect(within(card).getByText("75% concluído", { selector: "p" })).toBeInTheDocument();
    expect(within(card).getByText("R$ 7.500,00")).toBeInTheDocument();
    expect(within(card).getByText("R$ 10.000,00")).toBeInTheDocument();
    expect(within(card).getByText("R$ 1.250,00")).toBeInTheDocument();
    expect(within(card).getByText("25% atingido")).toBeInTheDocument();
    expect(within(card).getByText("50% atingido")).toBeInTheDocument();
    expect(within(card).getByText("75% atingido")).toBeInTheDocument();
    expect(within(card).getByText("100% pendente")).toBeInTheDocument();
  });

  it("cofrinho a 0%: sem marco atingido e sem valor mensal", async () => {
    apiMock.GET.mockResolvedValue(ok({ itens: [meta, cofrinho], marcos }));
    renderPage();
    const card = (await screen.findByText("Cofrinho do troco")).closest("li") as HTMLElement;
    expect(within(card).getByRole("progressbar")).toHaveAttribute("aria-valuenow", "0");
    expect(within(card).queryByText(/atingido/)).not.toBeInTheDocument();
    expect(within(card).getAllByText(/pendente/)).toHaveLength(4);
    expect(within(card).queryByText(/Poupar por mês/)).not.toBeInTheDocument();
  });

  it("estado vazio", async () => {
    apiMock.GET.mockResolvedValue(ok({ itens: [], marcos }));
    renderPage();
    expect(await screen.findByText("Nenhuma meta ou cofrinho cadastrado")).toBeInTheDocument();
  });

  it("erro 500: mensagem segura e botão Tentar novamente que refaz a busca", async () => {
    apiMock.GET.mockResolvedValue({
      error: { error: { code: "interno", message: "detalhe interno" } },
      response: new Response(null, { status: 500 }),
    });
    renderPage();
    // 5xx é repetido 2x pelo shouldRetry (1 s + 2 s de espera) antes de mostrar o erro.
    expect(await screen.findByText("Não foi possível carregar", {}, { timeout: 6000 })).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
    apiMock.GET.mockResolvedValue(ok({ itens: [meta], marcos }));
    fireEvent.click(screen.getByRole("button", { name: /Tentar novamente/ }));
    expect(await screen.findByText("Viagem ao Japão")).toBeInTheDocument();
  }, 12000);

  it("modo discreto esconde os valores monetários", async () => {
    apiMock.GET.mockResolvedValue(ok({ itens: [meta], marcos }));
    renderPage();
    await screen.findByText("Viagem ao Japão");
    fireEvent.click(screen.getByRole("button", { name: "Modo discreto" }));
    await waitFor(() => expect(screen.queryByText("R$ 7.500,00")).not.toBeInTheDocument());
    expect(screen.getAllByText("Valor oculto pelo modo discreto").length).toBeGreaterThan(0);
  });
});
