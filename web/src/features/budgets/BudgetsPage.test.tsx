import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { ToastProvider } from "@/components/ui/Toast";
import BudgetsPage from "./BudgetsPage";

function Alternar() {
  const { toggleDiscrete } = useDiscreteMode();
  return <button onClick={toggleDiscrete}>Alternar discreto</button>;
}

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PUT: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const MERCADO = "cccccccc-cccc-4ccc-8ccc-cccccccccccc";
const MES = "2026-12";

const itemMercado = {
  categoryId: MERCADO,
  categoryName: "Mercado",
  orcado: 50000,
  rollover: true,
  sobraAnterior: 0,
  gasto: 45000,
  disponivel: 5000,
  percentual: 90,
  limiarAtual: 0,
  limiarAvisado: 0,
};

function mes(itens: unknown[], extra: Record<string, unknown> = {}) {
  return {
    competencia: MES,
    renda: 300000,
    orcadoTotal: 50000,
    faltaDistribuir: 250000,
    itens,
    provisoes: [],
    ...extra,
  };
}

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status: status === 204 ? 200 : status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}
const page = (items: unknown[]) => ok({ items, page: { hasMore: false } });

const categoriaMercado = {
  id: MERCADO,
  name: "Mercado",
  kind: "expense",
  nature: "variable",
  parentId: null,
};
const categoriaLazer = {
  id: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
  name: "Lazer",
  kind: "expense",
  nature: "variable",
  parentId: null,
};

function rota(mesResp: () => unknown) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/budgets") return ok(mesResp());
    if (path === "/api/v1/categories") return page([categoriaMercado, categoriaLazer]);
    return page([]);
  });
  apiMock.PUT.mockResolvedValue(ok(itemMercado));
  apiMock.POST.mockResolvedValue(ok({}, 204));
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
          <Alternar />
          <BudgetsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("BudgetsPage (HX3-06)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });
  afterEach(() => {
    cleanup();
  });

  it("mostra carregando enquanto o mês não chega", () => {
    apiMock.GET.mockImplementation(() => new Promise(() => {}));
    renderPage();
    expect(screen.getByRole("status", { name: "Carregando orçamento" })).toBeInTheDocument();
  });

  it("lista o mês com totais, valores, envelope e barra com texto", async () => {
    rota(() => mes([itemMercado]));
    renderPage();

    expect(await screen.findByText("Mercado")).toBeInTheDocument();
    expect(screen.getByText("R$ 3.000,00")).toBeInTheDocument();
    expect(screen.getByText("R$ 2.500,00")).toBeInTheDocument();
    expect(screen.getByText("Envelope")).toBeInTheDocument();

    const linha = screen.getByText("Mercado").closest("li") as HTMLElement;
    const dentro = within(linha);
    expect(dentro.getByText("R$ 500,00")).toBeInTheDocument();
    expect(dentro.getByText("R$ 450,00")).toBeInTheDocument();
    expect(dentro.getByText("R$ 50,00")).toBeInTheDocument();
    expect(dentro.getByText("90%")).toBeInTheDocument();

    const barra = dentro.getByRole("progressbar", { name: "Uso do orçamento de Mercado" });
    expect(barra).toHaveAttribute("aria-valuenow", "90");
  });

  it("edita valor e rollover da linha", async () => {
    rota(() => mes([itemMercado]));
    renderPage();

    await screen.findByText("Mercado");
    fireEvent.click(screen.getByRole("button", { name: "Editar orçamento de Mercado" }));
    const form = screen.getByRole("form", { name: "Editar orçamento de Mercado" });
    const campo = within(form).getByLabelText("Novo valor");
    fireEvent.change(campo, { target: { value: "600,00" } });
    fireEvent.click(within(form).getByRole("checkbox"));
    fireEvent.click(within(form).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(apiMock.PUT).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.PUT.mock.calls[0]!;
    expect(path).toBe("/api/v1/budgets/{competencia}/{categoryId}");
    expect(opcoes.params.path).toEqual({ competencia: expect.any(String), categoryId: MERCADO });
    expect(opcoes.body).toEqual({ amount: 60000, rollover: false });
  });

  it("mostra estado vazio quando o mês não tem orçamento", async () => {
    rota(() => mes([]));
    renderPage();

    expect(await screen.findByText("Nenhum orçamento neste mês")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Criar orçamento" })).toBeInTheDocument();
  });

  it("mostra erro com tentar de novo e sem detalhe interno", async () => {
    apiMock.GET.mockImplementation(async (path: string) => { console.log("GETMOCK", path);
      if (path === "/api/v1/budgets") {
        return fail(500, { error: { code: "erro_interno", message: "detalhe interno" } });
      }
      return page([]);
    });
    renderPage();

    expect(
      await screen.findByText("Não foi possível carregar", {}, { timeout: 5000 }),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar/i })).toBeInTheDocument();
    expect(screen.queryByText(/detalhe interno/)).not.toBeInTheDocument();
  });

  it("avisa o limiar uma vez e chama ack só para o limiar atingido", async () => {
    rota(() => mes([{ ...itemMercado, limiarAtual: 90, limiarAvisado: 0 }]));
    renderPage();

    expect(await screen.findByText("Você usou 90% de Mercado")).toBeInTheDocument();
    await waitFor(() => expect(apiMock.POST).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.POST.mock.calls[0]!;
    expect(path).toBe("/api/v1/budgets/{competencia}/{categoryId}/ack");
    expect(opcoes.params.path).toEqual({ competencia: expect.any(String), categoryId: MERCADO });
    expect(opcoes.body).toEqual({ threshold: 90 });
  });

  it("não avisa de novo quando o limiar já foi avisado", async () => {
    rota(() => mes([{ ...itemMercado, limiarAtual: 90, limiarAvisado: 90 }]));
    renderPage();

    await screen.findByText("Mercado");
    expect(screen.queryByText("Você usou 90% de Mercado")).not.toBeInTheDocument();
    expect(apiMock.POST).not.toHaveBeenCalled();
  });
});

