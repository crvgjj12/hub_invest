import createClient from "openapi-fetch";
import type { paths } from "./schema.gen";

/**
 * Cliente HTTP tipado a partir de api/openapi.yaml.
 * Usa a própria origem para aproveitar o proxy do Vite em dev e o servidor Go em produção.
 */
export const apiClient = createClient<paths>({
  baseUrl: typeof window !== "undefined" ? window.location.origin : "",
  fetch: (input: Request) => globalThis.fetch(input),
});
