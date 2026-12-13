// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeContext } from "@/contexts/discreteMode";
import HistoryPage from "./HistoryPage";

const ID = "00000000-0000-4000-8000-000000000001";

const mes = (competencia: string, valor: number) => ({
  competencia,
  receitas: valor,
  despesas: 100,
  saldo: valor - 100,
  topCategorias: [{ categoryId: ID, name: "Mercado", amount: 100 }],
});

const resumo = (competencia: string, texto: string) => ({
  competencia,
  receitas: 500000,
  despesas: 100,
  sobra: 499900,
  comparacaoMesAnterior: { receitasBp: 1050, despesasBp: 0 },
  media3Meses: { receitas: 400000, despesas: 100 },
  porCategoria: [{ categoryId: ID, name: "Mercado", amount: 100 }],
  insights: [{ code: "teste", texto }],
});

function simular(months: unknown[] | "erro") {
  const pedidos: URL[] = [];
  vi.stubGlobal("fetch", (input: Request) => {
    const url = new URL(input.url);
    pedidos.push(url);
    const json = (corpo: unknown, status = 200) =>
      Promise.resolve(
        new Response(JSON.stringify(corpo), {
          status,
          headers: { "Content-Type": "application/json" },
        }),
      );
    if (url.pathname === "/api/v1/accounts") return json({ items: [{ id: ID, name: "Banco X" }] });
    if (url.pathname === "/api/v1/cards") return json({ items: [{ id: ID, name: "Cartão Y" }] });
    if (url.pathname === "/api/v1/history/months") {
      return months === "erro" ? json({ error: { code: "falha" } }, 400) : json({ months });
    }
    const competencia = url.pathname.split("/").at(-2) ?? "";
    return json(resumo(competencia, `Frase de ${competencia}: sobrou R$ 4.999,00.`));
  });
  return pedidos;
}

function abrir(discreto = false) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <DiscreteModeContext.Provider
        value={{ isDiscrete: discreto, toggleDiscrete: () => {}, setDiscrete: () => {} }}
      >
        <HistoryPage />
      </DiscreteModeContext.Provider>
    </QueryClientProvider>,
  );
}

const TRES = [mes("2026-01", 100000), mes("2026-02", 200000), mes("2026-03", 300000)];

describe("HistoryPage", () => {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("mostra 3 meses e, ao selecionar um, carrega o resumo e as observações dele", async () => {
    simular(TRES);
    abrir();

    const linha = await screen.findByRole("list", { name: "Linha do tempo mensal" });
    const botoes = within(linha).getAllByRole("button");
    expect(botoes.map((b) => b.getAttribute("aria-pressed"))).toEqual(["true", "false", "false"]);
    expect(await screen.findByText(/Frase de 2026-03/)).toBeInTheDocument();

    fireEvent.click(within(linha).getByRole("button", { name: /janeiro de 2026/i }));

    expect(await screen.findByText(/Frase de 2026-01/)).toBeInTheDocument();
    expect(screen.getByText(/subiu 10,5%/)).toBeInTheDocument();
  });

  it("filtra por conta e por cartão", async () => {
    const pedidos = simular(TRES);
    abrir();
    await screen.findByRole("option", { name: "Cartão Y" });
    const filtro = screen.getByLabelText("Conta ou cartão");
    const ultimo = () =>
      pedidos.filter((u) => u.pathname === "/api/v1/history/months").at(-1)?.searchParams;

    fireEvent.change(filtro, { target: { value: `conta:${ID}` } });
    await waitFor(() => expect(ultimo()?.get("accountId")).toBe(ID));
    expect(ultimo()?.get("cardId")).toBeNull();
    expect(await screen.findByText(/considera todas as contas/)).toBeInTheDocument();

    fireEvent.change(filtro, { target: { value: `cartao:${ID}` } });
    await waitFor(() => expect(ultimo()?.get("cardId")).toBe(ID));
    expect(ultimo()?.get("accountId")).toBeNull();
  });

  it("modo discreto esconde os valores, inclusive os das observações", async () => {
    simular(TRES);
    const { container } = abrir(true);

    await screen.findByText(/Frase de 2026-03/);
    expect(container.textContent).not.toMatch(/R\$\s*\d/);
    expect(screen.getAllByText("Valor oculto pelo modo discreto").length).toBeGreaterThan(0);
  });

  it("vazio", async () => {
    simular([]);
    abrir();
    expect(
      await screen.findByText("Nenhum histórico consolidado no período"),
    ).toBeInTheDocument();
  });

  it("erro com opção de tentar de novo", async () => {
    simular("erro");
    abrir();
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar novamente/i })).toBeInTheDocument();
  });
});
