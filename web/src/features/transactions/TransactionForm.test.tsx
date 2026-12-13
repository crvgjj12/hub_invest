import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { TransactionForm } from "./TransactionForm";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const ACCOUNT = "11111111-1111-4111-8111-111111111111";
const CAT_A = "22222222-2222-4222-8222-222222222222";
const CAT_B = "33333333-3333-4333-8333-333333333333";
const CAT_C = "55555555-5555-4555-8555-555555555555";

const candidato = {
  id: "44444444-4444-4444-8444-444444444444",
  kind: "expense",
  amount: 10000,
  date: "2026-12-01",
  competencia: "2026-12",
  status: "posted",
  description: "Mercado central",
  accountId: ACCOUNT,
  createdAt: "2026-12-01T10:00:00Z",
  updatedAt: "2026-12-01T10:00:00Z",
};

function res(data: unknown, status = 200) {
  return { data, response: new Response(null, { status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function setup(opts: { duplicates?: unknown[]; create?: () => Promise<unknown> } = {}) {
  apiMock.GET.mockImplementation((path: string) => {
    if (path === "/api/v1/accounts") return Promise.resolve(res({ items: [{ id: ACCOUNT, name: "Conta Corrente" }] }));
    if (path === "/api/v1/categories")
      return Promise.resolve(
        res({
          items: [
            { id: CAT_A, name: "Mercado", kind: "expense" },
            { id: CAT_B, name: "Casa", kind: "expense" },
            { id: CAT_C, name: "Salário", kind: "income" },
          ],
        }),
      );
    if (path === "/api/v1/cards") return Promise.resolve(res({ items: [] }));
    if (path === "/api/v1/cost-centers") return Promise.resolve(res({ items: [] }));
    return Promise.resolve(res({}));
  });
  apiMock.POST.mockImplementation((path: string) => {
    if (path === "/api/v1/transactions/duplicate-check")
      return Promise.resolve(res({ candidates: opts.duplicates ?? [] }));
    if (path === "/api/v1/transactions")
      return opts.create ? opts.create() : Promise.resolve(res({ id: "x" }, 201));
    return Promise.resolve(res({}));
  });
}

function renderForm(onDone = vi.fn()) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <ToastProvider>
        <DiscreteModeProvider>
          <TransactionForm onDone={onDone} />
        </DiscreteModeProvider>
      </ToastProvider>
    </QueryClientProvider>,
  );
  return onDone;
}

async function fillBasics() {
  await screen.findByRole("option", { name: "Conta: Conta Corrente" });
  fireEvent.change(screen.getByLabelText("Valor"), { target: { value: "100,00" } });
  fireEvent.change(screen.getByLabelText("Conta ou cartão"), { target: { value: `account:${ACCOUNT}` } });
}

function postsTo(path: string) {
  return apiMock.POST.mock.calls.filter((c) => c[0] === path);
}

describe("TransactionForm (HX1-07)", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => cleanup());

  it("divisão: soma diferente deixa Salvar desabilitado e mostra Falta/Passou; soma exata habilita", async () => {
    setup();
    renderForm();
    await fillBasics();
    fireEvent.click(screen.getByRole("button", { name: "Dividir em categorias" }));
    fireEvent.change(screen.getByLabelText("Categoria da parte 1"), { target: { value: CAT_A } });
    fireEvent.change(screen.getByLabelText("Categoria da parte 2"), { target: { value: CAT_B } });
    fireEvent.change(screen.getByLabelText("Valor da parte 1"), { target: { value: "60,10" } });
    fireEvent.change(screen.getByLabelText("Valor da parte 2"), { target: { value: "30,20" } });
    expect(screen.getByTestId("split-footer")).toHaveTextContent("Falta R$ 9,70");
    expect(screen.getByRole("button", { name: "Salvar" })).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Valor da parte 2"), { target: { value: "40,90" } });
    expect(screen.getByTestId("split-footer")).toHaveTextContent("Passou R$ 1,00");
    expect(screen.getByRole("button", { name: "Salvar" })).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Valor da parte 2"), { target: { value: "39,90" } });
    expect(screen.getByRole("button", { name: "Salvar" })).toBeEnabled();
  });

  it("mostra o diálogo antes de salvar e 'Salvar mesmo assim' envia", async () => {
    setup({ duplicates: [candidato] });
    const onDone = renderForm();
    await fillBasics();
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByRole("dialog", { name: "Parece repetida" })).toBeInTheDocument();
    expect(postsTo("/api/v1/transactions")).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Salvar mesmo assim" }));
    await waitFor(() => expect(postsTo("/api/v1/transactions")).toHaveLength(1));
    expect(postsTo("/api/v1/transactions")[0]?.[1]).toEqual({
      body: expect.objectContaining({ kind: "expense", amount: 10000, accountId: ACCOUNT, necessity: null }),
    });
    await waitFor(() => expect(onDone).toHaveBeenCalled());
  });

  it("'Voltar' no diálogo não salva", async () => {
    setup({ duplicates: [candidato] });
    renderForm();
    await fillBasics();
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Voltar" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(postsTo("/api/v1/transactions")).toHaveLength(0);
  });

  it("'Voltar' devolve o foco ao Salvar mesmo se o navegador o tirou", async () => {
    setup({ duplicates: [candidato] });
    renderForm();
    await fillBasics();
    const salvar = screen.getByRole("button", { name: "Salvar" });
    salvar.focus();
    fireEvent.click(salvar);
    salvar.blur(); // o navegador faz isso ao desabilitar o botão focado
    fireEvent.click(await screen.findByRole("button", { name: "Voltar" }));
    expect(screen.getByRole("button", { name: "Salvar" })).toHaveFocus();
  });

  it("sem duplicado: checa e salva com observação, tags, necessidade e divisão em centavos", async () => {
    setup();
    renderForm();
    await fillBasics();
    fireEvent.change(screen.getByLabelText("Observação"), { target: { value: "  compra do mês " } });
    const tagInput = screen.getByLabelText("Tags");
    fireEvent.change(tagInput, { target: { value: "  Mercado   Mensal " } });
    fireEvent.keyDown(tagInput, { key: "Enter" });
    fireEvent.click(screen.getByRole("radio", { name: "Essencial" }));
    fireEvent.click(screen.getByRole("button", { name: "Dividir em categorias" }));
    fireEvent.change(screen.getByLabelText("Categoria da parte 1"), { target: { value: CAT_A } });
    fireEvent.change(screen.getByLabelText("Categoria da parte 2"), { target: { value: CAT_B } });
    fireEvent.change(screen.getByLabelText("Valor da parte 1"), { target: { value: "0,10" } });
    fireEvent.change(screen.getByLabelText("Valor da parte 2"), { target: { value: "99,90" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() => expect(postsTo("/api/v1/transactions")).toHaveLength(1));
    expect(postsTo("/api/v1/transactions/duplicate-check")).toHaveLength(1);
    expect(postsTo("/api/v1/transactions")[0]?.[1]).toEqual({
      body: {
        kind: "expense",
        amount: 10000,
        date: expect.any(String),
        notes: "compra do mês",
        accountId: ACCOUNT,
        splits: [
          { categoryId: CAT_A, amount: 10 },
          { categoryId: CAT_B, amount: 9990 },
        ],
        tags: ["mercado mensal"],
        necessity: "essencial",
      },
    });
  });

  it("chips de tag: Enter adiciona normalizada, botão rotulado remove, limite de 10", async () => {
    setup();
    renderForm();
    const tagInput = await screen.findByLabelText("Tags");
    fireEvent.change(tagInput, { target: { value: "Viagem" } });
    fireEvent.keyDown(tagInput, { key: "Enter" });
    expect(screen.getByRole("list", { name: "Tags do lançamento" })).toHaveTextContent("viagem");
    fireEvent.click(screen.getByRole("button", { name: "Remover tag viagem" }));
    expect(screen.queryByRole("button", { name: "Remover tag viagem" })).not.toBeInTheDocument();
    for (let i = 0; i < 10; i++) {
      fireEvent.change(tagInput, { target: { value: `t${i}` } });
      fireEvent.keyDown(tagInput, { key: "Enter" });
    }
    fireEvent.change(tagInput, { target: { value: "extra" } });
    fireEvent.keyDown(tagInput, { key: "Enter" });
    expect(screen.getByText("Use no máximo 10 tags.")).toBeInTheDocument();
  });

  it("erro 422 do servidor aparece no campo certo", async () => {
    setup({
      create: () =>
        Promise.resolve(fail(422, { error: { code: "invalido", message: "x", fields: [{ field: "notes", message: "Observação longa demais." }] } })),
    });
    renderForm();
    await fillBasics();
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Observação longa demais.")).toBeInTheDocument();
  });

  it("erro de rede mostra 'Tentar de novo' e reenvia sem nova checagem", async () => {
    let calls = 0;
    setup({
      create: () => {
        calls += 1;
        return calls === 1 ? Promise.reject(new TypeError("falha")) : Promise.resolve(res({ id: "x" }, 201));
      },
    });
    const onDone = renderForm();
    await fillBasics();
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(postsTo("/api/v1/transactions/duplicate-check")).toHaveLength(1);
    expect(postsTo("/api/v1/transactions")).toHaveLength(2);
  });

  it("filtra categorias pelo tipo da transação (Despesa vs Receita)", async () => {
    setup();
    renderForm();
    const catSelect = await screen.findByLabelText("Categoria");
    await waitFor(() => expect(catSelect).toHaveTextContent("Mercado"));
    expect(catSelect).not.toHaveTextContent("Salário");

    fireEvent.change(screen.getByLabelText("Tipo"), { target: { value: "income" } });
    expect(catSelect).toHaveTextContent("Salário");
    expect(catSelect).not.toHaveTextContent("Mercado");
  });
});
