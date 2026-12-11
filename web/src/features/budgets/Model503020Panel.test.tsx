import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { Model503020Panel } from "./Model503020Panel";

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PUT: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

function ok(data: unknown, status = 200) {
  return { data, response: new Response(null, { status }) };
}
function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

function renderPanel() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <Model503020Panel competencia="2026-12" />
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

describe("Model503020Panel (HX3-07)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });
  afterEach(() => {
    cleanup();
  });

  it("mostra as três naturezas com sugerido e orçado", async () => {
    apiMock.GET.mockResolvedValue(
      ok({
        renda: 300000,
        necessidades: 150000,
        desejos: 90000,
        guardar: 60000,
        orcadoFixo: 120000,
        orcadoVariavel: 40000,
      }),
    );
    renderPanel();

    expect(await screen.findByRole("rowheader", { name: "Necessidades" })).toBeInTheDocument();
    expect(screen.getByRole("rowheader", { name: "Desejos" })).toBeInTheDocument();
    expect(screen.getByRole("rowheader", { name: "Guardar" })).toBeInTheDocument();
    expect(screen.getByText("R$ 1.500,00")).toBeInTheDocument();
    expect(screen.getByText("R$ 1.200,00")).toBeInTheDocument();
    expect(screen.getByText(/só uma sugestão/i)).toBeInTheDocument();
  });

  it("mostra erro com tentar de novo", async () => {
    apiMock.GET.mockResolvedValue(fail(500, { error: { code: "erro_interno" } }));
    renderPanel();

    expect(await screen.findByText("Não foi possível carregar", {}, { timeout: 5000 })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar/i })).toBeInTheDocument();
  });
});
