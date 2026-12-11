import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { ToastProvider } from "@/components/ui/Toast";
import BudgetsPage from "./BudgetsPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PUT: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const MERCADO = "cccccccc-cccc-4ccc-8ccc-cccccccccccc";

const categoriaMercado = {
  id: MERCADO,
  name: "Mercado",
  kind: "expense",
  nature: "variable",
  parentId: null,
};

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status: status === 204 ? 200 : status }) };
}
function page(items: unknown[]) {
  return ok({ items, page: { hasMore: false } });
}

function rota() {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/budgets") {
      return ok({
        competencia: "2026-12",
        renda: 300000,
        orcadoTotal: 0,
        faltaDistribuir: 300000,
        itens: [],
        provisoes: [
          {
            seasonalExpenseId: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
            name: "IPTU",
            categoryId: MERCADO,
            amount: 33334,
          },
        ],
      });
    }
    if (path === "/api/v1/budgets/year") {
      return ok({
        ano: 2026,
        linhas: [
          {
            categoryId: MERCADO,
            categoryName: "Mercado",
            meses: Array.from({ length: 12 }, (_, idx) => ({
              competencia: `2026-${String(idx + 1).padStart(2, "0")}`,
              orcado: idx === 0 ? 50000 : 0,
              gasto: 0,
            })),
          },
        ],
      });
    }
    if (path === "/api/v1/budgets/{competencia}/model-50-30-20") {
      return ok({
        renda: 300000,
        necessidades: 150000,
        desejos: 90000,
        guardar: 60000,
        orcadoFixo: 0,
        orcadoVariavel: 0,
      });
    }
    if (path === "/api/v1/categories") return page([categoriaMercado]);
    return page([]);
  });
  apiMock.POST.mockImplementation(async (path: string) =>
    path === "/api/v1/seasonal-expenses" ? ok({}, 201) : ok({}, 204),
  );
  apiMock.PATCH.mockResolvedValue(ok({}));
  apiMock.DELETE.mockResolvedValue(ok(undefined, 204));
}

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <BudgetsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("BudgetsPage abas e provisões (HX3-07)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    rota();
  });
  afterEach(() => {
    cleanup();
  });

  it("mostra a provisão sazonal na tela do mês", async () => {
    renderPage();

    expect(await screen.findByText("Guardar para IPTU")).toBeInTheDocument();
    expect(screen.getByText("R$ 333,34")).toBeInTheDocument();
  });

  it("abre a aba Ano e mostra a grade anual", async () => {
    renderPage();

    await screen.findByText("Guardar para IPTU");
    fireEvent.click(screen.getByRole("tab", { name: "Ano" }));

    expect(await screen.findByRole("heading", { name: "Grade do ano 2026" })).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Ano" })).toHaveAttribute("aria-selected", "true");
  });

  it("troca de aba com as setas do teclado", async () => {
    renderPage();

    const tabMes = await screen.findByRole("tab", { name: "Mês" });
    expect(tabMes).toHaveAttribute("aria-selected", "true");
    fireEvent.keyDown(tabMes, { key: "ArrowRight" });

    expect(await screen.findByRole("tab", { name: "Ano" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(await screen.findByRole("heading", { name: "Grade do ano 2026" })).toBeInTheDocument();
  });
});
