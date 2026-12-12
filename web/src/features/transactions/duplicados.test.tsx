import { act, cleanup, fireEvent, render, renderHook, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { DuplicateWarningDialog } from "./DuplicateWarningDialog";
import { useDuplicateCheck } from "./useDuplicateCheck";

const apiMock = vi.hoisted(() => ({
  POST: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const candidato = {
  id: "33333333-3333-4333-8333-333333333333",
  kind: "expense" as const,
  amount: 4590,
  date: "2026-12-01",
  competencia: "2026-12",
  status: "posted" as const,
  description: "Mercado central",
  accountId: "11111111-1111-4111-8111-111111111111",
  createdAt: "2026-12-01T10:00:00Z",
  updatedAt: "2026-12-01T10:00:00Z",
};

const entrada = { kind: "expense" as const, amount: 4590, date: "2026-12-01" };

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function fail(status: number, body: unknown) {
  return { error: body, response: new Response(null, { status }) };
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(cleanup);

describe("useDuplicateCheck", () => {
  it("devolve os candidatos da API", async () => {
    apiMock.POST.mockResolvedValue(ok({ candidates: [candidato] }));
    const { result } = renderHook(() => useDuplicateCheck());

    let resposta: Awaited<ReturnType<typeof result.current.verificar>> | undefined;
    await act(async () => {
      resposta = await result.current.verificar(entrada);
    });

    expect(resposta?.candidatos).toHaveLength(1);
    expect(apiMock.POST).toHaveBeenCalledWith("/api/v1/transactions/duplicate-check", {
      body: entrada,
    });
  });

  it("falha aberta: 501 devolve vazio e não lança", async () => {
    apiMock.POST.mockResolvedValue(
      fail(501, { code: "nao_implementado", message: "ainda não implementado" }),
    );
    const { result } = renderHook(() => useDuplicateCheck());

    let resposta: Awaited<ReturnType<typeof result.current.verificar>> | undefined;
    await act(async () => {
      resposta = await result.current.verificar(entrada);
    });

    expect(resposta?.candidatos).toEqual([]);
  });
});

describe("DuplicateWarningDialog", () => {
  function renderizar(overrides: Partial<Parameters<typeof DuplicateWarningDialog>[0]> = {}) {
    const props = {
      open: true,
      candidatos: [candidato],
      onConfirm: vi.fn(),
      onCancel: vi.fn(),
      ...overrides,
    };
    render(
      <DiscreteModeProvider>
        <DuplicateWarningDialog {...props} />
      </DiscreteModeProvider>,
    );
    return props;
  }

  it("só chama onConfirm ao clicar em Salvar mesmo assim", () => {
    const props = renderizar();
    expect(props.onConfirm).not.toHaveBeenCalled();
    expect(screen.getByRole("heading", { name: "Parece repetida" })).toHaveFocus();
    expect(screen.getByText("Mercado central")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Salvar mesmo assim" }));
    expect(props.onConfirm).toHaveBeenCalledTimes(1);
  });

  it("Voltar e Esc chamam onCancel", () => {
    const props = renderizar();

    fireEvent.click(screen.getByRole("button", { name: "Voltar" }));
    expect(props.onCancel).toHaveBeenCalledTimes(1);

    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(props.onCancel).toHaveBeenCalledTimes(2);
  });
});
