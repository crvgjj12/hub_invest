# Decisões — índice

Um ADR por decisão. Requisitos ficam em `openspec/`; aqui fica o **porquê** e o impacto.

## Tomadas (D1–D8)

| # | Decisão | ADR | Antes de |
|---|---|---|---|
| D1 | Compra com data igual ou posterior ao fechamento vai para a próxima fatura; dia inexistente usa o último do mês | [[D1-fatura-fechamento]] | B08 |
| D2 | Competência de compra no cartão = mês de vencimento da fatura | [[D2-competencia-cartao]] | B08 |
| D3 | Pagar fatura é `transfer`; `transactions` tem `transfer_account_id?` e `invoice_id?` | [[D3-pagar-fatura-transferencia]] | B04 |
| D4 | `transactions.status` = `planned`/`posted` | [[D4-status-transacao]] | B04 |
| D5 | Supabase Postgres `sa-east-1` + Supabase Auth; TLS `verify-full`; papéis `hub_app`/`hub_migrator`; schema `app`; RLS | [[D5-supabase]] | B01 |
| D6 | `%LOCALAPPDATA%\hub_invest\` só com config e segredos cifrados por DPAPI; nenhum dado financeiro em disco | [[D6-dados-locais]] | B02 |
| D7 | **Removida** (não há mais senha própria do banco) | [[D7-removida]] | — |
| D8 | `myFuel`, `myMarket`, `myNaofixos` → cartão Inter, cada um com categoria própria | [[D8-cartao-inter]] | B12 |

## Propostas do Tech Lead (pendentes)

Não estão no plano v3; aguardam CTO e S0 v3.

| # | Proposta | ADR |
|---|---|---|
| P1 | Sessão do `supabase-js` só em memória (`persistSession: false`) | [[P1-sessao-em-memoria]] |
| P2 | Auto-lock: sem uso, encerra sessão e limpa a tela (padrão 15 min, de 5 a 60) | [[P2-auto-lock]] |
| P3 | Cadastro público desligado; um usuário criado pelo painel | [[P3-cadastro-fechado]] |
| P4 | MFA TOTP obrigatório; API exige `aal2` | [[P4-mfa-obrigatorio]] |
| P5 | Porta local fixa e configurável (padrão 3333) | [[P5-porta-fixa]] |
| P6 | Só chaves JWT assimétricas; recusar HS256 e `none` | [[P6-jwt-assimetrico]] |
| P7 | FKs compostas com `user_id` | [[P7-fk-composta]] |
| P8 | Credencial `hub_migrator` pedida a cada migração, não guardada | [[P8-migrator-sem-disco]] |

## Segurança

| # | Decisão | ADR |
|---|---|---|
| SEG-1 | Exclusão LGPD por função `SECURITY DEFINER` sem parâmetros, dono `hub_privacy_owner` (NOLOGIN); `hub_app` só tem EXECUTE, nunca DELETE | [[SEG1-exclusao-lgpd]] |

## Contrato

| # | Decisão | ADR |
|---|---|---|
| B05 | `includeArchived` substitui `includeDeleted`; excluído nunca volta em listagem | [[B05-filtro-arquivadas]] |
| F04 | Modo discreto: saldo não existe no DOM; valor digitado pelo usuário sobrevive à troca de modo | [[F04-modo-discreto-conta]] |
| F29 | A11y: valor oculto em sr-only, erros de campo descritos, toast único com erro persistente, alvos de 44 px | [[F29-acessibilidade-task29]] |
| UX1 | Visão Geral na F1: sem gamificação, "Saldo em contas", modo discreto oculta só valores | [[UX1-visao-geral-f1]] |
