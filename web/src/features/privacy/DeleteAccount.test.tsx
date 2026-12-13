import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { useEffect, useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { RequireAuth } from "@/features/auth/RequireAuth";
import { DeleteAccountCard } from "./DeleteAccountCard";

const apiMock = vi.hoisted(() => ({ DELETE: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

const auth = vi.hoisted(() => ({
  status: "authenticated",
  lockSession: vi.fn(),
  sair: () => {},
}));
vi.mock("@/contexts/auth", () => ({
  useAuth: () => ({ status: auth.status, lockSession: auth.lockSession }),
}));

const apagado = () => ({ response: new Response(null, { status: 204 }) });
const falha = (status: number, code: string) => ({
  error: { error: { code, message: "x" } },
  response: new Response(null, { status }),
});

let cache: QueryClient;

function Login() {
  const location = useLocation();
  return <p>login, volta para {(location.state as { from?: string } | null)?.from}</p>;
}

function App() {
  const [, setVez] = useState(0);
  useEffect(() => {
    auth.sair = () => {
      auth.status = "unauthenticated";
      setVez((v) => v + 1);
    };
  }, []);
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route element={<RequireAuth />}>
        <Route path="/privacidade" element={<DeleteAccountCard />} />
      </Route>
    </Routes>
  );
}

function renderizar(loginRemoval?: boolean) {
  cache = new QueryClient();
  cache.setQueryData(["public-config"], { loginRemoval });
  cache.setQueryData(["contas"], [{ saldo: 1 }]);
  render(
    <QueryClientProvider client={cache}>
      <ToastProvider>
        <MemoryRouter initialEntries={["/privacidade"]}>
          <App />
        </MemoryRouter>
      </ToastProvider>
    </QueryClientProvider>,
  );
}

const abrir = () => fireEvent.click(screen.getByRole("button", { name: "Excluir minha conta" }));
const digitar = (valor: string) =>
  fireEvent.change(screen.getByLabelText("Digite EXCLUIR TUDO"), { target: { value: valor } });
const botao = () => screen.getByRole<HTMLButtonElement>("button", { name: /Excluir tudo|Excluindo/ });
const enviar = () => {
  abrir();
  digitar("EXCLUIR TUDO");
  fireEvent.click(botao());
};

describe("Privacidade: excluir minha conta (H19)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    auth.status = "authenticated";
    auth.lockSession.mockImplementation(async () => auth.sair());
  });
  afterEach(cleanup);

  it("texto diferente do exato: botão travado e nenhuma chamada", () => {
    renderizar();
    abrir();
    expect(document.activeElement).toBe(screen.getByLabelText("Digite EXCLUIR TUDO"));
    for (const texto of ["", "excluir tudo", "EXCLUIR TUDO ", "EXCLUIR"]) {
      digitar(texto);
      expect(botao().disabled).toBe(true);
      fireEvent.submit(botao().closest("form")!);
    }
    expect(apiMock.DELETE).not.toHaveBeenCalled();
  });

  it("204 com remoção de login: confirmação no corpo, cache vazio e login", async () => {
    apiMock.DELETE.mockResolvedValue(apagado());
    renderizar(true);
    enviar();
    expect(botao().textContent).toBe("Excluindo...");
    expect(botao().disabled).toBe(true);
    await waitFor(() => expect(screen.getByText(/login, volta para \/privacidade/)).toBeTruthy());
    expect(screen.getByText("Seus dados foram apagados e seu login também.")).toBeTruthy();
    expect(cache.getQueryCache().getAll()).toHaveLength(0);
    const [rota, opcoes] = apiMock.DELETE.mock.calls[0]!;
    expect(rota).toBe("/api/v1/privacy/account");
    expect(opcoes.body).toEqual({ confirmation: "EXCLUIR TUDO" });
    expect(opcoes.params.header["Idempotency-Key"]).toBeTruthy();
  });

  it("204 sem remoção de login: avisa que o login ainda existe", async () => {
    apiMock.DELETE.mockResolvedValue(apagado());
    renderizar(false);
    enviar();
    await waitFor(() => expect(screen.getByText(/login, volta para/)).toBeTruthy());
    expect(screen.getByText(/Seu login ainda existe/)).toBeTruthy();
  });

  it("401 reauth_necessaria: explica, mantém a tela e só sai pelo botão", async () => {
    apiMock.DELETE.mockResolvedValue(falha(401, "reauth_necessaria"));
    renderizar();
    enviar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Por segurança, entre de novo e repita.",
    );
    expect(auth.lockSession).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Entrar de novo" }));
    await waitFor(() => expect(screen.getByText(/login, volta para \/privacidade/)).toBeTruthy());
  });

  it("502 login_nao_removido: limpa os dados do cache e permite repetir com chave nova", async () => {
    apiMock.DELETE.mockResolvedValueOnce(falha(502, "login_nao_removido")).mockResolvedValue(
      apagado(),
    );
    renderizar(true);
    enviar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Seus dados foram apagados, mas o login não. Tente de novo.",
    );
    expect(cache.getQueryData(["contas"])).toBeUndefined();
    expect(botao().disabled).toBe(false);
    fireEvent.click(botao());
    await waitFor(() => expect(apiMock.DELETE).toHaveBeenCalledTimes(2));
    const chaves = apiMock.DELETE.mock.calls.map((c) => c[1].params.header["Idempotency-Key"]);
    expect(chaves[0]).not.toBe(chaves[1]);
  });
});
