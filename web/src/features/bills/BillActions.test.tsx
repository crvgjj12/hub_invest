import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import BillsPage from "./BillsPage";
import { bpToPercent, percentToBp } from "./charges";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PUT: vi.fn(),
  DELETE: vi.fn(),
}));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const base = { tipo: "pagar", origem: "transaction", diasAtraso: 0, multa: 0, juros: 0 };

const mes = {
  competencia: "2026-12",
  aPagar: 90000,
  aReceber: 5000,
  atrasado: 10500,
  itens: [
    { ...base, id: "i1", descricao: "Aluguel", valor: 10000, vencimento: "2026-12-05", status: "atrasado", diasAtraso: 6, multa: 200, juros: 300, totalDevido: 10500 },
    { ...base, id: "i2", descricao: "Internet", valor: 12000, vencimento: "2026-12-15", status: "agendado", agendadoPara: "2026-12-14", totalDevido: 12000 },
    { ...base, id: "i3", descricao: "Fatura Nubank", origem: "invoice", valor: 60000, vencimento: "2026-12-15", status: "pendente", totalDevido: 60000, cardId: "c1" },
    { ...base, id: "i4", descricao: "Energia", valor: 8000, vencimento: "2026-12-02", status: "pago", pagoEm: "2026-12-01", totalDevido: 8000 },
    { ...base, id: "i5", descricao: "Freela", tipo: "receber", valor: 5000, vencimento: "2026-12-20", status: "pendente", totalDevido: 5000 },
  ],
};

function ok(data: unknown = {}) {
  return { data, response: new Response(null, { status: 200 }) };
}

