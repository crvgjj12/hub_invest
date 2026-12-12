import "@testing-library/jest-dom/vitest";
import { afterEach } from "vitest";

if (typeof window !== "undefined" && typeof window.matchMedia !== "function") {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    }),
  });
}

// O modo discreto é lembrado no localStorage: sem isto um teste liga e o
// seguinte já nasce com os valores ocultos.
afterEach(() => {
  if (typeof window !== "undefined") localStorage.removeItem("hub_invest_discreto");
});
