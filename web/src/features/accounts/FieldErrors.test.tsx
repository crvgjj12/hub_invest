import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import AccountsPage from "@/features/accounts/AccountsPage";

/**
 * Task #29 — item 2: erro de campo acessível.
 * - input/select com aria-describedby apontando para "<campo>-error";
 * - aria-invalid em TODOS os campos com erro;
 * - ao salvar com erro, o foco vai para o primeiro campo invalido (inclusive
 *   erro vindo da API).
 * Dados ficticios (AGENTS.md regra 5).
 */

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(), POST: vi.fn(), PATCH: vi.fn(), DELETE: vi.fn(),
}));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const conta = {
  id: "55555555-5555-4555-8555-555555555555",
  name: "Conta Ficticia", kind: "checking", institution: "Banco",
  openingBalance: 100000, balance: 100000, archived: false,
  createdAt: "2026-01-01T00:00:00Z", updatedAt: "2026-01-01T00:00:00Z",
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function Toggle() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return <button type="button" onClick={toggleDiscrete} aria-pressed={isDiscrete}>alternar modo discreto</button>;
}

function renderPage() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={qc}>
      <DiscreteModeProvider>
        <ToastProvider>
          <Toggle />
          <AccountsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

async function abrirCriacao() {
  const abrir = await screen.findByRole("button", { name: /nova conta/i });
  fireEvent.click(abrir);
  await screen.findByLabelText(/nome/i);
}

beforeEach(() => {
  vi.clearAllMocks();
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/accounts") return ok({ items: [conta], page: { hasMore: false } });
    return ok({ items: [], page: { hasMore: false } });
  });
});
afterEach(cleanup);

describe("erro de campo acessivel (Task #29 item 2)", () => {
  it("campo invalido recebe aria-invalid e aria-describedby apontando para o erro", async () => {
    renderPage();
    await abrirCriacao();
    const nome = screen.getByLabelText(/nome/i);

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(nome.getAttribute("aria-invalid")).toBe("true"));
    const descrito = nome.getAttribute("aria-describedby") ?? "";
    expect(descrito).toContain("account-name-error");
    expect(document.getElementById("account-name-error")?.textContent).toMatch(/informe o nome/i);
  });

  it("o foco vai para o primeiro campo invalido ao salvar", async () => {
    renderPage();
    await abrirCriacao();
    const nome = screen.getByLabelText(/nome/i);

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(document.activeElement).toBe(nome));
  });

  it("erro vindo da API tambem liga describedby e leva o foco", async () => {
    apiMock.POST.mockResolvedValue({
      error: { error: { code: "VALIDATION", message: "Dados invalidos",
        fields: [{ field: "name", message: "Ja existe uma conta com esse nome." }] } },
      response: new Response(null, { status: 400 }),
    });
    renderPage();
    await abrirCriacao();
    fireEvent.change(screen.getByLabelText(/nome/i), { target: { value: "Duplicada" } });

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      const nome = screen.getByLabelText(/nome/i);
      expect(nome.getAttribute("aria-invalid")).toBe("true");
      expect(nome.getAttribute("aria-describedby") ?? "").toContain("account-name-error");
      expect(document.activeElement).toBe(nome);
    });
  });

  it("no saldo, o describedby soma o erro a dica sem quebrar o modo discreto", async () => {
    renderPage();
    // a dica so' existe no modo discreto com a edicao aberta
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await screen.findByRole("button", { name: /^editar$/i });
    const editar = screen.getAllByRole("button", { name: /^editar$/i })[0];
    expect(editar).toBeDefined();
    fireEvent.click(editar as HTMLElement);
    await screen.findByText(/editar conta/i);

    const saldo = screen.getByLabelText(/saldo inicial/i);
    fireEvent.change(saldo, { target: { value: "abc" } });
    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      const descrito = screen.getByLabelText(/saldo inicial/i).getAttribute("aria-describedby") ?? "";
      expect(descrito).toContain("account-opening-error");
      // a dica/aviso continua na lista (nao substitui)
      expect(descrito).toContain("account-opening-hint");
    });
  });
  it("todo id do aria-describedby existe no documento (campos de conta)", async () => {
    renderPage();
    await abrirCriacao();
    // erro em nome (vazio) e em saldo (invalido ao editar) nao coexistem no
    // fluxo de criacao; forca o do nome e confere todos os campos
    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      expect(screen.getByLabelText(/nome/i).getAttribute("aria-invalid")).toBe("true");
    });

    for (const rotulo of [/nome/i, /tipo/i, /institui/i, /saldo inicial/i]) {
      const el = screen.getByLabelText(rotulo) as HTMLElement;
      const descrito = el.getAttribute("aria-describedby");
      if (!descrito) continue;
      for (const id of descrito.split(/\s+/).filter(Boolean)) {
        expect(document.getElementById(id), `id "${id}" do campo ${String(rotulo)} nao existe`).toBeTruthy();
      }
    }
  });
});
