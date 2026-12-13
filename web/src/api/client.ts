import createClient, { type Middleware } from "openapi-fetch";
import { getApiAccessToken, notifyUnauthorized } from "./authBridge";
import type { paths } from "./schema.gen";

/** Código do corpo de erro; corpo ilegível devolve undefined. */
async function errorCode(response: Response): Promise<string | undefined> {
  try {
    const body = (await response.clone().json()) as { error?: { code?: string } };
    return body.error?.code;
  } catch {
    return undefined;
  }
}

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
  async onResponse({ response }) {
    // "reauth_necessaria" pede login recente: a tela explica, sem derrubar a sessão.
    if (response.status === 401 && (await errorCode(response)) !== "reauth_necessaria") {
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
