import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router";
import { useEffect } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeContext } from "@/contexts/discreteMode";
import { TaxDocumentControl } from "./TaxDocumentControl";
import TaxPage from "./TaxPage";

const SAUDE = "11111111-1111-4111-8111-111111111111";
const FILHA = "22222222-2222-4222-8222-222222222222";
const TX = "33333333-3333-4333-8333-333333333333";
const ANEXO = "44444444-4444-4444-8444-444444444444";

const item = (amount: number, over: object = {}) => ({
  transactionId: TX,
  occurredOn: "2025-03-09",
  description: "Consulta fictícia",
  kind: "expense",
  amount,
  attachments: [{ id: ANEXO, mime: "application/pdf", sizeBytes: 2048 }],
  ...over,
});

const relatorio = {
  year: 2025,
  total: 123456,
  withoutReceipt: 2,
  groups: [
    {
      group: "health",
      total: 123456,
      categories: [{ categoryId: SAUDE, name: "Farmácia", total: 123456, items: [item(123456)] }],
    },
  ],
  documents: [item(777700, { description: "Informe fictício", kind: "income" })],
};
const vazio = { year: 2025, total: 0, withoutReceipt: 0, groups: [], documents: [] };

interface Chamada {
  method: string;
  path: string;
  search: string;
  body: unknown;
}

let chamadas: Chamada[] = [];
let estado: { report: unknown; reportStatus: number; putStatus: number; docYear?: number };

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

beforeEach(() => {
  chamadas = [];
  estado = { report: relatorio, reportStatus: 200, putStatus: 204 };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (request: Request) => {
      const url = new URL(request.url);
      const texto = await request.clone().text();
      chamadas.push({
        method: request.method,
        path: url.pathname,
        search: url.search,
        body: texto ? JSON.parse(texto) : undefined,
      });
      if (request.method !== "GET") {
        return estado.putStatus === 204
          ? new Response(null, { status: 204 })
          : json({ error: { code: "falha", message: "falha" } }, estado.putStatus);
      }
      if (url.pathname === "/api/v1/tax/report") {
        return estado.reportStatus === 200
          ? json(estado.report)
          : json({ error: { code: "falha", message: "falha" } }, estado.reportStatus);
      }
      if (url.pathname === "/api/v1/tax/report/export") {
        return new Response("a;b\n", { headers: { "Content-Type": "text/csv" } });
      }
      if (url.pathname === "/api/v1/tax/category-marks") return json({ items: [] });
      if (url.pathname === "/api/v1/categories") {
        return json({
          items: [
            { id: SAUDE, name: "Farmácia", kind: "expense" },
            { id: FILHA, name: "Remédios", kind: "expense", parentId: SAUDE },
            { id: TX, name: "Salário", kind: "income" },
          ],
        });
      }
      if (url.pathname.startsWith("/api/v1/tax/documents/")) {
        return json(estado.docYear ? { year: estado.docYear } : {});
      }
      return new Response("arquivo");
    }),
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

let endereco = "";
function Endereco() {
  const { search } = useLocation();
  useEffect(() => {
    endereco = search;
  }, [search]);
  return null;
}

function abrir(conteudo = <TaxPage />, { discreto = false, rota = "/?ano=2025" } = {}) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false, retryDelay: 0 } } });
  render(
    <QueryClientProvider client={qc}>
      <DiscreteModeContext.Provider
        value={{ isDiscrete: discreto, toggleDiscrete: () => {}, setDiscrete: () => {} }}
      >
        <ToastProvider>
          <MemoryRouter initialEntries={[rota]}>
            {conteudo}
            <Endereco />
          </MemoryRouter>
        </ToastProvider>
      </DiscreteModeContext.Provider>
    </QueryClientProvider>,
  );
}

const enviadas = (method: string) => chamadas.filter((c) => c.method === method);

function capturarDownload() {
  const nomes: string[] = [];
  URL.createObjectURL = vi.fn(() => "blob:teste");
  URL.revokeObjectURL = vi.fn();
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    nomes.push(this.download);
  });
  return nomes;
}

