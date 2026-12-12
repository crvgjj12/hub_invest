import { cleanup, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import ResetPasswordPage from "./ResetPasswordPage";

vi.mock("@/contexts/auth", () => ({
  useAuth: () => ({
    status: "anonymous",
    applyRecoveryTokens: vi.fn(),
    completePasswordRecovery: vi.fn(),
  }),
}));
vi.mock("@/contexts/toast", () => ({ useToast: () => ({ notify: vi.fn() }) }));

afterEach(cleanup);

describe("ResetPasswordPage", () => {
  it("tem exatamente um h1", () => {
    render(
      <MemoryRouter>
        <ResetPasswordPage />
      </MemoryRouter>,
    );
    const titulos = screen.getAllByRole("heading", { level: 1 });
    expect(titulos.map((t) => t.textContent)).toEqual(["Redefinir senha"]);
  });
});
