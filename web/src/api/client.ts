import createClient, { type Middleware } from "openapi-fetch";
import { getApiAccessToken, notifyUnauthorized } from "./authBridge";
import type { paths } from "./schema.gen";

const authMiddleware: Middleware = {
  onRequest({ request }) {
    const token = getApiAccessToken();
    if (!token) return request;

    const reqUrl = new URL(request.url, window.location.origin);
    if (reqUrl.origin === window.location.origin && reqUrl.pathname.startsWith("/api/")) {
      request.headers.set("Authorization", `Bearer ${token}`);
    }
    return request;
  },
  onResponse({ response }) {
    if (response.status === 401) {
      notifyUnauthorized();
    }
    return response;
  },
};

/**
 * Cliente HTTP tipado a partir de api/openapi.yaml.
 * Envia o Bearer token apenas para /api/ na própria origem e trata 401.
 */
export const apiClient = createClient<paths>({
  baseUrl: typeof window !== "undefined" ? window.location.origin : "",
  fetch: (input: Request) => globalThis.fetch(input),
});

apiClient.use(authMiddleware);