describe("Imposto de Renda", () => {
  it("mostra total, gastos sem comprovante, grupos e documentos", async () => {
    abrir();

    expect(await screen.findByText("2 gastos sem comprovante")).toBeDefined();
    expect(screen.getByRole("heading", { name: "Saúde" })).toBeDefined();
    expect(screen.getByRole("heading", { name: "Documentos do ano" })).toBeDefined();
    expect(screen.getByText("Não entram na soma.")).toBeDefined();
    expect(screen.getAllByText(/1\.234,56/).length).toBeGreaterThan(0);
    expect(screen.getByText(/O app só organiza/)).toBeDefined();
  });

  it("vazio: avisa que nada vem marcado", async () => {
    estado.report = vazio;
    abrir();

    expect(
      await screen.findByText("Escolha as categorias que entram. Nada vem marcado."),
    ).toBeDefined();
  });

  it("erro 500 oferece tentar de novo", async () => {
    estado.reportStatus = 500;
    abrir();

    const botao = await screen.findByRole("button", { name: "Tentar novamente" }, { timeout: 5000 });
    estado.reportStatus = 200;
    fireEvent.click(botao);

    expect(await screen.findByText("2 gastos sem comprovante")).toBeDefined();
  });

  it("sem ano na URL usa o ano passado; trocar o ano vai para a URL e para a API", async () => {
    abrir(<TaxPage />, { rota: "/" });
    const passado = new Date().getFullYear() - 1;
    await screen.findByText("2 gastos sem comprovante");
    expect(chamadas.some((c) => c.search === `?year=${passado}`)).toBe(true);

    fireEvent.change(screen.getByLabelText("Ano"), { target: { value: String(passado - 1) } });

    expect(endereco).toBe(`?ano=${passado - 1}`);
    await waitFor(() =>
      expect(chamadas.some((c) => c.search === `?year=${passado - 1}`)).toBe(true),
    );
  });

  it("marca categoria; a filha parte de 'igual à principal' e receita não aparece", async () => {
    abrir();
    const mae = await screen.findByLabelText("Farmácia");
    const filha = screen.getByLabelText("Farmácia › Remédios");
    expect((mae as HTMLSelectElement).value).toBe("none");
    expect((filha as HTMLSelectElement).value).toBe("inherit");
    expect(screen.queryByLabelText("Salário")).toBeNull();

    fireEvent.change(mae, { target: { value: "health" } });

    await waitFor(() => expect(enviadas("PUT")).toHaveLength(1));
    expect(enviadas("PUT")[0]).toMatchObject({
      path: `/api/v1/tax/category-marks/${SAUDE}`,
      body: { group: "health" },
    });
  });

  it("falha ao salvar volta à escolha anterior e avisa", async () => {
    estado.putStatus = 500;
    abrir();
    const mae = (await screen.findByLabelText("Farmácia")) as HTMLSelectElement;

    fireEvent.change(mae, { target: { value: "education" } });

    expect(await screen.findByText(/serviço está indisponível/)).toBeDefined();
    await waitFor(() => expect(mae.value).toBe("none"));
  });

  it("marca e desmarca o documento, sugerindo o ano da data", async () => {
    abrir(<TaxDocumentControl transactionId={TX} occurredOn="2024-12-31" />);
    const ano = (await screen.findByLabelText("Ano do IR")) as HTMLInputElement;
    expect(ano.value).toBe("2024");

    estado.docYear = 2024;
    fireEvent.click(screen.getByRole("button", { name: "Guardar para o Imposto de Renda" }));
    expect(await screen.findByText("Guardado para o Imposto de Renda de 2024.")).toBeDefined();
    expect(enviadas("PUT")[0]).toMatchObject({
      path: `/api/v1/tax/documents/${TX}`,
      body: { year: 2024 },
    });

    delete estado.docYear;
    fireEvent.click(screen.getByRole("button", { name: "Desmarcar" }));
    expect(await screen.findByLabelText("Ano do IR")).toBeDefined();
    expect(enviadas("DELETE")[0]?.path).toBe(`/api/v1/tax/documents/${TX}`);
  });

  it("baixa a planilha e o comprovante pelo cliente autenticado", async () => {
    const nomes = capturarDownload();
    abrir();
    await screen.findByText("2 gastos sem comprovante");

    fireEvent.click(screen.getByRole("button", { name: "Baixar planilha (CSV)" }));
    await waitFor(() => expect(nomes).toContain("imposto-de-renda-2025.csv"));

    const saude = screen.getByRole("heading", { name: "Saúde" }).closest("div")!.parentElement!;
    fireEvent.click(within(saude).getByRole("button", { name: /Comprovante 1/ }));
    await waitFor(() => expect(nomes).toContain("comprovante-2025-03-09-1.pdf"));
    expect(chamadas.map((c) => c.path)).toContain(
      `/api/v1/transactions/${TX}/attachments/${ANEXO}`,
    );
  });

  it("modo discreto não põe valor nenhum no DOM", async () => {
    abrir(<TaxPage />, { discreto: true });
    await screen.findByText("2 gastos sem comprovante");

    expect(screen.getAllByText("Valor oculto pelo modo discreto").length).toBe(5);
    expect(document.body.textContent).not.toMatch(/1\.234,56|7\.777,00/);
  });

  it("HTTP 501 faz no máximo 1 chamada por endpoint sem retry e mostra estado honesto", async () => {
    estado.reportStatus = 501;
    const client = new QueryClient();
    render(
      <QueryClientProvider client={client}>
        <DiscreteModeContext.Provider value={{ isDiscrete: false, toggleDiscrete: () => {}, setDiscrete: () => {} }}>
          <ToastProvider>
            <MemoryRouter>
              <TaxPage />
            </MemoryRouter>
          </ToastProvider>
        </DiscreteModeContext.Provider>
      </QueryClientProvider>,
    );

    expect(await screen.findByText("Recurso em implementação")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Tentar novamente" })).toBeNull();
    const reportCalls = chamadas.filter((c) => c.path === "/api/v1/tax/report");
    expect(reportCalls).toHaveLength(1);
  });
});
