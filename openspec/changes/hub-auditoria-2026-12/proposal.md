# Proposta: hub-auditoria-2026-12 — Correções de UX, QA, Segurança e Executável Fácil

## Por quê
A auditoria ponta a ponta do `hub_invest` (13/12/2026, relatório em `C:\dev\Projetos\_orquestrador\relatorios\hub_invest\auditoria-2026-12-13.md`) encontrou:
- Rotas no menu principal (`/imposto-de-renda`, `/assinaturas`) que ainda disparam `501` e travam ou exibem erro em uso normal.
- `/contas` ocultando o saldo calculado porque `GET /api/v1/accounts` não preenche `balance` (`internal/app/contas.go:94-135`).
- Barra inferior mobile de 3 linhas (`168 px` tampando conteúdo) sem acesso a `/privacidade` e sem seletor de auto-lock.
- Toasts cobrindo botões de salvar, falhas silenciosas em `/importar` e `/orcamento`, jargão interno `"etapa F05/F09"`, modo discreto ligado por padrão no primeiro acesso e ausência de launcher `.exe` sem terminal.

## Escopo
- Corrigir bugs funcionais e de acessibilidade em frontend e backend (`GET /api/v1/accounts`).
- Limpar navegação mobile, anti-slop, mensagens e validações de formulário.
- Entregar launcher `hub_invest.exe` de duplo clique (sem terminal e sem custo novo).
- Ação externa pendente do CEO: confirmar usuário de teste e desligar `disable_signup` no painel do Supabase (`P3-cadastro-fechado.md`).
