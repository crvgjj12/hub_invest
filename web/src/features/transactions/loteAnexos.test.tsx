import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { BatchActions } from "./BatchActions";
import { checkAttachmentFile, MAX_ATTACHMENT_BYTES } from "./attachments";
import TransactionsPage from "./TransactionsPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn(), DELETE: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const ID_A = "22222222-2222-4222-8222-222222222222";
const ID_B = "33333333-3333-4333-8333-333333333333";

function tx(id: string, description: string) {
  return {
    id,
    kind: "expense" as const,
    amount: 1000,
    date: "2026-12-01",
    competencia: "2026-12",
    status: "posted" as const,
    description,
    accountId: "11111111-1111-4111-8111-111111111111",
    createdAt: "2026-12-01T10:00:00Z",
    updatedAt: "2026-12-01T10:00:00Z",
  };
}

const ok = (data: unknown, status = 200) => ({ data, response: new Response(null, { status }) });
const fail = (status: number, body: unknown) => ({
  error: body,
  response: new Response(null, { status }),
});

function wrap(ui: React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <DiscreteModeProvider>{ui}</DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

function mockGets() {
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/transactions") {
      return ok({ items: [tx(ID_A, "Mercado"), tx(ID_B, "Padaria")], page: { hasMore: false } });
    }
    if (path.endsWith("/attachments")) return ok({ items: [] });
    return ok({ items: [] });
  });
}

describe("lote e anexos na lista de lançamentos (HX1-08)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockGets();
  });
  afterEach(() => cleanup());

  it("selecionar página marca todas as linhas e mostra a barra com a contagem", async () => {
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getByLabelText("Selecionar página"));
    expect(screen.getByLabelText("Selecionar Mercado")).toBeChecked();
    expect(screen.getByLabelText("Selecionar Padaria")).toBeChecked();
    const barra = screen.getByRole("region", { name: "Ações em lote" });
    expect(within(barra).getByText("2 selecionados")).toBeInTheDocument();
  });

  it("apagar pede confirmação com o número de itens e só envia depois de confirmar", async () => {
    apiMock.POST.mockResolvedValue({ response: new Response(null, { status: 204 }) });
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getByLabelText("Selecionar página"));
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));

    const dialogo = screen.getByRole("dialog", { name: "Apagar 2 lançamentos?" });
    expect(apiMock.POST).not.toHaveBeenCalled();
    fireEvent.click(within(dialogo).getByRole("button", { name: "Apagar 2" }));

    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/transactions/batch", {
        body: { ids: [ID_A, ID_B], op: "delete" },
      }),
    );
    await waitFor(() => expect(screen.queryByRole("region", { name: "Ações em lote" })).toBeNull());
  });

  it("lote com erro mantém a lista igual, a seleção e diz que nada mudou", async () => {
    apiMock.POST.mockResolvedValue(
      fail(422, {
        error: {
          code: "validation_error",
          message: "Dados inválidos.",
          fields: [{ field: ID_B, message: "invalido" }],
        },
      }),
    );
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getByLabelText("Selecionar página"));
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar 2" }));

    const alerta = await screen.findByRole("alert");
    expect(alerta).toHaveTextContent("Nada foi alterado");
    expect(alerta).toHaveTextContent(ID_B);
    expect(screen.getByText("Mercado")).toBeInTheDocument();
    expect(screen.getByText("Padaria")).toBeInTheDocument();
    expect(screen.getByLabelText("Selecionar Mercado")).toBeChecked();
    expect(screen.getByLabelText("Selecionar Padaria")).toBeChecked();
  });

  it("acima de 200 itens desabilita Editar e Apagar com aviso", () => {
    const ids = Array.from({ length: 201 }, (_, i) => `id-${i}`);
    wrap(<BatchActions selectedIds={ids} onClear={() => {}} />);
    expect(screen.getByRole("button", { name: "Apagar" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Editar" })).toBeDisabled();
    expect(screen.getByRole("alert")).toHaveTextContent("Limite de 200");
  });

  it("arquivo de 6 MB é bloqueado antes do envio", async () => {
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getAllByRole("button", { name: /Anexos/ })[0]!);
    const campo = await screen.findByLabelText(/Enviar anexo/);
    const grande = new File([new Uint8Array(6 * 1024 * 1024)], "nota.pdf", { type: "application/pdf" });
    fireEvent.change(campo, { target: { files: [grande] } });

    expect(await screen.findByRole("alert")).toHaveTextContent("acima de 5 MB");
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("tipo fora de PDF/JPG/PNG é bloqueado e arquivo válido é enviado", async () => {
    apiMock.POST.mockResolvedValue(ok({ id: "a1", filename: "nota.pdf" }, 201));
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getAllByRole("button", { name: /Anexos/ })[0]!);
    const campo = await screen.findByLabelText(/Enviar anexo/);

    fireEvent.change(campo, {
      target: { files: [new File(["x"], "a.exe", { type: "application/x-msdownload" })] },
    });
    expect(await screen.findByRole("alert")).toHaveTextContent("PDF, JPG ou PNG");
    expect(apiMock.POST).not.toHaveBeenCalled();

    fireEvent.change(campo, {
      target: { files: [new File(["%PDF"], "nota.pdf", { type: "application/pdf" })] },
    });
    await waitFor(() => expect(apiMock.POST).toHaveBeenCalledTimes(1));
  });

  it("checkAttachmentFile aceita exatamente 5 MB e recusa 1 byte a mais", () => {
    expect(checkAttachmentFile({ type: "image/png", size: MAX_ATTACHMENT_BYTES }).ok).toBe(true);
    expect(checkAttachmentFile({ type: "image/png", size: MAX_ATTACHMENT_BYTES + 1 }).ok).toBe(false);
  });

  it("lista anexos com cota usada e apaga um anexo", async () => {
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/transactions") return ok({ items: [tx(ID_A, "Mercado")], page: {} });
      return ok({
        items: [
          { id: "att1", filename: "nota.pdf", contentType: "application/pdf", size: 2 * 1024 * 1024, createdAt: "2026-12-01T10:00:00Z" },
        ],
      });
    });
    apiMock.DELETE.mockResolvedValue({ response: new Response(null, { status: 204 }) });
    wrap(<TransactionsPage />);
    await screen.findByText("Mercado");
    fireEvent.click(screen.getByRole("button", { name: /Anexos/ }));
    expect(await screen.findByText(/1 de 3 anexos · 2.0 MB usados/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: /Apagar\s*nota\.pdf/ }));
    await waitFor(() => expect(apiMock.DELETE).toHaveBeenCalledTimes(1));
  });
});
