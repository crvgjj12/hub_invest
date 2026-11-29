# Como rodar e buildar

## Pré-requisitos

| Ferramenta | Versão usada |
|---|---|
| Go | 1.27.4 |
| Task | 3.54.0 |
| oapi-codegen | 2.8.2 (`go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2`) |
| Node | ≥ 22 (testado em 24.20.0) |
| pnpm | 12.16.1 |

## Comandos

```bash
pnpm install --dir web     # uma vez
task gen                   # gera Go e TS a partir de api/openapi.yaml
task lint                  # go vet + oxlint
task test                  # go test + vitest
task build                 # front -> internal/webui/dist, depois binário em bin/
task check-gen             # falha se o contrato mudou sem regerar
task dev                   # sobe a API; o front em dev: pnpm --dir web dev
```

## Dev com hot reload

Dois terminais: `task dev` (API em `127.0.0.1:3333`) e `pnpm --dir web dev` (Vite faz proxy de `/api`).

## Notas

- TypeScript do web está em 5.9.3: TypeScript 7 quebra o `openapi-typescript`.
- `internal/webui/dist/` guarda só o `.gitignore` no Git; o restante é gerado no build.
- O servidor só escuta em `127.0.0.1`; qualquer outro endereço é recusado no start.
