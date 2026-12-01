import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { useDiscreteMode } from "@/contexts/discreteMode";
import AccountsPage from "./AccountsPage";

/**
 * Modo discreto no formulario de conta (revisao de privacidade).
 *
 * Regra: com o modo ligado, o valor monetario NAO pode existir no DOM — nem como
 * texto, nem em input.value, nem em aria-label, nem no document.title. Mascarar
 * com blur/opacity nao vale. Os dados sao ficticios (AGENTS.md regra 5).
 *
 * O toggle real vive no AppShell; aqui montamos um botao de teste ligado ao
 * mesmo provider, para medir o formulario isolado.
 */

const apiMock = vi.hoisted(() => ({
  GET: vi.fn(),
  POST: vi.fn(),
  PATCH: vi.fn(),
  DELETE: vi.fn(),
}));

vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const SALDO_CENTAVOS = 987654;
const SALDO_FORMATADO = "R$ 9.876,54";
const SEM_MOEDA = "9.876,54";

const conta = {
  id: "22222222-2222-4222-8222-222222222222",
  name: "Conta Ficticia",
  kind: "checking",
  institution: "Banco de Teste",
  openingBalance: SALDO_CENTAVOS,
  balance: SALDO_CENTAVOS,
  archived: false,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

function ok(data: unknown) {
  return { data, response: new Response(null, { status: 200 }) };
}

function ToggleDeTeste() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return (
    <button type="button" onClick={toggleDiscrete} aria-pressed={isDiscrete}>
      alternar modo discreto
    </button>
  );
}

function renderPage() {
  document.title = "Contas — hub_invest";
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <DiscreteModeProvider>
        <ToastProvider>
          <ToggleDeTeste />
          <AccountsPage />
        </ToastProvider>
      </DiscreteModeProvider>
    </QueryClientProvider>,
  );
}

/** Todas as superficies onde um valor monetario pode vazar. */
function vazamentos(): string[] {
  const achados: string[] = [];
  const corpo = document.body.outerHTML;
  if (corpo.includes(SALDO_FORMATADO)) achados.push("outerHTML");
  if (corpo.includes(SEM_MOEDA)) achados.push("outerHTML(sem R$)");

  for (const input of Array.from(document.querySelectorAll("input"))) {
    if (input.value.includes(SEM_MOEDA) || input.value.includes(SALDO_FORMATADO)) {
      achados.push(`input.value[${input.name || input.type}]`);
    }
  }
  for (const el of Array.from(document.querySelectorAll("[aria-label]"))) {
    const rotulo = el.getAttribute("aria-label") ?? "";
    if (rotulo.includes(SEM_MOEDA)) achados.push("aria-label");
  }
  if (document.title.includes(SEM_MOEDA)) achados.push("document.title");
  for (const el of Array.from(document.querySelectorAll(".blur, .opacity-0, [style*='blur']"))) {
    if ((el.textContent ?? "").includes(SEM_MOEDA)) achados.push("texto sob blur/opacity");
  }
  return achados;
}

function campSaldo(): HTMLInputElement {
  return screen.getByLabelText(/saldo inicial/i) as HTMLInputElement;
}

async function abrirEdicao() {
  const botao = (await screen.findAllByRole("button", { name: /^editar$/i }))[0];
  expect(botao).toBeDefined();
  fireEvent.click(botao as HTMLElement);
  await screen.findByText(/editar conta/i);
}

beforeEach(() => {
  vi.clearAllMocks();
  apiMock.GET.mockImplementation(async (path: string) => {
    if (path === "/api/v1/accounts") return ok({ items: [conta], page: { hasMore: false } });
    return ok({ items: [], page: { hasMore: false } });
  });
  apiMock.PATCH.mockResolvedValue(ok(conta));
});

afterEach(() => {
  cleanup();
});

