import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import AccountsPage from "@/features/accounts/AccountsPage";

/**
 * Task #29 — item 2 em CATEGORIAS (revisao da Dona Flexbox).
 * Mesmo tratamento de contas: aria-invalid em todos os campos, aria-describedby
 * ligado ao id do erro e foco no primeiro invalido, inclusive erro da API.
 */

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(), POST: vi.fn(), PATCH: vi.fn(), DELETE: vi.fn(),
}));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const cat = {
  id: "66666666-6666-4666-8666-666666666666",
  name: "Categoria Ficticia", kind: "expense", nature: "variable",
  parentId: null, color: "#112233", archived: false,
  createdAt: "2026-01-01T00:00:00Z", updatedAt: "2026-01-01T00:00:00Z",
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function renderPage() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={qc}>
      <ToastProvider>
        <AccountsPage />
      </ToastProvider>
    </QueryClientProvider>,
  );
}

async function abrirNovaCategoria() {
  // a secao de categorias ja vive na pagina (nao ha abas)
  const abrir = await screen.findByRole("button", { name: /nova categoria/i });
  fireEvent.click(abrir);
  await screen.findByLabelText(/^nome$/i);
}

beforeEach(() => {
  vi.clearAllMocks();
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/categories") return ok({ items: [cat], page: { hasMore: false } });
    if (path === "/api/v1/accounts") return ok({ items: [], page: { hasMore: false } });
    return ok({ items: [], page: { hasMore: false } });
  });
});
afterEach(cleanup);

describe("erro de campo em categorias (Task #29 item 2)", () => {
  it("nome invalido recebe aria-invalid e aria-describedby do erro", async () => {
    renderPage();
    await abrirNovaCategoria();
    const nome = screen.getByLabelText(/^nome$/i);

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(nome.getAttribute("aria-invalid")).toBe("true"));
    expect(nome.getAttribute("aria-describedby") ?? "").toContain("category-name-error");
    expect(document.getElementById("category-name-error")?.textContent).toMatch(/informe o nome/i);
  });

  it("o foco vai ao primeiro campo invalido (nome)", async () => {
    renderPage();
    await abrirNovaCategoria();
    const nome = screen.getByLabelText(/^nome$/i);

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(document.activeElement).toBe(nome));
  });

  it("cor invalida tambem liga describedby e leva o foco", async () => {
    renderPage();
    await abrirNovaCategoria();
    fireEvent.change(screen.getByLabelText(/^nome$/i), { target: { value: "Categoria X" } });
    fireEvent.change(screen.getByLabelText(/cor/i), { target: { value: "azul" } });

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      const cor = screen.getByLabelText(/cor/i);
      expect(cor.getAttribute("aria-invalid")).toBe("true");
      expect(cor.getAttribute("aria-describedby") ?? "").toContain("category-color-error");
      expect(document.activeElement).toBe(cor);
    });
  });

  it("todos os campos do formulario declaram aria-invalid explicitamente", async () => {
    renderPage();
    await abrirNovaCategoria();
    // 6 campos: nome, tipo, natureza, categoria pai, cor
    for (const rotulo of [/^nome$/i, /tipo/i, /natureza/i, /categoria pai/i, /cor/i]) {
      const el = screen.getByLabelText(rotulo) as HTMLInputElement | HTMLSelectElement;
      expect(el.hasAttribute("aria-invalid"), `campo ${String(rotulo)} (id=${el.id})`).toBe(true);
      expect(el.getAttribute("aria-invalid")).not.toBe("true"); // sem erro agora
    }
  });

  it("erro vindo da API liga describedby e leva o foco", async () => {
    apiMock.POST.mockResolvedValue({
      error: { error: { code: "VALIDATION", message: "Dados invalidos",
        fields: [{ field: "name", message: "Ja existe uma categoria com esse nome." }] } },
      response: new Response(null, { status: 400 }),
    });
    renderPage();
    await abrirNovaCategoria();
    fireEvent.change(screen.getByLabelText(/^nome$/i), { target: { value: "Duplicada" } });

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      const nome = screen.getByLabelText(/^nome$/i);
      expect(nome.getAttribute("aria-invalid")).toBe("true");
      expect(nome.getAttribute("aria-describedby") ?? "").toContain("category-name-error");
      expect(document.activeElement).toBe(nome);
    });
  });
  it("todo id do aria-describedby existe no documento (5 campos de categoria)", async () => {
    renderPage();
    await abrirNovaCategoria();
    // provoca erro em TODOS os campos que podem falhar: nome vazio e cor invalida
    fireEvent.change(screen.getByLabelText(/cor/i), { target: { value: "azul" } });
    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      expect(screen.getByLabelText(/^nome$/i).getAttribute("aria-invalid")).toBe("true");
    });

    for (const rotulo of [/^nome$/i, /tipo/i, /natureza/i, /categoria pai/i, /cor/i]) {
      const el = screen.getByLabelText(rotulo) as HTMLElement;
      const descrito = el.getAttribute("aria-describedby");
      if (!descrito) continue;
      for (const id of descrito.split(/\s+/).filter(Boolean)) {
        expect(document.getElementById(id), `id "${id}" do campo ${String(rotulo)} nao existe`).toBeTruthy();
      }
    }
  });

  it("erro da API em parentId referencia um id que existe (category-parent-error)", async () => {
    apiMock.POST.mockResolvedValue({
      error: { error: { code: "VALIDATION", message: "Dados invalidos",
        fields: [{ field: "parentId", message: "Categoria pai invalida." }] } },
      response: new Response(null, { status: 400 }),
    });
    renderPage();
    await abrirNovaCategoria();
    fireEvent.change(screen.getByLabelText(/^nome$/i), { target: { value: "Categoria Y" } });

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => {
      const pai = screen.getByLabelText(/categoria pai/i);
      expect(pai.getAttribute("aria-invalid")).toBe("true");
      const descrito = pai.getAttribute("aria-describedby") ?? "";
      expect(descrito).toContain("category-parent-error");
      for (const id of descrito.split(/\s+/).filter(Boolean)) {
        expect(document.getElementById(id)).toBeTruthy();
      }
    });
  });
});
