import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { ToastProvider } from "@/components/ui/Toast";
import { SeasonalList } from "./SeasonalList";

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
const IPTU = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee";

const categoriaMercado = {
  id: MERCADO,
  name: "Mercado",
  kind: "expense",
  nature: "variable",
  parentId: null,
};

const sazonal = {
  id: IPTU,
  name: "IPTU",
  categoryId: MERCADO,
  amount: 400000,
  inicio: "2026-01",
  vencimento: "2026-12",
};

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status: status === 204 ? 200 : status }) };
}
function page(items: unknown[]) {
  return ok({ items, page: { hasMore: false } });
}

function rota(itens: unknown[]) {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/seasonal-expenses") return page(itens);
    if (path === "/api/v1/categories") return page([categoriaMercado]);
    return page([]);
  });
}

function renderLista() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <Alternar />
          <SeasonalList />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("SeasonalList (HX3-07)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    apiMock.POST.mockResolvedValue(ok(sazonal, 201));
    apiMock.PATCH.mockResolvedValue(ok(sazonal));
    apiMock.DELETE.mockResolvedValue(ok(undefined, 204));
  });
  afterEach(() => {
    cleanup();
  });

  it("lista as despesas sazonais com categoria, período e valor", async () => {
    rota([sazonal]);
    renderLista();

    expect(await screen.findByRole("heading", { name: "IPTU" })).toBeInTheDocument();
    expect(screen.getByText(/Mercado · 2026-01 a 2026-12/)).toBeInTheDocument();
    expect(screen.getByText("R$ 4.000,00")).toBeInTheDocument();
  });

  it("mostra estado vazio sem despesas", async () => {
    rota([]);
    renderLista();

    expect(await screen.findByText("Nenhuma despesa sazonal")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Cadastrar" })).toBeInTheDocument();
  });

  it("cria uma despesa sazonal pelo formulário", async () => {
    rota([]);
    renderLista();

    fireEvent.click(await screen.findByRole("button", { name: "Cadastrar" }));
    const form = screen.getByRole("form", { name: "Nova despesa sazonal" });
    fireEvent.change(within(form).getByLabelText("Nome"), { target: { value: "IPTU" } });
    fireEvent.change(within(form).getByLabelText("Categoria"), { target: { value: MERCADO } });
    fireEvent.change(within(form).getByLabelText("Valor"), { target: { value: "4.000,00" } });
    fireEvent.change(within(form).getByLabelText("Início"), { target: { value: "2026-01" } });
    fireEvent.change(within(form).getByLabelText("Vencimento"), { target: { value: "2026-12" } });
    fireEvent.click(within(form).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(apiMock.POST).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.POST.mock.calls[0]!;
    expect(path).toBe("/api/v1/seasonal-expenses");
    expect(opcoes.body).toEqual({
      name: "IPTU",
      categoryId: MERCADO,
      amount: 400000,
      inicio: "2026-01",
      vencimento: "2026-12",
    });
  });

  it("edita uma despesa sazonal existente", async () => {
    rota([sazonal]);
    renderLista();

    fireEvent.click(await screen.findByRole("button", { name: "Editar IPTU" }));
    const form = screen.getByRole("form", { name: "Editar despesa sazonal" });
    fireEvent.change(within(form).getByLabelText("Valor"), { target: { value: "4.500,00" } });
    fireEvent.click(within(form).getByRole("button", { name: "Salvar" }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.PATCH.mock.calls[0]!;
    expect(path).toBe("/api/v1/seasonal-expenses/{id}");
    expect(opcoes.params.path).toEqual({ id: IPTU });
    expect(opcoes.body).toMatchObject({ amount: 450000, name: "IPTU", inicio: "2026-01" });
  });

  it("exclui uma despesa sazonal", async () => {
    rota([sazonal]);
    renderLista();

    fireEvent.click(await screen.findByRole("button", { name: "Excluir IPTU" }));

    await waitFor(() => expect(apiMock.DELETE).toHaveBeenCalledTimes(1));
    const [path, opcoes] = apiMock.DELETE.mock.calls[0]!;
    expect(path).toBe("/api/v1/seasonal-expenses/{id}");
    expect(opcoes.params.path).toEqual({ id: IPTU });
  });
});

describe("SeasonalList: ligar o modo discreto com a edição aberta (#2412)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });
  afterEach(() => {
    cleanup();
    localStorage.clear();
  });

  async function abrir() {
    rota([sazonal]);
    renderLista();
    fireEvent.click(await screen.findByRole("button", { name: "Editar IPTU" }));
    await screen.findByRole("option", { name: "Mercado" });
    return screen.getByRole("form", { name: "Editar despesa sazonal" });
  }
  const alternar = () => fireEvent.click(screen.getByRole("button", { name: "Alternar discreto" }));
  const campo = () => screen.getByLabelText<HTMLInputElement>("Valor");

  it("tira o valor do servidor do campo e do DOM, sem mexer no resto", async () => {
    const form = await abrir();
    expect(campo().value).toContain("4.000,00");
    const resto = () =>
      ["Nome", "Categoria", "Início", "Vencimento"].map(
        (r) => screen.getByLabelText<HTMLInputElement>(r).value,
      );
    const antes = resto();
    alternar();
    expect(campo().value).toBe("");
    expect(form.innerHTML).not.toContain("4.000,00");
    expect(within(form).getByText("Valor oculto; digite para alterar.")).toBeTruthy();
    expect(resto()).toEqual(antes);
    alternar();
    expect(campo().value).toContain("4.000,00");
  });

  it("descarta, com aviso, a edição parcial do valor do servidor", async () => {
    const form = await abrir();
    fireEvent.change(campo(), { target: { value: `${campo().value}1` } });
    alternar();
    expect(campo().value).toBe("");
    expect(form.innerHTML).not.toContain("4.000,00");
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
