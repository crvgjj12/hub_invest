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
});
