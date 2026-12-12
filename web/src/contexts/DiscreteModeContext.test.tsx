import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useDiscreteMode } from "./discreteMode";
import { DiscreteModeProvider } from "./DiscreteModeContext";

function Sonda() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  return <button onClick={toggleDiscrete}>{isDiscrete ? "ligado" : "desligado"}</button>;
}

const montar = () =>
  render(
    <DiscreteModeProvider>
      <Sonda />
    </DiscreteModeProvider>,
  );

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  localStorage.removeItem("hub_invest_discreto");
});

describe("modo discreto lembrado", () => {
  it("continua ligado depois de remontar", () => {
    const { unmount } = montar();
    fireEvent.click(screen.getByRole("button"));
    unmount();
    montar();
    expect(screen.getByRole("button").textContent).toBe("ligado");
  });

  it("valor estranho fica desligado", () => {
    localStorage.setItem("hub_invest_discreto", "true");
    montar();
    expect(screen.getByRole("button").textContent).toBe("desligado");
  });

  it("armazenamento que lança erro não quebra", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    montar();
    fireEvent.click(screen.getByRole("button"));
    expect(screen.getByRole("button").textContent).toBe("ligado");
  });
});
