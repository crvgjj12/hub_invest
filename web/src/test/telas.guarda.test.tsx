// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppRoutes } from "@/App";
import fonteDoApp from "@/App.tsx?raw";
import type { components } from "@/api/schema.gen";
import { ToastProvider } from "@/components/ui/Toast";
import { AuthContext, type AuthContextValue } from "@/contexts/auth";
import { DiscreteModeContext } from "@/contexts/discreteMode";
import { ThemeProvider } from "@/contexts/ThemeContext";

/*
 * Guarda de todas as telas (H24). Rota nova no App.tsx entra em TELAS, senão o
 * primeiro teste falha. Teclado e leitor de tela ficam no gate manual (H25).
 */
const TELAS = [
  { rota: "/", buscaDados: true, temDinheiro: false }, // vira true com a #1831
  { rota: "/transacoes", buscaDados: true, temDinheiro: true },
  { rota: "/recorrencias", buscaDados: true, temDinheiro: true },
  { rota: "/cartoes", buscaDados: true, temDinheiro: true },
  { rota: "/orcamento", buscaDados: true, temDinheiro: true },
  { rota: "/metas", buscaDados: true, temDinheiro: true },
  { rota: "/vencimentos", buscaDados: true, temDinheiro: true },
  { rota: "/contas", buscaDados: true, temDinheiro: true },
  { rota: "/importar", buscaDados: false, temDinheiro: false },
  { rota: "/regras", buscaDados: true, temDinheiro: false },
  { rota: "/historico", buscaDados: true, temDinheiro: true },
  { rota: "/assinaturas", buscaDados: true, temDinheiro: true },
  { rota: "/imposto-de-renda", buscaDados: true, temDinheiro: true },
  { rota: "/privacidade", buscaDados: false, temDinheiro: false },
];

const ROTAS_SEM_LOGIN = ["/login", "/redefinir-senha", "*"];

type S = components["schemas"];

const VALOR = 123456789;
const ID = "00000000-0000-4000-8000-000000000001";
const DATA = "2026-12-10";
const MES = "2026-12";
const quando = { createdAt: "2026-12-01T12:00:00Z", updatedAt: "2026-12-01T12:00:00Z" };

const conta: S["Account"] = {
  id: ID,
  name: "Conta de teste",
  kind: "checking",
  openingBalance: VALOR,
  balance: VALOR,
  ...quando,
};
const cartao: S["Card"] = {
  id: ID,
  name: "Cartão de teste",
  limit: VALOR,
  availableLimit: VALOR,
  closingDay: 5,
  dueDay: 15,
  ...quando,
};
const transacao: S["Transaction"] = {
  id: ID,
  kind: "expense",
  amount: VALOR,
  date: DATA,
  competencia: MES,
  status: "posted",
  description: "Compra de teste",
  ...quando,
};
const recorrencia: S["Recurrence"] = {
  id: ID,
  kind: "expense",
  amount: VALOR,
  description: "Assinatura de teste",
  dayOfMonth: 10,
  startCompetencia: MES,
  active: true,
  ...quando,
};

const paginaVazia = { items: [] };

