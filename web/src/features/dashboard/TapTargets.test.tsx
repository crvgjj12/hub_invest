import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { ToastProvider } from "@/components/ui/Toast";
import DashboardPage from "@/features/dashboard/DashboardPage";
import PrivacyPage from "@/features/privacy/PrivacyPage";
vi.mock("@/contexts/auth", () => ({ useAuth: () => ({ lockSession: vi.fn() }) }));

/**
 * Task #29 — item 5: alvos de 44px abaixo de `sm` no botao de olho do hero.
 * O projeto usa 44 no celular e aceita 36 no desktop.
 */

vi.mock("@/api/client", () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({
      data: { saldoContas: null, realizado: null, comprometidoPercent: null },
      response: new Response(null, { status: 503 }),
    }),
  },
}));

afterEach(cleanup);

function renderPage(Page = DashboardPage) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>
        <DiscreteModeProvider>
          <ToastProvider>
            <Page />
          </ToastProvider>
        </DiscreteModeProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe("alvos de toque (Task #29 item 5)", () => {
  it("o botao de ocultar saldo do hero tem 44px no celular", async () => {
    renderPage();
    const olho = await screen.findByRole("button", { name: /ocultar saldo|mostrar saldo/i });
    const cls = olho.className;
    expect(cls).toMatch(/min-h-11/);
    expect(cls).toMatch(/min-w-11/);
  });

  it("o botao de baixar dados em /privacidade tem 44px", () => {
    renderPage(PrivacyPage);
    const botao = screen.getByRole("button", { name: "Baixar meus dados" });
    expect(botao.className).toMatch(/min-h-11/);
  });
});
