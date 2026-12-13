import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import PrivacyPage from "./PrivacyPage";

const apiMock = vi.hoisted(() => ({ GET: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));
vi.mock("@/contexts/auth", () => ({ useAuth: () => ({ lockSession: vi.fn() }) }));

const ok = (data: unknown) => ({ data, response: new Response(null, { status: 200 }) });
const EXPORT = {
  version: "2",
  attachments: [
    { id: "a1", transactionId: "t1", contentType: "application/pdf", size: 2048, createdAt: "x", downloadPath: "/d/a1" },
  ],
};

let baixados: string[];

function renderPage() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ToastProvider>
        <PrivacyPage />
      </ToastProvider>
    </QueryClientProvider>,
  );
}

const pedir = () => fireEvent.click(screen.getByRole("button", { name: "Baixar meus dados" }));
const confirmar = () => fireEvent.click(screen.getByRole("button", { name: "Baixar" }));

describe("Privacidade: baixar meus dados", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    baixados = [];
    URL.createObjectURL = vi.fn(() => "blob:x");
    URL.revokeObjectURL = vi.fn();
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      baixados.push(this.download);
    });
  });
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("sem confirmar não há chamada", () => {
    renderPage();
    expect(apiMock.GET).not.toHaveBeenCalled();
    pedir();
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(apiMock.GET).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(apiMock.GET).not.toHaveBeenCalled();
  });

  it("confirmando: 1 chamada com Idempotency-Key, 1 download e URL revogada", async () => {
    apiMock.GET.mockResolvedValue(ok(EXPORT));
    renderPage();
    pedir();
    expect(document.activeElement?.textContent).toBe("Baixar meus dados");
    confirmar();
    await waitFor(() => expect(screen.getByText("Seus anexos (1)")).toBeInTheDocument());
    expect(apiMock.GET).toHaveBeenCalledTimes(1);
    expect(apiMock.GET.mock.calls[0]![1].params.header["Idempotency-Key"]).toBeTruthy();
    expect(baixados).toHaveLength(1);
    expect(baixados[0]).toMatch(/^hub_invest-dados-\d{4}-\d{2}-\d{2}\.json$/);
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:x");
    expect(screen.getByText("Arquivo baixado.")).toBeInTheDocument();
  });

  it("baixa um anexo pela rota do lançamento", async () => {
    apiMock.GET.mockResolvedValueOnce(ok(EXPORT)).mockResolvedValueOnce(ok(new Blob(["a"])));
    renderPage();
    pedir();
    confirmar();
    fireEvent.click(await screen.findByRole("button", { name: "Baixar anexo-1.pdf" }));
    await waitFor(() => expect(baixados).toContain("anexo-1.pdf"));
    expect(apiMock.GET.mock.calls[1]![1].params.path).toEqual({ id: "t1", attId: "a1" });
  });

  it("anexo sem downloadPath não oferece Baixar e explica o motivo", async () => {
    apiMock.GET.mockResolvedValue(
      ok({ ...EXPORT, attachments: [{ ...EXPORT.attachments[0], downloadPath: "" }] }),
    );
    renderPage();
    pedir();
    confirmar();
    expect(await screen.findByText(/o lançamento está na lixeira/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Baixar anexo-1.pdf" })).toBeNull();
  });

  it("erro mostra Tentar de novo, que refaz a chamada", async () => {
    apiMock.GET.mockRejectedValueOnce(new Error("falhou")).mockResolvedValueOnce(ok(EXPORT));
    renderPage();
    pedir();
    confirmar();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(baixados).toHaveLength(1));
    expect(apiMock.GET).toHaveBeenCalledTimes(2);
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
