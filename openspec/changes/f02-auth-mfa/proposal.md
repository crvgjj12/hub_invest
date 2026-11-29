# Proposta: F02 — Login, sessão, recuperação e bloqueio

## Por que

O app precisa autenticar o usuário único via Supabase Auth (`P3`) com MFA TOTP obrigatório (`P4`), mantendo o token exclusivamente em memória (`P1`), enviando-o apenas à API Go local e encerrando a sessão automaticamente após inatividade configurável (`P2`) ou bloqueio manual.

## O que muda

- Instalação de `@supabase/supabase-js` exclusivamente para autenticação.
- Cliente Supabase inicializado em runtime a partir de `/api/config/public` com `persistSession: false` e `detectSessionInUrl: false` (`P1`).
- Middleware no cliente `openapi-fetch` anexando `Authorization: Bearer <token>` apenas para `/api/...` e redirecionando para `/login` em respostas `401`.
- Fluxo de login sem tela de cadastro público (`P3`), recuperação de senha por e-mail com remoção imediata do token da URL, e verificação/ativação obrigatória de MFA TOTP `aal2` com lembrete para salvar códigos de recuperação (`P4`).
- Botão "Sair / Bloquear" e auto-lock por inatividade (padrão 15 min, configurável entre 5 e 60 min — `P2`), limpando cache do TanStack Query, formulários e histórico de rota protegida.
- Mensagens claras para ausência de internet e projeto pausado; erros de login e recuperação sem revelar existência de e-mail.
- Garantia e teste de que `ErrorBoundary` não exibe *stack trace* ao usuário.

## Fora de escopo

- Tela de cadastro público (`P3`), criação de usuário no app, regras de negócio financeiras (`F03`–`F09`) e E2E Playwright (`F10`).
- Alteração de `api/openapi.yaml`.

## Capabilities

- `auth-mfa`: Autenticação em memória, MFA TOTP obrigatório (`aal2`), recuperação de senha segura, auto-lock configurável (5–60 min), limpeza de cache/formulários no bloqueio e envio restrito do Bearer token à API própria.

## Riscos

- Sem projetos Supabase `dev`/`prod` configurados no backend (`/api/config/public` retornando 503), o login exibe estado claro de serviço indisponível/não configurado sem quebrar a interface; testes unitários cobrem os fluxos com mocks determinísticos.
