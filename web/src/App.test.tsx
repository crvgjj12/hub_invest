import { QueryClient } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppProviders, AppRoutes } from "./App";

function mockHealthOk() {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockImplementation(() =>
      Promise.resolve(
        new Response(JSON.stringify({ status: "ok", version: "test" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    ),
  );
}

function renderApp(initialEntries: string[] = ["/"]) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <AppProviders queryClient={qc}>
      <MemoryRouter initialEntries={initialEntries}>
        <AppRoutes />
      </MemoryRouter>
    </AppProviders>,
  );
}

describe("AppShell e rotas F01", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    window.localStorage.clear();
  });

  it("exibe o resumo vazio e alterna o modo discreto", async () => {
    mockHealthOk();
    renderApp(["/"]);

    expect(await screen.findByRole("heading", { name: "Resumo do mês" })).toBeInTheDocument();
    expect(await screen.findByText("Nenhum lançamento neste mês")).toBeInTheDocument();

    const toggle = screen.getByRole("button", { name: /ocultar valores/i });
    fireEvent.click(toggle);

    expect(screen.getAllByLabelText("Valor oculto pelo modo discreto").length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole("button", { name: /mostrar valores/i }));
    expect(screen.queryByLabelText("Valor oculto pelo modo discreto")).toBeNull();
  });

  it("exibe estado de erro com tentar novamente quando a API falha", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockImplementation(() => Promise.resolve(new Response(null, { status: 503 }))),
    );

    renderApp(["/"]);

    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /tentar novamente/i })).toBeInTheDocument();
  });

  it("exibe página 404 para rota desconhecida", async () => {
    mockHealthOk();
    renderApp(["/rota-inexistente"]);

    expect(await screen.findByText("Página não encontrada (404)")).toBeInTheDocument();
  });

  it("navega para tela de cartões", async () => {
    mockHealthOk();
    renderApp(["/cartoes"]);

    expect(await screen.findByRole("heading", { name: "Cartões e faturas" })).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getByText("Nenhum cartão cadastrado")).toBeInTheDocument();
    });
  });
});
