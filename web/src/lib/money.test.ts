import { describe, expect, it } from "vitest";
import moneyVectors from "../../../testdata/money_vectors.json";
import { formatBRL, parseBRL } from "./money";

describe("money (BRL <-> centavos)", () => {
  it("bate 100% com testdata/money_vectors.json (B03)", () => {
    for (const v of moneyVectors) {
      expect(parseBRL(v.entrada), `parseBRL(${v.entrada})`).toBe(v.centavos);
      if (v.formatado !== "") {
        expect(formatBRL(v.centavos), `formatBRL(${v.centavos})`).toBe(v.formatado);
      }
    }
  });

  it("recusa ponto flutuante em formatBRL", () => {
    expect(() => formatBRL(12.34)).toThrow(RangeError);
    expect(() => formatBRL(Number.NaN)).toThrow(RangeError);
  });

  it("rejeita entradas inválidas ou com mais de 2 casas", () => {
    expect(parseBRL("")).toBeNull();
    expect(parseBRL("abc")).toBeNull();
    expect(parseBRL("10,555")).toBeNull();
    expect(parseBRL("1.23,45")).toBeNull();
  });
});