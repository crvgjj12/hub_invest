# hub_invest — instruções para agentes

App de finanças pessoais de um usuário. API em **Go** (binário único, `127.0.0.1`), front em **React + TypeScript**, dados no **Supabase Postgres** (schema `app`, RLS). Nenhum cliente fala com o banco.

## Antes de começar

1. Leia o Vault `docs/brain/` — comece por `00-indice.md`.
2. Leia a spec em `openspec/changes/fase-1-mvp/`.
3. Consulte o grafo: `graphify query "<sua dúvida>"`.

## Ao terminar

Atualize o Vault (`docs/brain/`) na mesma branch e rode `graphify update .`.

## Regras obrigatórias (valem para todo agente)

### 1. Dinheiro, datas e entrada

1. Dinheiro SHALL ser tratado apenas em **centavos inteiros** (`int64` no Go, `bigint` no banco, inteiro no JSON); nenhum float.
2. Data SHALL ser `YYYY-MM-DD`; competência SHALL ser `YYYY-MM`.
3. Toda entrada SHALL ser validada **no Go** (Zod no front é só UX); SQL SHALL ser só via `sqlc` ou parâmetros.
4. Logs SHALL NOT conter valores financeiros, descrições, nomes, e-mail, senha, token, connection string, cookie ou corpo de requisição/resposta.
5. Testes, fixtures, seeds e screenshots SHALL usar apenas dados fictícios. Nunca copiar valores ou nomes do HTML antigo; nunca testar contra o projeto de produção.
6. `Planejamento_Financeiro.html` SHALL NOT ser alterado, movido nem versionado.
7. Concluída = revisão aprovada de **Cibersegurança** e **Auditor/QA**.
8. Falhou 2 vezes: parar e escalar ao CTO com a evidência.
9. `api/openapi.yaml` é a fonte da verdade e pertence ao Backend. Código gerado não se edita à mão. O Frontend pede mudança de contrato; não escreve tipo de API nem regra financeira em TS.
10. Nenhum cliente SHALL receber credencial do banco nem a chave `service_role`; dados só pela API Go.
11. Toda tarefa que muda arquitetura, decisão, segurança, tarefa ou status SHALL atualizar o Vault `docs/brain/` na mesma branch.

### 2. Git e branches

- Uma branch por agente e tarefa: `backend/b05-contas`, `frontend/f03-contas`, `seguranca/<assunto>`, `qa/<assunto>`.
- Nenhum commit direto na `main`; entra só por merge, após aprovação de Cibersegurança e Auditor/QA.
- Exceção única: o commit inicial vazio que criou a `main` (B00).
- Trabalho em paralelo usa um `git worktree` por frente.
- Remote: `origin` = `https://github.com/crvgjj12/hub_invest.git`.

### 3. Ferramentas

| Ferramenta | Uso | Evidência na entrega |
|---|---|---|
| `/ponytail full` | ativo ao iniciar a sessão; solução mínima | declarado |
| OpenSpec (`openspec/`) | proposta antes do código; spec e tasks atualizadas | caminho e `openspec validate` |
| graphify | consultar antes de explorar; atualizar depois | grafo atualizado |
| context-mode | saídas grandes processadas por ele | declarado |
| caveman | comunicação curta entre agentes | relatório curto |

- Ferramenta que falhar ou não existir: avisar antes de seguir, nunca pular em silêncio.
- Nenhuma ferramenta SHALL ler, indexar ou enviar para fora o HTML antigo, o JSON exportado, dados do banco ou segredos.

## Estrutura

```
api/openapi.yaml          contrato (fonte da verdade)
cmd/hub_invest/           servidor + embed do web/dist
cmd/hubctl/               migrate, config, import, check
internal/domain/          regras puras
internal/app/             casos de uso
internal/store/           pgx, sqlc, migrations goose, papéis/RLS
internal/auth/            JWT Supabase, user_id no contexto
internal/secure/          DPAPI e ACL
internal/httpapi/         handlers e middlewares
internal/legacyimport/    importador do HTML antigo
web/                      React + Vite
testdata/                 fixtures fictícios
docs/brain/               Vault Obsidian (memória do projeto)
openspec/                 specs e mudanças
```

## Estado atual

- B00, B00A e B00B concluídos, aguardando revisão e merge.
- **Bloqueado:** B01/B02 aguardam S0 v3 (P1–P8) e a criação dos projetos Supabase pelo usuário.
- Detalhes em `docs/brain/status-fases.md`.
