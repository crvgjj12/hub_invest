# Visão geral

App de finanças pessoais de **um usuário** — o dono da máquina.

## O que é

- Contas, transações (receita/despesa/estorno/transferência), cartões com fatura, compras parceladas, recorrências, dashboard mensal.
- Binário único `hub_invest.exe` (Go + front embutido) servindo `127.0.0.1`; os dados ficam no **Supabase Postgres** (`sa-east-1`), acessados só pela API Go.
- Login pelo **Supabase Auth**; JWT é a única credencial que o cliente carrega.

## O que não é (Fase 1)

Multiusuário, multitenant, open finance, importação de OFX/CSV, hospedagem da API, app Android, offline, backup automático do plano grátis.

## Fontes

- Requisitos: `openspec/changes/fase-1-mvp/specs/`
- Tarefas e critérios: [[tarefas]]
- Plano técnico do CTO (fora do repo): `C:\Users\crvgj\OpenBot\Shared\hub_invest_plano_tecnico.md`
