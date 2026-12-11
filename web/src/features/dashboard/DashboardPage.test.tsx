import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import type { DashboardData } from "./api";
import DashboardPage from "./DashboardPage";

const sampleDashboard: DashboardData = {
  competencia: "2026-12",
  realized: {
    income: 500000,
    expense: 210000,
    refund: 0,
    net: 290000,
  },
  planned: {
    income: 550000,
    expense: 320000,
    refund: 0,
    net: 230000,
  },
  committedPercent: 42,
  salary: 500000,
  categoryTotals: [
    { categoryId: "cat-1", name: "Mercado", color: "#22c55e", amount: 120000 },
    { categoryId: "cat-2", name: "Transporte", color: "#3b82f6", amount: 90000 },
  ],
  invoices: [
    {
      id: "inv-1",
      cardId: "card-1",
      competencia: "2026-12",
      status: "open",
      dueDate: "2026-12-20",
      total: 150000,
      paidAmount: 50000,
      openAmount: 100000,
    },
  ],
  cards: [
    {
      cardId: "card-1",
      name: "Inter Black",
      limit: 800000,
      availableLimit: 650000,
    },
  ],
  accounts: [
    { accountId: "acc-1", name: "Conta Principal", balance: 450000 },
    { accountId: "acc-2", name: "Reserva", balance: 150000 },
  ],
};

function renderPage(fetchImpl: (input: RequestInfo | URL) => Promise<Response>) {
  vi.stubGlobal("fetch", fetchImpl);
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <DiscreteModeProvider>
        <MemoryRouter>
          <DashboardPage />
        </MemoryRouter>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("DashboardPage: ligado à API B10 (H11)", () => {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("não promete patrimônio, variação nem gamificação", async () => {
    const { container } = renderPage(() =>
      Promise.resolve(
        new Response(JSON.stringify(sampleDashboard), {
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );
    await screen.findByText("Saldo em contas");
    expect(container.textContent).not.toMatch(
      /patrim[oô]nio|varia[cç][aã]o|\bXP\b|miss[aãõo]|sequ[eê]ncia|\bn[ií]vel\b|em breve/i,
    );
  });

  it("exibe saldo consolidado, previsto vs realizado separados, categorias, faturas, cartões e contas", async () => {
    renderPage(() =>
      Promise.resolve(
        new Response(JSON.stringify(sampleDashboard), {
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await screen.findByText("Saldo em contas");
    // Saldo consolidado: 450000 + 150000 = 600000 (R$ 6.000,00)
    expect(screen.getByText(/6\.000,00/)).toBeInTheDocument();
    expect(screen.getByText(/42%/)).toBeInTheDocument();

    // Realizado vs Previsto separados (realized income 5.000,00 vs planned income 5.500,00)
    expect(screen.getByText(/5\.000,00/)).toBeInTheDocument();
    expect(screen.getByText(/5\.500,00/)).toBeInTheDocument();
    expect(screen.getByText(/2\.100,00/)).toBeInTheDocument();
    expect(screen.getByText(/3\.200,00/)).toBeInTheDocument();
    expect(screen.getByText(/2\.900,00/)).toBeInTheDocument();
    expect(screen.getByText(/2\.300,00/)).toBeInTheDocument();

    // Blocos
    expect(screen.getByText("Mercado")).toBeInTheDocument();
    expect(screen.getByText("Fatura Aberta")).toBeInTheDocument();
    expect(screen.getByText("Inter Black")).toBeInTheDocument();
    expect(screen.getByText("Conta Principal")).toBeInTheDocument();
    expect(screen.getByText("Reserva")).toBeInTheDocument();
  });

  it("permite trocar de competência (mês anterior e próximo mês)", async () => {
    const urls: string[] = [];
    renderPage((input) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
      urls.push(url);
      return Promise.resolve(
        new Response(JSON.stringify(sampleDashboard), {
          headers: { "Content-Type": "application/json" },
        }),
      );
    });

    await screen.findByText("Saldo em contas");
    const initialCount = urls.length;

    fireEvent.click(screen.getByRole("button", { name: "Mês anterior" }));
    await vi.waitFor(() => {
      expect(urls.length).toBeGreaterThan(initialCount);
    });

    const prevUrl = urls[urls.length - 1];
    expect(prevUrl).toMatch(/\/api\/v1\/dashboard\?competencia=\d{4}-\d{2}/);

    const afterPrevCount = urls.length;
    fireEvent.click(screen.getByRole("button", { name: "Próximo mês" }));
    await vi.waitFor(() => {
      expect(urls.length).toBeGreaterThan(afterPrevCount);
    });
    expect(urls[urls.length - 1]).not.toEqual(prevUrl);
  });

  it("respeita o modo discreto ao alternar o botão de olho", async () => {
    renderPage(() =>
      Promise.resolve(
        new Response(JSON.stringify(sampleDashboard), {
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await screen.findByText("Saldo em contas");
    expect(screen.getByText(/6\.000,00/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Ocultar saldo" }));
    expect(screen.queryByText(/6\.000,00/)).not.toBeInTheDocument();
    expect(screen.getAllByText("Valor oculto pelo modo discreto").length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole("button", { name: "Mostrar saldo" }));
    expect(screen.getByText(/6\.000,00/)).toBeInTheDocument();
  });

  it("exibe estado de erro com retry e recupera após nova tentativa", async () => {
    let attempts = 0;
    renderPage(() => {
      attempts += 1;
      if (attempts === 1) {
        return Promise.resolve(
          new Response(JSON.stringify({ code: "internal_error", message: "falha" }), {
            status: 500,
            headers: { "Content-Type": "application/json" },
          }),
        );
      }
      return Promise.resolve(
        new Response(JSON.stringify(sampleDashboard), {
          headers: { "Content-Type": "application/json" },
        }),
      );
    });

    await screen.findByRole("alert");
    fireEvent.click(screen.getByRole("button", { name: "Tentar novamente" }));
    await screen.findByText("Saldo em contas");
    expect(attempts).toBe(2);
  });

  it("exibe EmptyState quando não há contas nem movimentação na competência", async () => {
    const emptyData: DashboardData = {
      competencia: "2026-12",
      realized: { income: 0, expense: 0, refund: 0, net: 0 },
      planned: { income: 0, expense: 0, refund: 0, net: 0 },
      categoryTotals: [],
      invoices: [],
      cards: [],
      accounts: [],
    };
    renderPage(() =>
      Promise.resolve(
        new Response(JSON.stringify(emptyData), {
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await screen.findByText("Nenhum lançamento neste mês");
  });
});
