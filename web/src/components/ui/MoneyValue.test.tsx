import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeContext } from "@/contexts/discreteMode";
import { MoneyValue } from "./MoneyValue";

const renderValue = (isDiscrete: boolean) =>
  render(
    <DiscreteModeContext.Provider
      value={{ isDiscrete, toggleDiscrete: vi.fn(), setDiscrete: vi.fn() }}
    >
      <MoneyValue cents={1234567} />
    </DiscreteModeContext.Provider>,
  ).container;

describe("MoneyValue no modo discreto", () => {
  afterEach(cleanup);

  it("controle: fora do modo discreto o valor aparece", () => {
    expect(renderValue(false).textContent).toContain("12.345,67");
  });

  it("não deixa o valor no DOM nem usa blur/opacity para esconder", () => {
    const html = renderValue(true).innerHTML;
    expect(html).not.toMatch(/12\.345|1234567/);
    expect(html).not.toMatch(/blur|opacity|invisible/);
    expect(html).toContain("Valor oculto pelo modo discreto");
  });

  it("usa aria-hidden no simbolo + texto sr-only, sem aria-label em span", () => {
    const c = renderValue(true);
    // o simbolo e' decorativo
    const simbolo = c.querySelector('[aria-hidden="true"]');
    expect(simbolo).toBeTruthy();
    expect(simbolo?.textContent).toContain("•");
    // o texto para leitor de tela existe de verdade no DOM e e' visualmente oculto
    const srOnly = c.querySelector(".sr-only");
    expect(srOnly?.textContent).toBe("Valor oculto pelo modo discreto");
    // aria-label em <span> sem papel nao e' permitido
    expect(c.querySelector("[aria-label]")).toBeNull();
  });
});
