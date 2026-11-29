import { describe, expect, it } from "vitest";
import { formatBRL, parseBRL } from "./money";

describe("money (BRL <-> centavos)", () => {
  it("formata centavos inteiros para BRL", () => {
    expect(formatBRL(123456)).toBe("R$\u00a01.234,56");
    expect(formatBRL(0)).toBe("R$\u00a00,00");
    expect(formatBRL(5)).toBe("R$\u00a00,05");
    expect(formatBRL(-5099)).toBe("-R$\u00a050,99");
  });

  it("recusa ponto flutuante em formatBRL", () => {
    expect(() => formatBRL(12.34)).toThrow(RangeError);
    expect(() => formatBRL(Number.NaN)).toThrow(RangeError);
  });

  it("converte strings BRL válidas para centavos", () => {
    expect(parseBRL("1.234,56")).toBe(123456);
    expect(parseBRL("R$ 1.234,56")).toBe(123456);
    expect(parseBRL("-50,99")).toBe(-5099);
    expect(parseBRL("0,00")).toBe(0);
    expect(parseBRL("-0,00")).toBe(0);
    expect(parseBRL("100")).toBe(10000);
    expect(parseBRL("10,5")).toBe(1050);
  });

  it("rejeita entradas inválidas ou com mais de 2 casas", () => {
    expect(parseBRL("")).toBeNull();
    expect(parseBRL("abc")).toBeNull();
    expect(parseBRL("10,555")).toBeNull();
    expect(parseBRL("1.23,45")).toBeNull();
  });

  it("mantém ida e volta exata em valores de borda", () => {
    const cases = [0, 1, 99, 100, 123456, -99999999, 90071992547409];
    for (const cents of cases) {
      expect(parseBRL(formatBRL(cents))).toBe(cents);
    }
  });
});
