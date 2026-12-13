// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeContext } from "@/contexts/discreteMode";
import { formatBRL } from "@/lib/money";
import type { Subscription } from "./api";
import SubscriptionsPage from "./SubscriptionsPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), PUT: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const base: Subscription = {
  key: "streaming ficticio",
  rotulo: "Streaming Fictício",
  ultimoValor: 4300,
  ultimaCobranca: "2026-12-05",
  mesesCobrados: 4,
  ativa: true,
  status: "normal",
  alerts: [],
};
const itens: Subscription[] = [
  {
    ...base,
    alerts: [
      { code: "reajuste", variacaoBp: 750 },
      { code: "cobranca_duplicada", quantidade: 2 },
    ],
  },
  { ...base, key: "antiga", rotulo: "Revista Antiga", ativa: false },
  { ...base, key: "aluguel", rotulo: "Aluguel Teste", status: "ignored" },
  { ...base, key: "sem uso", rotulo: "Academia Teste", status: "unused" },
];

const ok = (data: unknown, status = 200) => ({ data, response: new Response(null, { status }) });
const fail = (status: number) => ({
  error: { error: { code: "erro", message: "x" } },
  response: new Response(null, { status }),
});

function lista(items = itens) {
  return { competencia: "2026-12", totalMensal: 8600, totalAnual: 103200, totalSemUso: 4300, items };
}

function renderPage(isDiscrete = false) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <DiscreteModeContext.Provider value={{ isDiscrete, toggleDiscrete: () => {}, setDiscrete: () => {} }}>
        <ToastProvider>
          <SubscriptionsPage />
        </ToastProvider>
      </DiscreteModeContext.Provider>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  apiMock.GET.mockResolvedValue(ok(lista()));
  apiMock.PUT.mockResolvedValue(ok(undefined, 204));
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

const ativas = () => screen.findByRole("list", { name: "Assinaturas ativas" });

describe("tela de assinaturas", () => {
  it("mostra os 3 totais da API, os 2 alertas em texto e os grupos recolhidos", async () => {
    renderPage();
    const lista = await ativas();
    for (const v of [8600, 103200]) expect(document.body.textContent).toContain(formatBRL(v));
    expect(within(lista).getByText("Subiu 7,5%")).toBeTruthy();
    expect(within(lista).getByText("Cobrada 2 vezes neste mês")).toBeTruthy();
    expect(within(lista).queryByText("Revista Antiga")).toBeNull();
    for (const nome of ["Parece cancelada (1)", "Não são assinaturas (1)"]) {
      expect((screen.getByText(nome).closest("details") as HTMLDetailsElement).open).toBe(false);
    }
  });

  it("não mostra 0% quando a API não manda a variação", async () => {
    apiMock.GET.mockResolvedValue(ok(lista([{ ...base, alerts: [{ code: "reajuste" }] }])));
    renderPage();
    await ativas();
    expect(screen.getByText("Subiu de preço")).toBeTruthy();
    expect(document.body.textContent).not.toContain("0%");
  });

  it("modo discreto esconde todos os valores", async () => {
    renderPage(true);
    await ativas();
    expect(document.body.textContent).not.toMatch(/R\$\s*\d/);
    expect(screen.getAllByText("Valor oculto pelo modo discreto")).toHaveLength(7);
  });

  it.each([
    ["Não uso mais: Streaming Fictício", "streaming ficticio", "unused"],
    ["Não é assinatura: Streaming Fictício", "streaming ficticio", "ignored"],
    ["Desfazer marcação de Aluguel Teste", "aluguel", "normal"],
    ["Desfazer marcação de Academia Teste", "sem uso", "normal"],
  ])("%s manda a chave no corpo", async (botao, key, status) => {
    renderPage();
    await ativas();
    fireEvent.click(screen.getByRole("button", { name: botao, hidden: true }));
    await waitFor(() =>
      expect(apiMock.PUT).toHaveBeenCalledWith("/api/v1/subscriptions/marks", {
        body: { key, status },
      }),
    );
  });

  it("falha ao salvar volta ao estado anterior e avisa", async () => {
    apiMock.PUT.mockResolvedValue(fail(500));
    apiMock.GET.mockResolvedValueOnce(ok(lista())).mockResolvedValue(fail(500));
    renderPage();
    await ativas();
    fireEvent.click(screen.getByRole("button", { name: "Não é assinatura: Streaming Fictício" }));
    await screen.findByText(/Não deu para salvar, nada mudou/);
    expect(within(await ativas()).getByText("Streaming Fictício")).toBeTruthy();
  });

  it("vazio", async () => {
    apiMock.GET.mockResolvedValue(ok(lista([])));
    renderPage();
    expect(await screen.findByText(/aparecem depois de 3 meses seguidos/)).toBeTruthy();
  });

  it("erro 500 oferece tentar de novo", async () => {
    apiMock.GET.mockResolvedValue(fail(500));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar novamente" }, { timeout: 5000 }));
    await waitFor(() => expect(apiMock.GET).toHaveBeenCalledTimes(4));
  });

  it("HTTP 501 faz no máximo 1 chamada sem retry e mostra estado honesto", async () => {
    apiMock.GET.mockResolvedValue(fail(501));
    const client = new QueryClient();
    render(
      <QueryClientProvider client={client}>
        <DiscreteModeContext.Provider value={{ isDiscrete: false, toggleDiscrete: () => {}, setDiscrete: () => {} }}>
          <ToastProvider>
            <SubscriptionsPage />
          </ToastProvider>
        </DiscreteModeContext.Provider>
      </QueryClientProvider>,
    );
    expect(await screen.findByText("Recurso em implementação")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Tentar novamente" })).toBeNull();
    expect(apiMock.GET).toHaveBeenCalledTimes(1);
  });
});
