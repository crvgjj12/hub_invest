import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import CategoryRulesPage from "./CategoryRulesPage";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const CAT_MERCADO = "33333333-3333-4333-8333-333333333333";
const CAT_TRANSPORTE = "44444444-4444-4444-8444-444444444444";

const categories = [
  { id: CAT_MERCADO, name: "Mercado", kind: "expense", nature: "variable" },
  { id: CAT_TRANSPORTE, name: "Transporte", kind: "expense", nature: "variable" },
];

const rule = {
  id: "55555555-5555-4555-8555-555555555555",
  pattern: "padaria",
  categoryId: CAT_MERCADO,
  createdAt: "2026-12-01T10:00:00Z",
};

const suggestion = { pattern: "uber trip", categoryId: CAT_TRANSPORTE, corrections: 3 };

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status }) };
}

function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function mockGets({
  rules = [rule],
  suggestions = [suggestion],
  rulesStatus = 200,
}: { rules?: unknown[]; suggestions?: unknown[]; rulesStatus?: number } = {}) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/categories") return ok({ items: categories, page: { hasMore: false } });
    if (path === "/api/v1/category-rules") {
      return rulesStatus === 200
        ? ok({ itens: rules })
        : fail(rulesStatus, { error: { code: "nao_implementado", message: "x" } });
    }
    if (path === "/api/v1/category-rules/suggestions") return ok({ itens: suggestions });
    throw new Error(`GET inesperado: ${path}`);
  });
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <ToastProvider>
        <CategoryRulesPage />
      </ToastProvider>
    </QueryClientProvider>,
  );
}

describe("CategoryRulesPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  afterEach(() => {
    cleanup();
  });

  it("lista regras com padrão e nome da categoria", async () => {
    mockGets();
    renderPage();
    const lista = await screen.findByRole("list", { name: "Regras cadastradas" });
    expect(lista.textContent).toContain("padaria");
    await waitFor(() => expect(lista.textContent).toContain("Mercado"));
  });

  it("mostra estado vazio sem regras e sem sugestões", async () => {
    mockGets({ rules: [], suggestions: [] });
    renderPage();
    expect(await screen.findByText("Nenhuma regra cadastrada")).toBeTruthy();
    expect(await screen.findByText("Nenhuma sugestão por enquanto")).toBeTruthy();
  });

  it("mostra estado de erro quando a API responde 501, sem quebrar a tela", async () => {
    mockGets({ rulesStatus: 501 });
    renderPage();
    expect(await screen.findByText("Não foi possível carregar as regras")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Regras de categorização" })).toBeTruthy();
  });

  it("cria regra com padrão e categoria escolhidos", async () => {
    mockGets({ rules: [] });
    apiMock.POST.mockResolvedValue(ok({ ...rule, pattern: "posto shell" }, 201));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    await screen.findByRole("option", { name: "Mercado" });
    fireEvent.change(screen.getByLabelText("Texto da descrição"), { target: { value: "  posto shell " } });
    fireEvent.change(screen.getByLabelText("Categoria"), { target: { value: CAT_TRANSPORTE } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/category-rules", {
        body: { pattern: "posto shell", categoryId: CAT_TRANSPORTE },
      }),
    );
  });

  it("valida o tamanho do texto antes de chamar a API", async () => {
    mockGets({ rules: [] });
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    fireEvent.change(screen.getByLabelText("Texto da descrição"), { target: { value: "ab" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    expect((await screen.findByRole("alert")).textContent).toContain("de 3 a 80 caracteres");
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("mostra mensagem própria quando a regra já existe (409)", async () => {
    mockGets({ rules: [] });
    apiMock.POST.mockResolvedValue(fail(409, { error: { code: "regra_duplicada", message: "x" } }));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    await screen.findByRole("option", { name: "Mercado" });
    fireEvent.change(screen.getByLabelText("Texto da descrição"), { target: { value: "padaria" } });
    fireEvent.change(screen.getByLabelText("Categoria"), { target: { value: CAT_MERCADO } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    await waitFor(() =>
      expect(screen.getByText("Já existe uma regra com esse texto.")).toBeTruthy(),
    );
  });

  it("apaga regra só depois da confirmação, com botão de nome acessível", async () => {
    mockGets();
    apiMock.DELETE.mockResolvedValue(ok(undefined, 204));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Apagar regra “padaria”" }));
    expect(apiMock.DELETE).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Confirmar exclusão da regra “padaria”" }));
    await waitFor(() =>
      expect(apiMock.DELETE).toHaveBeenCalledWith("/api/v1/category-rules/{id}", {
        params: { path: { id: rule.id } },
      }),
    );
  });

  it("aceitar sugestão chama POST /category-rules com pattern e categoryId da sugestão", async () => {
    mockGets();
    apiMock.POST.mockResolvedValue(ok({ ...rule, pattern: suggestion.pattern }, 201));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Aceitar sugestão “uber trip”" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/category-rules", {
        body: { pattern: "uber trip", categoryId: CAT_TRANSPORTE },
      }),
    );
  });

  it("dispensar sugestão chama POST /category-rules/suggestions/dismiss", async () => {
    mockGets();
    apiMock.POST.mockResolvedValue(ok(undefined, 204));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Dispensar sugestão “uber trip”" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/category-rules/suggestions/dismiss", {
        body: { pattern: "uber trip", categoryId: CAT_TRANSPORTE },
      }),
    );
  });
});
