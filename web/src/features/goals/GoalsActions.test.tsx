import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import GoalsPage from "./GoalsPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn(), PUT: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const GOAL_ID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";

function summary(currentAmount: number, progressBp: number) {
  return {
    id: GOAL_ID,
    kind: "goal",
    name: "Viagem ao Japão",
    targetAmount: 1000000,
    currentAmount,
    monthlyRequired: 0,
    progressBp,
    reachedMilestones: [],
    roundingStepCents: 100,
  };
}

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status }) };
}

function fundView(monthsWithData: number) {
  return {
    averageMonthlyExpense: 300000,
    monthsWithData,
    targetAmount: 1800000,
    currentAmount: 600000,
    deficit: 1200000,
    monthlyRequired: 100000,
  };
}

const suggestion = {
  competencia: "2026-12",
  roundingTotal: 4300,
  roundingPerGoal: 4300,
  availableSurplus: 50000,
  allocations: [{ goalId: GOAL_ID, name: "Viagem ao Japão", suggestedAmount: 50000, reason: "Sobra do mês" }],
};

/** Estado do "servidor" simulado: o aporte muda o valor que a lista devolve. */
function setupApi(monthsWithData = 6) {
  let current = 100000;
  apiMock.GET.mockImplementation((path: string) => {
    if (path === "/api/v1/goals/emergency-fund") return Promise.resolve(ok(fundView(monthsWithData)));
    if (path === "/api/v1/goals/suggestions") return Promise.resolve(ok(suggestion));
    return Promise.resolve(
      ok({ itens: [summary(current, Math.floor((current * 10000) / 1000000))], marcos: [25, 50, 75, 100] }),
    );
  });
  apiMock.POST.mockImplementation((_path: string, opts: { body: { kind: string; amount: number } }) => {
    if (opts.body.kind === "deposit") current += opts.body.amount;
    return Promise.resolve(ok(summary(current, 0), 201));
  });
  apiMock.PUT.mockResolvedValue(ok(fundView(monthsWithData)));
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <ToastProvider>
        <DiscreteModeProvider>
          <GoalsPage />
        </DiscreteModeProvider>
      </ToastProvider>
    </QueryClientProvider>,
  );
}

describe("GoalsPage ações (HX6-07)", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => cleanup());

  it("avisa quando a reserva tem menos de 6 meses de dados", async () => {
    setupApi(2);
    renderPage();
    const note = await screen.findByRole("note");
    expect(note).toHaveTextContent("Só há 2 meses com dados");
  });

  it("não mostra o aviso com 6 meses de dados", async () => {
    setupApi(6);
    renderPage();
    await screen.findByText("Média de gastos (6 meses)");
    expect(screen.queryByRole("note")).not.toBeInTheDocument();
  });

  it("ajusta os meses da reserva (1..36) e rejeita valor fora da faixa", async () => {
    setupApi(6);
    renderPage();
    const input = await screen.findByLabelText("Meses de reserva");
    fireEvent.change(input, { target: { value: "40" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar reserva" }));
    expect(await screen.findByText("Informe de 1 a 36 meses.")).toBeInTheDocument();
    expect(apiMock.PUT).not.toHaveBeenCalled();
    fireEvent.change(input, { target: { value: "9" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar reserva" }));
    await waitFor(() =>
      expect(apiMock.PUT).toHaveBeenCalledWith("/api/v1/goals/emergency-fund", { body: { emergencyMonths: 9 } }),
    );
  });

  it("confirmar aporte sugerido envia o depósito e atualiza o progresso", async () => {
    setupApi();
    renderPage();
    const card = (await screen.findByText("Viagem ao Japão", { selector: "h2" })).closest("li") as HTMLElement;
    expect(within(card).getByText("R$ 1.000,00")).toBeInTheDocument();
    fireEvent.click(await screen.findByRole("button", { name: "Confirmar aporte em Viagem ao Japão" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith(
        "/api/v1/goals/{id}/contributions",
        expect.objectContaining({
          params: { path: { id: GOAL_ID } },
          body: expect.objectContaining({ kind: "deposit", amount: 50000 }),
        }),
      ),
    );
    await waitFor(() => expect(within(card).getByText("R$ 1.500,00")).toBeInTheDocument());
  });

  it("resgate acima do saldo: 409 mostra erro claro no campo e mantém o formulário", async () => {
    setupApi();
    apiMock.POST.mockResolvedValue({
      error: { error: { code: "saldo_insuficiente", message: "detalhe interno" } },
      response: new Response(null, { status: 409 }),
    });
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Aporte ou resgate em Viagem ao Japão" }));
    fireEvent.change(screen.getByLabelText("Operação"), { target: { value: "withdraw" } });
    const amount = screen.getByLabelText("Valor");
    fireEvent.change(amount, { target: { value: "99999,00" } });
    fireEvent.click(screen.getByRole("button", { name: "Confirmar" }));
    expect(
      await screen.findByText("Saldo insuficiente: o resgate é maior que o valor guardado."),
    ).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
    expect(amount).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("form", { name: "Aporte ou resgate" })).toBeInTheDocument();
  });

  it("cria uma meta com valor em centavos e fecha o formulário", async () => {
    setupApi();
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /Nova meta/ }));
    fireEvent.click(screen.getByRole("button", { name: "Criar" }));
    expect(await screen.findByText("Informe o nome.")).toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Reforma" } });
    fireEvent.change(screen.getByLabelText("Valor alvo"), { target: { value: "2.500,50" } });
    fireEvent.click(screen.getByRole("button", { name: "Criar" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/goals", {
        body: { kind: "goal", name: "Reforma", targetAmount: 250050, roundingStepCents: 0 },
      }),
    );
    await waitFor(() => expect(screen.queryByRole("form", { name: "Nova meta ou cofrinho" })).not.toBeInTheDocument());
  });
});