const RESPOSTAS: Record<string, unknown> = {
  "/api/v1/subscriptions": {
    competencia: MES,
    totalMensal: VALOR,
    totalAnual: VALOR,
    totalSemUso: VALOR,
    items: [
      {
        key: "assinatura de teste",
        rotulo: "Assinatura de teste",
        ultimoValor: VALOR,
        ultimaCobranca: DATA,
        mesesCobrados: 3,
        ativa: true,
        status: "normal",
        alerts: [],
      },
    ],
  } satisfies S["SubscriptionList"],
  "/api/health": { status: "ok", version: "test" },
  "/api/v1/accounts": { items: [conta] } satisfies S["AccountPage"],
  "/api/v1/categories": paginaVazia satisfies S["CategoryPage"],
  "/api/v1/cost-centers": paginaVazia satisfies S["CostCenterList"],
  "/api/v1/transactions": { items: [transacao] } satisfies S["TransactionPage"],
  "/api/v1/recurrences": { items: [recorrencia] } satisfies S["RecurrencePage"],
  "/api/v1/cards": { items: [cartao] } satisfies S["CardPage"],
  "/api/v1/cards/closing-alerts": {
    asOf: DATA,
    items: [
      {
        cardId: ID,
        cardName: "Cartão de teste",
        closingDate: DATA,
        dueDate: DATA,
        daysUntilClosing: 2,
        currentInvoiceTotal: VALOR,
      },
    ],
  } satisfies S["ClosingAlertList"],
  [`/api/v1/cards/${ID}/best-purchase-day`]: {
    day: 6,
    nextInvoiceCompetencia: MES,
  } satisfies S["BestPurchaseDay"],
  "/api/v1/budgets": {
    competencia: MES,
    renda: VALOR,
    orcadoTotal: VALOR,
    faltaDistribuir: VALOR,
    itens: [
      {
        categoryId: ID,
        categoryName: "Mercado",
        orcado: VALOR,
        rollover: false,
        sobraAnterior: 0,
        gasto: VALOR,
        disponivel: VALOR,
        percentual: 100,
        limiarAtual: 100,
        limiarAvisado: 100,
      },
    ],
    provisoes: [{ seasonalExpenseId: ID, name: "IPVA", categoryId: ID, amount: VALOR }],
  } satisfies S["BudgetMonth"],
  "/api/v1/goals": {
    itens: [
      {
        id: ID,
        kind: "goal",
        name: "Viagem",
        targetAmount: VALOR,
        currentAmount: VALOR,
        monthlyRequired: VALOR,
        progressBp: 5000,
        reachedMilestones: [25, 50],
        roundingStepCents: 0,
      },
    ],
    marcos: [25, 50, 75, 100],
  } satisfies S["GoalList"],
  "/api/v1/goals/emergency-fund": {
    averageMonthlyExpense: VALOR,
    monthsWithData: 6,
    targetAmount: VALOR,
    currentAmount: VALOR,
    deficit: VALOR,
  },
  "/api/v1/goals/suggestions": {
    competencia: MES,
    roundingTotal: VALOR,
    roundingPerGoal: VALOR,
    availableSurplus: VALOR,
    allocations: [{ goalId: ID, name: "Viagem", suggestedAmount: VALOR, reason: "Teste" }],
  } satisfies S["GoalSuggestions"],
  "/api/v1/bills": {
    competencia: MES,
    aPagar: VALOR,
    aReceber: VALOR,
    atrasado: VALOR,
    itens: [
      {
        origem: "transaction",
        id: ID,
        descricao: "Aluguel",
        tipo: "pagar",
        valor: VALOR,
        vencimento: DATA,
        status: "atrasado",
        diasAtraso: 2,
        multa: VALOR,
        juros: VALOR,
        totalDevido: VALOR,
      },
    ],
  },
  "/api/v1/category-rules": { itens: [] } satisfies S["CategoryRuleList"],
  "/api/v1/category-rules/suggestions": { itens: [] },
  "/api/v1/history/months": {
    months: [{ competencia: MES, receitas: VALOR, despesas: VALOR, saldo: 0, topCategorias: [] }],
  } satisfies S["HistoryTimeline"],
  [`/api/v1/history/months/${MES}/summary`]: {
    competencia: MES,
    receitas: VALOR,
    despesas: VALOR,
    sobra: 0,
    comparacaoMesAnterior: { receitasBp: 0, despesasBp: 0 },
    media3Meses: { receitas: VALOR, despesas: VALOR },
    porCategoria: [],
    insights: [],
  } satisfies S["MonthSummary"],
  "/api/v1/tax/category-marks": { items: [] } satisfies S["TaxCategoryMarkList"],
  "/api/v1/tax/report": {
    year: 2025,
    total: VALOR,
    withoutReceipt: 1,
    groups: [
      {
        group: "health",
        total: VALOR,
        categories: [
          {
            categoryId: ID,
            name: "Farmácia",
            total: VALOR,
            items: [
              {
                transactionId: ID,
                occurredOn: DATA,
                description: "Gasto de teste",
                kind: "expense",
                amount: VALOR,
                attachments: [],
              },
            ],
          },
        ],
      },
    ],
    documents: [],
  } satisfies S["TaxReport"],
};

type Modo = "pendente" | "erro" | "ok";

function simularApi(modo: Modo) {
  vi.stubGlobal(
    "fetch",
    vi.fn((input: RequestInfo | URL) => {
      const url = input instanceof Request ? input.url : String(input);
      const caminho = new URL(url, window.location.origin).pathname;
      if (modo === "pendente") return new Promise<Response>(() => {});
      const corpo = RESPOSTAS[caminho];
      const status = modo === "erro" ? 500 : corpo === undefined ? 404 : 200;
      return Promise.resolve(
        new Response(
          JSON.stringify(status === 200 ? corpo : { error: { code: "falha", message: "falha" } }),
          { status, headers: { "Content-Type": "application/json" } },
        ),
      );
    }),
  );
}