describe("modo discreto no formulario de conta", () => {
  it("com o modo ligado antes de abrir, o saldo nao existe no DOM", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));

    await abrirEdicao();

    expect(vazamentos()).toEqual([]);
    expect(campSaldo().value).toBe("");
    expect(screen.getByText(/oculto; digite para alterar/i)).toBeTruthy();
  });

  it("ligar o modo com o formulario aberto esconde o valor do servidor", async () => {
    renderPage();
    await abrirEdicao();
    expect(campSaldo().value).toBe(SALDO_FORMATADO); // controle: visivel fora do modo

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(vazamentos()).toEqual([]));
    expect(campSaldo().value).toBe("");
  });

  it("desligar o modo sem ter digitado volta a mostrar o valor do servidor", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();
    expect(campSaldo().value).toBe("");

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(SALDO_FORMATADO));
  });

  it("PATCH nao envia openingBalance quando o campo esta oculto e vazio", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    expect(chamada).toBeDefined();
    const opcoes = chamada?.[1] as { body?: unknown } | undefined;
    const corpo = opcoes?.body ?? opcoes;
    expect(corpo).not.toHaveProperty("openingBalance");
  });

  it("sem digitacao, o valor do servidor nunca aparece no modo discreto", async () => {
    renderPage();
    await abrirEdicao();
    expect(campSaldo().value).toBe(SALDO_FORMATADO);

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("com o modo DESLIGADO, apagar de uma conta redonda nao reformata o campo", async () => {
    // R$ 1.000,00 -> apagar o ultimo zero da "R$ 1.000,0", que em centavos
    // continua 100000: e' esse o caso que travava o backspace.
    const contaRedonda = { ...conta, openingBalance: 100000, balance: 100000 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") {
        return ok({ items: [contaRedonda], page: { hasMore: false } });
      }
      return ok({ items: [], page: { hasMore: false } });
    });
    renderPage();
    await abrirEdicao();
    const campo = campSaldo();
    expect(campo.value).toBe("R$ 1.000,00");

    fireEvent.change(campo, { target: { value: "R$ 1.000,0" } });
    expect(campSaldo().value).toBe("R$ 1.000,0");

    fireEvent.change(campSaldo(), { target: { value: "R$ 1.000," } });
    expect(campSaldo().value).toBe("R$ 1.000,");

    // e apagar tudo continua sendo apagar tudo
    fireEvent.change(campSaldo(), { target: { value: "" } });
    expect(campSaldo().value).toBe("");
  });

  it("com saldo de R$ 1,00, digitar '1' fica '1' e nao volta para o valor formatado", async () => {
    const contaDeUmReal = { ...conta, openingBalance: 100, balance: 100 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") {
        return ok({ items: [contaDeUmReal], page: { hasMore: false } });
      }
      return ok({ items: [], page: { hasMore: false } });
    });
    renderPage();
    await abrirEdicao();
    const campo = campSaldo();
    expect(campo.value).toBe("R$ 1,00");

    fireEvent.change(campo, { target: { value: "1" } });

    expect(campSaldo().value).toBe("1");
  });
  // --- Reprovação da Dona Minúcia: digitação TECLA POR TECLA no modo discreto.
  // O campo não pode apagar o que a pessoa escreve, nem gravar valor errado, nem
  // "sumir" quando a digitação coincide com o saldo oculto.
  async function digitandoTeclaPorTecla(campo: HTMLInputElement, texto: string) {
    let acumulado = "";
    for (const tecla of texto) {
      acumulado += tecla;
      fireEvent.change(campo, { target: { value: acumulado } });
      // o campo precisa refletir exatamente o que foi digitado até aqui
      expect((screen.getByLabelText(/saldo inicial/i) as HTMLInputElement).value).toBe(acumulado);
    }
  }

  async function abrirNoModoDiscreto() {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();
  }

  it("oculto 5,00 + digitar '50,00' grava 5000 centavos (nao 0)", async () => {
    const contaCinco = { ...conta, openingBalance: 500, balance: 500 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaCinco], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    await abrirNoModoDiscreto();
    await digitandoTeclaPorTecla(campSaldo(), "50,00");

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    const corpo = (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
    expect(corpo?.openingBalance).toBe(5000);
  });

  it("oculto 1,00 + digitar '1000' grava 100000 centavos (nao 0)", async () => {
    const contaUm = { ...conta, openingBalance: 100, balance: 100 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaUm], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    await abrirNoModoDiscreto();
    await digitandoTeclaPorTecla(campSaldo(), "1000");

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    const corpo = (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
    expect(corpo?.openingBalance).toBe(100000);
  });

  it("oculto 0 + digitar '0,50' envia 50 centavos", async () => {
    const contaZero = { ...conta, openingBalance: 0, balance: 0 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaZero], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    await abrirNoModoDiscreto();
    await digitandoTeclaPorTecla(campSaldo(), "0,50");

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    const corpo = (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
    expect(corpo?.openingBalance).toBe(50);
  });

  it("acertar o valor oculto nao faz o campo sumir (nao revela o saldo)", async () => {
    const contaCinco = { ...conta, openingBalance: 500, balance: 500 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaCinco], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    await abrirNoModoDiscreto();
    const campo = campSaldo();
    // "5,00" equivale aos 500 centavos ocultos: o campo NAO pode ser esvaziado
    await digitandoTeclaPorTecla(campo, "5,00");
    expect((screen.getByLabelText(/saldo inicial/i) as HTMLInputElement).value).toBe("5,00");
  });
  // --- Refinamento do Agente 2FA: o descarte vale SO' no momento de ligar.

  it("o mesmo com o texto sem 'R$' (mesmo saldo em centavos)", async () => {
    renderPage();
    await abrirEdicao();
    const campo = campSaldo();

    fireEvent.change(campo, { target: { value: SEM_MOEDA } });
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });


  // ===== Regra FINAL (2FA via Minúcia/Flex, 30/11): ORIGEM do texto =====
  // 'servidor': o campo abriu pre-preenchido com o modo DESLIGADO; edicao
  //             parcial NAO muda a origem. Ao LIGAR o modo -> descartar.
  // 'usuario' : a pessoa esvaziou o campo ou substituiu tudo (selecionou tudo
  //             e digitou/colou). Ao LIGAR o modo -> manter.
  // Nunca se compara valor e nada e' descartado durante a digitacao.
  it("(a1) OFF + apagar o ultimo digito + ocultar -> limpo, sem residuo", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.change(campSaldo(), { target: { value: "R$ 9.876,5" } });

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(document.body.outerHTML).not.toContain("9.876,5");
    expect(vazamentos()).toEqual([]);
  });

  it("(a2) OFF + apagar e redigitar 1 caractere + ocultar -> limpo", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.change(campSaldo(), { target: { value: "R$ 9.876,5" } });
    fireEvent.change(campSaldo(), { target: { value: "R$ 9.876,54" } });

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("(b) ON + digitar -> nada se perde, inclusive desligar e religar", async () => {
    const contaCinco = { ...conta, openingBalance: 500, balance: 500 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaCinco], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();

    const campo = campSaldo();
    let acumulado = "";
    // valor autoral que NAO deriva do saldo do servidor (residuo fail-closed
    // apagaria um texto que contivesse pedaco do saldo)
    for (const tecla of "42,00") {
      acumulado += tecla;
      fireEvent.change(campo, { target: { value: acumulado } });
      expect((screen.getByLabelText(/saldo inicial/i) as HTMLInputElement).value).toBe(acumulado);
    }

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // desliga
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // liga
    await waitFor(() => expect(campSaldo().value).toBe("42,00"));
  });

  it("(c) OFF + editar o pre-preenchido + ocultar -> descarta (regra doPreenchido)", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.change(campSaldo(), { target: { value: "" } });
    fireEvent.change(campSaldo(), { target: { value: "42,00" } });

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    // o rascunho nasceu do pre-preenchido: descarta, nao importa o texto
    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("(d) OFF + selecionar tudo e digitar + ocultar -> descarta (nasceu do preenchido)", async () => {
    renderPage();
    await abrirEdicao();
    const campo = campSaldo();
    // seleciona tudo ANTES da mudanca (como o navegador faz em Ctrl+A)
    campo.setSelectionRange(0, campo.value.length);
    fireEvent.select(campo);
    fireEvent.change(campo, { target: { value: "42,00" } });

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("apos o descarte, o PATCH nao envia openingBalance", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.change(campSaldo(), { target: { value: "R$ 9.876,5" } });
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    const corpo = (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
    expect(corpo).not.toHaveProperty("openingBalance");
  });
  // --- Casos extras exigidos pela Dona Minúcia (30/11).
  function corpoDoPatch(): Record<string, unknown> | undefined {
    const chamada = apiMock.PATCH.mock.calls[0];
    return (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
  }

  async function digitando(campo: HTMLInputElement, texto: string) {
    let acumulado = "";
    for (const tecla of texto) {
      acumulado += tecla;
      fireEvent.change(campo, { target: { value: acumulado } });
      expect((screen.getByLabelText(/saldo inicial/i) as HTMLInputElement).value).toBe(acumulado);
    }
  }

  it("(f1) modo desligado, sem editar, ocultar -> campo vazio", async () => {
    renderPage();
    await abrirEdicao();
    expect(campSaldo().value).toBe(SALDO_FORMATADO);

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("(f2) digitar com ON, desligar, editar e ocultar de novo -> mantem", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();
    await digitando(campSaldo(), "12");

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // desliga
    await digitando(campSaldo(), "123");                                        // edita
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // liga

    await waitFor(() => expect(campSaldo().value).toBe("123"));
  });

  it("(f3) apos descartar e desligar, volta o valor do servidor e PATCH nao envia vazio", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "R$ 9.876,5"); // parcial do proprio saldo
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // desliga
    // volta o valor do servidor, sem o rascunho parcial
    await waitFor(() => expect(campSaldo().value).toBe(SALDO_FORMATADO));

    // agora no modo discreto e vazio: salvar nao pode zerar o saldo
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // liga
    await waitFor(() => expect(campSaldo().value).toBe(""));
    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));

    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    expect(corpoDoPatch()).not.toHaveProperty("openingBalance");
  });
  // --- Segundo ciclo (revisao da Dona Flexbox): apos o descarte, desligar
  // devolve o valor do servidor ao campo; editar parcialmente ESSE valor e
  // ocultar de novo NAO pode deixar o parcial no DOM.
  it("ciclo descarte -> mostrar -> apagar ultimo digito -> ocultar: limpo", async () => {
    renderPage();
    await abrirEdicao();

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // liga
    await waitFor(() => expect(campSaldo().value).toBe(""));                       // descartou

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // desliga
    await waitFor(() => expect(campSaldo().value).toBe(SALDO_FORMATADO));          // servidor de volta

    await digitando(campSaldo(), "R$ 9.876,5");                                    // parcial
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // liga de novo

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(document.body.outerHTML).not.toContain("9.876,5");
    expect(vazamentos()).toEqual([]);
  });

  it("ciclo com descarte seguido de salvar: nao envia openingBalance", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(SALDO_FORMATADO));

    await digitando(campSaldo(), "R$ 9.876,5");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));
    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    expect(corpoDoPatch()).not.toHaveProperty("openingBalance");
  });
  // --- Regra final (2FA via Zé, 30/11): ao LIGAR, lê o valor ATUAL do campo e
  // descarta se ele derive do saldo do servidor (texto inteiro ou substring de
  // 6+ chars encontrada dentro do saldo). Cobre undo e histórico do input.
  it("(g1) undo depois de apagar tudo nao deixa o saldo no DOM", async () => {
    renderPage();
    await abrirEdicao();
    const campo = campSaldo();
    fireEvent.change(campo, { target: { value: "" } });       // apaga tudo
    fireEvent.change(campo, { target: { value: SALDO_FORMATADO } }); // undo

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("(g2) segundo ciclo ocultar/mostrar/parcial/ocultar: limpo", async () => {
    renderPage();
    await abrirEdicao();
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(SALDO_FORMATADO));

    await digitando(campSaldo(), "R$ 9.876,5");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
  });

  it("(g3) aviso visivel quando o rascunho e' descartado ao ocultar", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "42,00");

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    const aviso = screen.getByText(/foi apagado ao ocultar/i);
    // o no do texto vive dentro da regiao viva (role=status) sempre montada
    expect(aviso.closest('[role="status"]')).toBeTruthy();
    // aviso sem nenhum valor
    expect(aviso.textContent).not.toMatch(/\d/);
    expect(vazamentos()).toEqual([]);
  });

  it("(g4) ocultar sem ter editado nao mostra aviso", async () => {
    renderPage();
    await abrirEdicao();

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(screen.queryByText(/foi apagado ao ocultar/i)).toBeNull();
    // a regiao viva continua no DOM (so' o texto entra nela)
    expect(document.getElementById("account-opening-hint")).toBeTruthy();
    expect(screen.getByText(/Valor oculto; digite para alterar/i)).toBeTruthy();
  });
  // --- SPEC FINAL (2FA): digitos na transicao + remount do input.
  it("(h1) digitar '9876' e ligar: descarta (digitos contidos no saldo)", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "9876");

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(campSaldo().value).toBe(""));
    expect(vazamentos()).toEqual([]);
  });

  it("(h2) edicao do pre-preenchido e' descartada mesmo com 2 digitos", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "12");

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    // a regra por origem nao olha o texto: nasceu do preenchido, descarta
    await waitFor(() => expect(campSaldo().value).toBe(""));
  });

  it("(h3) o no do input e' outro depois de ligar (sem historico de Ctrl+Z)", async () => {
    renderPage();
    await abrirEdicao();
    const antes = campSaldo();

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(campSaldo().value).toBe(""));

    expect(campSaldo()).not.toBe(antes);
  });

  it("(h4) 5,00 oculto + digitar '50,00' tecla por tecla grava 5000 centavos", async () => {
    const contaCinco = { ...conta, openingBalance: 500, balance: 500 };
    apiMock.GET.mockImplementation(async (path: string) => {
      if (path === "/api/v1/accounts") return ok({ items: [contaCinco], page: { hasMore: false } });
      return ok({ items: [], page: { hasMore: false } });
    });
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();
    await digitando(campSaldo(), "50,00");

    fireEvent.click(screen.getByRole("button", { name: /salvar/i }));
    await waitFor(() => expect(apiMock.PATCH).toHaveBeenCalled());
    const chamada = apiMock.PATCH.mock.calls[0];
    const corpo = (chamada?.[1] as { body?: Record<string, unknown> } | undefined)?.body;
    expect(corpo?.openingBalance).toBe(5000);
  });
  // --- Aviso de descarte: condições do Dudu (INSTRUCAO-UX-AVISO-DESCARTE).
  it("aviso some ao digitar e volta a dica normal", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "42,00");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(screen.getByText(/foi apagado ao ocultar/i)).toBeTruthy());

    await digitando(campSaldo(), "7");

    await waitFor(() => expect(screen.queryByText(/foi apagado ao ocultar/i)).toBeNull());
    expect(screen.getByText(/Valor oculto; digite para alterar/i)).toBeTruthy();
  });

  it("aviso some ao mostrar os valores", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "42,00");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(screen.getByText(/foi apagado ao ocultar/i)).toBeTruthy());

    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));

    await waitFor(() => expect(screen.queryByText(/foi apagado ao ocultar/i)).toBeNull());
  });

  it("aviso reaparece num segundo ciclo de descarte", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "42,00");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(screen.getByText(/foi apagado ao ocultar/i)).toBeTruthy());
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // mostra
    await waitFor(() => expect(screen.queryByText(/foi apagado ao ocultar/i)).toBeNull());

    await digitando(campSaldo(), "99");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i })); // oculta

    await waitFor(() => expect(screen.getByText(/foi apagado ao ocultar/i)).toBeTruthy());
  });

  it("a dica e o aviso nunca aparecem juntos, e o campo os descreve", async () => {
    renderPage();
    await abrirEdicao();
    await digitando(campSaldo(), "42,00");
    fireEvent.click(screen.getByRole("button", { name: /alternar modo discreto/i }));
    await waitFor(() => expect(screen.getByText(/foi apagado ao ocultar/i)).toBeTruthy());

    expect(screen.queryByText(/Valor oculto; digite para alterar/i)).toBeNull();
    expect(campSaldo().getAttribute("aria-describedby")).toBe("account-opening-hint");
  });
  // --- Placeholder do campo de saldo (Dudu).
  it("placeholder: edicao com o modo LIGADO mostra 'Valor oculto'", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    await abrirEdicao();
    expect(campSaldo().getAttribute("placeholder")).toBe("Valor oculto");
    expect(campSaldo().getAttribute("placeholder")).not.toContain("•");
  });

  it("placeholder: edicao com o modo DESLIGADO mantem 'R$ 0,00'", async () => {
    renderPage();
    await abrirEdicao();
    expect(campSaldo().getAttribute("placeholder")).toBe("R$ 0,00");
  });

  it("placeholder: criacao de conta nao muda, mesmo com o modo ligado", async () => {
    renderPage();
    fireEvent.click(await screen.findByRole("button", { name: /alternar modo discreto/i }));
    const abrir = await screen.findByRole("button", { name: /nova conta/i });
    fireEvent.click(abrir);
    // aguarda o formulario de criacao (campo de nome), nao o titulo
    await screen.findByLabelText(/nome/i);
    expect(campSaldo().getAttribute("placeholder")).toBe("R$ 0,00");
  });
});