function falha(status: number, code: string, message: string) {
  return {
    error: { error: { code, message } },
    response: new Response(null, { status }),
  };
}

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <MemoryRouter>
          <BillsPage />
        </MemoryRouter>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("BillsPage: acoes (HX4-08)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-11T12:00:00"));
    apiMock.GET.mockResolvedValue(ok(mes));
  });
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("pagar envia paidOn e encargos em centavos", async () => {
    apiMock.POST.mockResolvedValue(ok());
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Pagar Aluguel" }));

    const dialog = screen.getByRole("dialog", { name: "Pagar: Aluguel" });
    const campo = within(dialog).getByLabelText("Multa e juros (R$)");
    expect(campo).toHaveValue("5,00"); // sugestao do servidor: multa 200 + juros 300
    fireEvent.change(campo, { target: { value: "12,34" } });
    expect(within(dialog).getByText(/Total:/)).toHaveTextContent("R$ 112,34");
    fireEvent.click(within(dialog).getByRole("button", { name: "Confirmar (pagar)" }));

    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/bills/{id}/pay", {
        params: { path: { id: "i1" } },
        body: { paidOn: "2026-12-11", encargos: 1234 },
      }),
    );
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.getByRole("status")).toHaveTextContent("Pagamento de Aluguel registrado.");
    // invalidou o mes: o GET roda de novo
    await waitFor(() => expect(apiMock.GET.mock.calls.length).toBeGreaterThan(1));
  });

  describe("modo discreto, conta atrasada (HUB-DISCRETO2)", () => {
    beforeEach(() => localStorage.setItem("hub_invest_discreto", "1"));
    afterEach(() => localStorage.clear());

    async function abrir() {
      apiMock.POST.mockResolvedValue(ok());
      renderPage();
      fireEvent.click(await screen.findByRole("button", { name: "Pagar Aluguel" }));
      return screen.getByRole("dialog", { name: "Pagar: Aluguel" });
    }

    const enviado = (body: object) =>
      waitFor(() =>
        expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/bills/{id}/pay", {
          params: { path: { id: "i1" } },
          body,
        }),
      );

    it("abre com o campo vazio e sem nenhum valor em reais", async () => {
      const dialog = await abrir();
      const campo = within(dialog).getByLabelText("Multa e juros (R$)");
      expect(campo).toHaveValue("");
      expect(campo).toHaveAttribute("placeholder", "Valor oculto");
      expect(campo).toHaveAccessibleDescription(/Valor oculto no modo discreto/);
      expect(dialog.textContent).not.toMatch(/\d,\d\d/);
      for (const input of dialog.querySelectorAll("input")) expect(input.value).not.toMatch(/\d,\d\d/);
    });

    it("confirmar sem digitar não envia encargos", async () => {
      const dialog = await abrir();
      fireEvent.click(within(dialog).getByRole("button", { name: "Confirmar (pagar)" }));
      await enviado({ paidOn: "2026-12-11" });
    });

    it("digitar tecla por tecla envia o valor digitado", async () => {
      const dialog = await abrir();
      const campo = within(dialog).getByLabelText("Multa e juros (R$)");
      for (const parcial of ["1", "12", "12,", "12,3", "12,34"]) {
        fireEvent.change(campo, { target: { value: parcial } });
        expect(campo).toHaveValue(parcial);
      }
      fireEvent.click(within(dialog).getByRole("button", { name: "Confirmar (pagar)" }));
      await enviado({ paidOn: "2026-12-11", encargos: 1234 });
    });
  });

  it("campo de encargos vazio nao envia encargos e avisa o recalculo em outra data", async () => {
    apiMock.POST.mockResolvedValue(ok());
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Pagar Aluguel" }));
    const dialog = screen.getByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText("Data"), { target: { value: "2026-12-09" } });
    expect(within(dialog).getByText(/servidor recalcular/)).toBeInTheDocument();
    fireEvent.change(within(dialog).getByLabelText("Multa e juros (R$)"), { target: { value: "" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Confirmar (pagar)" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/bills/{id}/pay", {
        params: { path: { id: "i1" } },
        body: { paidOn: "2026-12-09" },
      }),
    );
  });

  it("conta a receber usa o verbo Receber", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Receber Freela" }));
    expect(screen.getByRole("dialog", { name: "Receber: Freela" })).toBeInTheDocument();
  });

  it("409 mostra a mensagem do servidor no dialogo e o mantem aberto", async () => {
    apiMock.POST.mockResolvedValue(falha(409, "conta_ja_paga", "Esta conta já foi paga."));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Pagar Aluguel" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar (pagar)" }));

    const alerta = await screen.findByRole("alert");
    expect(alerta).toHaveTextContent("Esta conta já foi paga.");
    expect(within(screen.getByRole("dialog")).getByRole("alert")).toBe(alerta);
  });

  it("agendar para ontem e' bloqueado no formulario", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Agendar Aluguel" }));
    const dialog = screen.getByRole("dialog", { name: "Agendar: Aluguel" });
    const data = within(dialog).getByLabelText("Data do agendamento");
    fireEvent.change(data, { target: { value: "2026-12-10" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Agendar" }));

    expect(await within(dialog).findByText("A data não pode ser anterior a hoje.")).toBeInTheDocument();
    expect(data).toHaveAttribute("aria-invalid", "true");
    expect(data).toHaveAccessibleDescription("A data não pode ser anterior a hoje.");
    expect(apiMock.POST).not.toHaveBeenCalled();
  });

  it("agenda para hoje ou depois", async () => {
    apiMock.POST.mockResolvedValue(ok());
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Agendar Aluguel" }));
    const dialog = screen.getByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText("Data do agendamento"), {
      target: { value: "2026-12-14" },
    });
    fireEvent.click(within(dialog).getByRole("button", { name: "Agendar" }));
    await waitFor(() =>
      expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/bills/{id}/schedule", {
        params: { path: { id: "i1" } },
        body: { scheduledFor: "2026-12-14" },
      }),
    );
  });

  it("cancelar agendamento chama DELETE; conta agendada nao oferece Agendar", async () => {
    apiMock.DELETE.mockResolvedValue(ok());
    renderPage();
    await screen.findByText("Internet");
    expect(screen.queryByRole("button", { name: "Agendar Internet" })).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar agendamento de Internet" }));
    await waitFor(() =>
      expect(apiMock.DELETE).toHaveBeenCalledWith("/api/v1/bills/{id}/schedule", {
        params: { path: { id: "i2" } },
      }),
    );
  });

  it("2,5% de multa vira 250 bp e 1% de juros vira 100 bp", async () => {
    apiMock.PUT.mockResolvedValue(ok({ lateFeeBp: 250, interestMonthBp: 100 }));
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Multa e juros de Aluguel" }));
    const dialog = screen.getByRole("dialog", { name: "Multa e juros: Aluguel" });
    fireEvent.change(within(dialog).getByLabelText(/^Multa \(%\)/), { target: { value: "2,5" } });
    fireEvent.change(within(dialog).getByLabelText(/^Juros ao mês/), { target: { value: "1" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));
    await waitFor(() =>
      expect(apiMock.PUT).toHaveBeenCalledWith("/api/v1/bills/{id}/charges", {
        params: { path: { id: "i1" } },
        body: { lateFeeBp: 250, interestMonthBp: 100 },
      }),
    );
  });

  it("multa acima de 20% e juros acima de 10% sao bloqueados", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: "Multa e juros de Aluguel" }));
    const dialog = screen.getByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText(/^Multa \(%\)/), { target: { value: "20,01" } });
    fireEvent.change(within(dialog).getByLabelText(/^Juros ao mês/), { target: { value: "10,5" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Salvar" }));
    expect(await within(dialog).findByText(/multa entre 0% e 20%/)).toBeInTheDocument();
    expect(within(dialog).getByText(/juros entre 0% e 10%/)).toBeInTheDocument();
    expect(apiMock.PUT).not.toHaveBeenCalled();
  });

  it("conta paga e fatura de cartao nao mostram acoes", async () => {
    renderPage();
    await screen.findByText("Energia");
    for (const nome of ["Energia", "Fatura Nubank"]) {
      expect(screen.queryByRole("button", { name: new RegExp(nome) })).not.toBeInTheDocument();
    }
  });

  it("dialogo: Esc fecha, foco preso e volta para quem abriu", async () => {
    renderPage();
    const abrir = await screen.findByRole("button", { name: "Agendar Aluguel" });
    abrir.focus();
    fireEvent.click(abrir);
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveAttribute("aria-modal", "true");
    expect(within(dialog).getByLabelText("Data do agendamento")).toHaveFocus();

    // Tab no ultimo elemento volta para o primeiro; Shift+Tab no primeiro vai para o ultimo.
    const agendar = within(dialog).getByRole("button", { name: "Agendar" });
    agendar.focus();
    fireEvent.keyDown(agendar, { key: "Tab" });
    expect(within(dialog).getByLabelText("Data do agendamento")).toHaveFocus();
    fireEvent.keyDown(within(dialog).getByLabelText("Data do agendamento"), { key: "Tab", shiftKey: true });
    expect(agendar).toHaveFocus();

    fireEvent.keyDown(dialog, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(abrir).toHaveFocus();
  });
});

describe("percentToBp / bpToPercent", () => {
  it("converte sem float", () => {
    expect(percentToBp("2")).toBe(200);
    expect(percentToBp("2,5")).toBe(250);
    expect(percentToBp("0.75")).toBe(75);
    expect(percentToBp("1,1")).toBe(110);
    expect(percentToBp("abc")).toBeNull();
    expect(percentToBp("1,234")).toBeNull();
    expect(percentToBp("")).toBeNull();
    expect(bpToPercent(250)).toBe("2,5");
    expect(bpToPercent(200)).toBe("2");
  });
});
