import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import DashboardPage from "./DashboardPage";

async function renderPage() {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(
      new Response(JSON.stringify({ status: "ok", version: "test" }), {
        headers: { "Content-Type": "application/json" },
      }),
    ),
  );
  const view = render(
    <QueryClientProvider client={new QueryClient()}>
      <DiscreteModeProvider>
        <MemoryRouter>
          <DashboardPage />
        </MemoryRouter>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
  await screen.findByText("Saldo em contas");
  return view;
}

describe("DashboardPage: decisões de UX da F1", () => {
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("não promete patrimônio, variação nem gamificação", async () => {
    const { container } = await renderPage();
    expect(container.textContent).not.toMatch(
      // \b na frente de "nivel": "indisponivel" (texto sr-only) nao e' gamificacao
      /patrim[oô]nio|varia[cç][aã]o|\bXP\b|miss[aãõo]|sequ[eê]ncia|\bn[ií]vel\b|em breve/i,
    );
  });

  it("não mostra número inventado enquanto o resumo não vem da API", async () => {
    const { container } = await renderPage();
    expect(container.textContent).not.toMatch(/R\$|\d+%/);
    // texto sr-only, nao aria-label em span (ARIA proibido no <span>)
    expect(screen.getAllByText("Valor ainda indisponível")).toHaveLength(3);
    expect(container.querySelector('span[aria-label]')).toBeNull();
  });
});
