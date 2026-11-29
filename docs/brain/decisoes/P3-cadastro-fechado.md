# P3 — Cadastro público desligado

**Status:** proposta · **Decide:** CTO + Cibersegurança · **Vale antes de:** B02

## Proposta

Desligar o cadastro público no Supabase Auth. O único usuário é criado pelo painel.

## Por quê

A chave `anon` é pública. Com cadastro aberto, qualquer pessoa cria conta no projeto.

## Se recusada

Um desconhecido cadastrado poderia enviar requisições autenticadas à API; o RLS o isola dos dados, mas a superfície de ataque cresce.