const sessao: AuthContextValue = {
  status: "authenticated",
  configError: null,
  lockReason: null,
  mfaFactorId: null,
  autoLockMinutes: 15,
  setAutoLockMinutes: vi.fn(),
  retryConfig: vi.fn(),
  signInWithPassword: vi.fn(),
  requestPasswordReset: vi.fn(),
  enrollTotp: vi.fn(),
  verifyTotp: vi.fn(),
  applyRecoveryTokens: vi.fn(),
  completePasswordRecovery: vi.fn(),
  lockSession: vi.fn().mockResolvedValue(undefined),
};

function ModoDiscreto({ ligado, children }: { ligado: boolean; children: ReactNode }) {
  return (
    <DiscreteModeContext.Provider
      value={{ isDiscrete: ligado, toggleDiscrete: () => {}, setDiscrete: () => {} }}
    >
      {children}
    </DiscreteModeContext.Provider>
  );
}

async function abrir(rota: string, discreto = false) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false, retryDelay: 0 } } });
  render(
    <QueryClientProvider client={qc}>
      <AuthContext.Provider value={sessao}>
        <ThemeProvider>
          <ModoDiscreto ligado={discreto}>
            <ToastProvider>
              <MemoryRouter initialEntries={[rota]}>
                <AppRoutes />
              </MemoryRouter>
            </ToastProvider>
          </ModoDiscreto>
        </ThemeProvider>
      </AuthContext.Provider>
    </QueryClientProvider>,
  );
  // As telas são lazy: o h1 só existe depois que o módulo carrega.
  await screen.findByRole("heading", { level: 1 }, { timeout: 5000 });
  const principal = document.getElementById("conteudo-principal");
  if (!principal) throw new Error(`${rota}: sem #conteudo-principal`);
  return { qc, principal: within(principal) };
}

const quantosH1 = () => document.querySelectorAll("h1").length;

/** Tudo que a tela põe no DOM, inclusive o valor dos campos. */
function textoDaTela() {
  const campos = [...document.querySelectorAll<HTMLInputElement>("input, textarea, select")];
  return [document.body.innerHTML, ...campos.map((c) => c.value)].join("\n");
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("guarda de todas as telas (H24)", () => {
  it("rota nova entra na guarda", () => {
    const noApp = [...fonteDoApp.matchAll(/path="([^"]+)"/g)]
      .map((m) => m[1] ?? "")
      .filter((p) => !ROTAS_SEM_LOGIN.includes(p));
    const naGuarda = TELAS.map((t) => t.rota);

    expect({
      faltamEmTELAS: noApp.filter((p) => !naGuarda.includes(p)),
      sobramEmTELAS: naGuarda.filter((p) => !noApp.includes(p)),
    }).toEqual({ faltamEmTELAS: [], sobramEmTELAS: [] });
  });

  describe.each(TELAS.filter((t) => t.buscaDados))("$rota", ({ rota }) => {
    it("carregando: avisa e tem um único h1", async () => {
      simularApi("pendente");
      const { principal } = await abrir(rota);

      expect((await principal.findAllByRole("status")).length).toBeGreaterThan(0);
      expect(quantosH1()).toBe(1);
    });

    it("erro 500: alerta e tem um único h1", async () => {
      simularApi("erro");
      const { principal } = await abrir(rota);

      expect((await principal.findAllByRole("alert")).length).toBeGreaterThan(0);
      expect(quantosH1()).toBe(1);
    });
  });

  it.each(TELAS.filter((t) => !t.buscaDados))("$rota: tem um único h1", async ({ rota }) => {
    simularApi("ok");
    await abrir(rota);

    expect(quantosH1()).toBe(1);
  });

  describe.each(TELAS.filter((t) => t.temDinheiro))("$rota: dinheiro", ({ rota }) => {
    it("modo discreto desligado: o valor chega à tela", async () => {
      simularApi("ok");
      const { qc } = await abrir(rota);

      await waitFor(() => expect(qc.isFetching()).toBe(0));
      await waitFor(() => expect(textoDaTela()).toContain("1.234.567,89"));
    });

    it("modo discreto ligado: o valor não vai ao DOM", async () => {
      simularApi("ok");
      const { qc, principal } = await abrir(rota, true);

      await waitFor(() => expect(qc.isFetching()).toBe(0));
      expect(
        (await principal.findAllByText("Valor oculto pelo modo discreto")).length,
      ).toBeGreaterThan(0);
      expect(textoDaTela()).not.toContain("1.234.567");
      expect(textoDaTela()).not.toContain("1234567");
    });
  });
});
