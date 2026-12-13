// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import ImportPage from "./ImportPage";
import { declareUtf8, decodeStatement } from "./readStatement";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const ACCOUNT = "11111111-1111-4111-8111-111111111111";
const BATCH = "22222222-2222-4222-8222-222222222222";
const UNDO = "/api/v1/imports/batches/{id}/undo";

const ok = (data: unknown) => ({ data, response: new Response(null, { status: 200 }) });

const line = (n: number, description: string, duplicate = false, manualWarning = false) => ({
  lineNumber: n,
  occurredOn: "2026-12-01",
  amount: 1000 * n,
  kind: "expense",
  description,
  duplicate,
  manualWarning,
});

const batch = {
  id: BATCH,
  targetKind: "account",
  targetId: ACCOUNT,
  format: "ofx",
  fileName: "sintetico.ofx",
  itemCount: 2,
  createdAt: "2026-12-02T10:00:00Z",
};

let batches: object[] = [];

beforeEach(() => {
  batches = [];
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/accounts") return ok({ items: [{ id: ACCOUNT, name: "Conta teste" }] });
    if (path === "/api/v1/imports/profiles") return ok({ itens: [] });
    if (path === "/api/v1/imports/batches") return ok({ items: batches });
    return ok({ items: [] });
  });
  apiMock.POST.mockImplementation(async (path: string) => {
    if (path === "/api/v1/imports/preview") {
      return ok({
        fileHash: "abc",
        format: "ofx",
        linhas: [line(1, "Nova"), line(2, "Repetida", true), line(3, "Manual", false, true)],
        resumo: { novas: 2, duplicadas: 1, avisosManuais: 1 },
      });
    }
    if (path === "/api/v1/imports/confirm") {
      batches = [batch];
      return ok(batch);
    }
    batches = [{ ...batch, undoneAt: "2026-12-02T11:00:00Z" }];
    return ok(batches[0]);
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function open() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <DiscreteModeProvider>
        <ImportPage />
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

const posts = (path: string) => apiMock.POST.mock.calls.filter((c) => c[0] === path);

describe("ImportPage", () => {
  it("envia, mostra a prévia, confirma, lista e desfaz em 2 cliques", async () => {
    open();
    await screen.findByRole("option", { name: "Conta teste" });
    fireEvent.change(screen.getByLabelText("Conta que recebe o extrato"), {
      target: { value: ACCOUNT },
    });
    fireEvent.change(screen.getByLabelText("Arquivo do extrato (.ofx ou .csv)"), {
      target: { files: [new File(["<OFX></OFX>"], "sintetico.ofx")] },
    });
    const send = screen.getByRole("button", { name: "Ver prévia" });
    await waitFor(() => expect(send).toHaveProperty("disabled", false));
    fireEvent.submit(screen.getByRole("form", { name: "Enviar extrato" }));

    await screen.findByText("Novas: 2 · Duplicadas: 1 · Avisos manuais: 1");
    expect(screen.getByLabelText("Importar linha 2, Repetida")).toHaveProperty("disabled", true);
    screen.getByText("Aviso: parece com um lançamento manual");

    fireEvent.click(screen.getByRole("button", { name: "Confirmar importação (2)" }));
    await screen.findByText("Importação concluída: 2 lançamento(s).");
    const sent = posts("/api/v1/imports/confirm")[0]?.[1].body;
    expect(sent.itens.map((i: { description: string }) => i.description)).toEqual([
      "Nova",
      "Manual",
    ]);
    expect(sent.itens[0].kind).toBe("expense");

    fireEvent.click(await screen.findByRole("button", { name: "Desfazer lote sintetico.ofx" }));
    expect(posts(UNDO)).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar: desfazer lote sintetico.ofx" }));
    await screen.findByText("Desfeito");
    expect(posts(UNDO)).toHaveLength(1);
  });

  it("CSV sem perfil pede um; recusa arquivo acima de 5 MB", async () => {
    open();
    const input = await screen.findByLabelText("Arquivo do extrato (.ofx ou .csv)");
    fireEvent.change(input, { target: { files: [new File(["Data;Valor\n"], "x.csv")] } });
    await screen.findByRole("form", { name: "Novo perfil CSV" });
    expect(screen.getByRole("button", { name: "Ver prévia" })).toHaveProperty("disabled", true);

    const big = new File(["a"], "g.ofx");
    Object.defineProperty(big, "size", { value: 5_000_001 });
    fireEvent.change(input, { target: { files: [big] } });
    await screen.findByText("O arquivo passa do limite de 5 MB.");
  });

  it("lê Latin-1 e declara UTF-8 no cabeçalho OFX", () => {
    const latin1 = new Uint8Array([0x50, 0xe3, 0x6f]).buffer;
    expect(decodeStatement(latin1)).toBe("Pão");
    expect(declareUtf8("ENCODING:USASCII\nCHARSET:1252\n")).toBe("ENCODING:UTF-8\nCHARSET:UTF-8\n");
  });

  it("aba de assistente não exibe jargão etapa F09", () => {
    open();
    fireEvent.click(screen.getByRole("tab", { name: "Assistente de planejamento" }));
    expect(document.body.textContent).not.toMatch(/etapa F0\d/i);
  });

  it("mostra erros inline ao enviar sem conta ou sem arquivo (#2540)", async () => {
    open();
    await screen.findByRole("form", { name: "Enviar extrato" });
    fireEvent.click(screen.getByRole("button", { name: "Ver prévia" }));
    expect(await screen.findByText("Selecione a conta que recebe o extrato.")).toBeInTheDocument();
    expect(screen.getByText("Escolha um arquivo .ofx ou .csv para ver a prévia.")).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Arquivo do extrato (.ofx ou .csv)"), {
      target: { files: [new File(["<OFX></OFX>"], "sintetico.ofx")] },
    });
    const send = screen.getByRole("button", { name: "Ver prévia" });
    await waitFor(() => expect(send).toHaveProperty("disabled", false));
    fireEvent.click(send);
    expect(await screen.findByText("Selecione a conta que recebe o extrato.")).toBeInTheDocument();
  });
});
