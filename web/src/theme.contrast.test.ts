// @vitest-environment node
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const css = readFileSync(new URL("./index.css", import.meta.url), "utf8");

function tokens(selector: string): Record<string, string> {
  const block = css.split(`${selector} {`)[1]?.split("}")[0] ?? "";
  return Object.fromEntries(
    [...block.matchAll(/--([\w-]+):\s*(#[0-9a-fA-F]{6})/g)].map((m) => [m[1], m[2]]),
  );
}

function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function ratio(a = "", b = ""): number {
  const [x = 0, y = 0] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
}

const SURFACES = ["bg", "surface", "surface-elevated"];

describe.each([
  ["claro", ":root"],
  ["escuro", ".dark"],
])("contraste WCAG AA: tema %s", (_nome, selector) => {
  const t = tokens(selector);

  it.each(["fg", "muted", "accent", "warning", "destructive"])("texto %s >= 4,5", (token) => {
    for (const s of SURFACES) expect(ratio(t[token], t[s]), s).toBeGreaterThanOrEqual(4.5);
  });

  it("texto dos botões primário e destrutivo >= 4,5", () => {
    expect(ratio(t["accent-fg"], t["accent"])).toBeGreaterThanOrEqual(4.5);
    expect(ratio(t["accent-fg"], t["destructive"])).toBeGreaterThanOrEqual(4.5);
  });

  it("borda de campo >= 3", () => {
    for (const s of SURFACES) {
      expect(ratio(t["border-control"], t[s]), s).toBeGreaterThanOrEqual(3);
    }
  });
});