describe("BudgetsPage: título sempre visível", () => {
  afterEach(cleanup);

  const competencias = () =>
    apiMock.GET.mock.calls
      .filter((c) => c[0] === "/api/v1/budgets")
      .map((c) => JSON.stringify(c[1]));

  it("carregando mostra um h1", () => {
    apiMock.GET.mockReset();
    apiMock.GET.mockImplementation(() => new Promise(() => {}));
    renderPage();
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
  });

  it("com erro mantém o h1 e deixa trocar de mês", async () => {
    apiMock.GET.mockReset();
    apiMock.GET.mockImplementation(async (path: string) =>
      path === "/api/v1/budgets" ? fail(404, { error: { code: "x", message: "x" } }) : page([]),
    );
    renderPage();
    await screen.findByRole("alert");
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
    const antes = competencias();
    fireEvent.click(screen.getByRole("button", { name: "Próximo mês" }));
    await waitFor(() => expect(competencias().length).toBeGreaterThan(antes.length));
    expect(competencias().at(-1)).not.toBe(antes.at(-1));
  });
});

describe("BudgetsPage: ligar o modo discreto com a edição aberta (#2412)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });
  afterEach(() => {
    cleanup();
    localStorage.clear();
  });

  async function abrir() {
    rota(() => mes([itemMercado]));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /Editar/ }));
    return screen.getByRole("form", { name: "Editar orçamento de Mercado" });
  }
  const alternar = () => fireEvent.click(screen.getByRole("button", { name: "Alternar discreto" }));
  const campo = () => screen.getByLabelText<HTMLInputElement>("Novo valor");

  it("tira o valor do servidor do campo e do DOM, sem mexer no resto", async () => {
    const form = await abrir();
    expect(campo().value).toContain("500,00");
    const envelope = () => within(form).getByRole<HTMLInputElement>("checkbox").checked;
    expect(envelope()).toBe(true);
    alternar();
    expect(campo().value).toBe("");
    expect(form.innerHTML).not.toContain("500,00");
    expect(within(form).getByText("Valor oculto; digite para alterar.")).toBeTruthy();
    expect(envelope()).toBe(true);
    alternar();
    expect(campo().value).toContain("500,00");
  });

  it("descarta, com aviso, a edição parcial do valor do servidor", async () => {
    const form = await abrir();
    fireEvent.change(campo(), { target: { value: `${campo().value}1` } });
    alternar();
    expect(campo().value).toBe("");
    expect(form.innerHTML).not.toContain("500,00");
    expect(within(form).getByText(/foi apagado ao ocultar/)).toBeTruthy();
  });

  it("mantém o valor que a pessoa digitou do zero", async () => {
    await abrir();
    fireEvent.change(campo(), { target: { value: "" } });
    fireEvent.change(campo(), { target: { value: "700,00" } });
    alternar();
    expect(campo().value).toBe("700,00");
    alternar();
    expect(campo().value).toBe("700,00");
  });
});

describe("BudgetsPage: validação de categoria e label do checkbox Envelope (#2540)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });
  afterEach(() => {
    cleanup();
  });

  it("exibe erro inline ao enviar sem categoria e associa label htmlFor ao Envelope", async () => {
    renderPage();
    const form = await screen.findByRole("form", { name: "Adicionar orçamento" });
    fireEvent.click(within(form).getByRole("button", { name: /Criar|Adicionar/ }));
    expect(await within(form).findByText("Escolha uma categoria.")).toBeInTheDocument();
    const checkbox = within(form).getByLabelText(/Envelope/i);
    expect(checkbox).toHaveAttribute("type", "checkbox");
    expect(checkbox.id).toBeTruthy();
  });
});
