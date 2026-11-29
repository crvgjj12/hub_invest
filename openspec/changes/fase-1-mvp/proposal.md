# Proposta: Fase 1 (MVP) do hub_invest

## Por que

O usuário mantém hoje o controle financeiro em um único HTML (`Planejamento_Financeiro.html`) com dados pessoais. A Fase 1 substitui esse arquivo por um app local de finanças pessoais (contas, cartões, faturas, transações, orçamento e relatórios), rodando só na máquina do usuário, sem nuvem e sem telemetria.

## O que muda

- Repositório Git local em `C:\dev\Projetos\hub_invest`, sem remoto, com regras de branch e de privacidade de dados.
- App local: API em `127.0.0.1` e frontend; banco SQLite criptografado em `%LOCALAPPDATA%\hub_invest\`.
- Domínio de dinheiro em centavos inteiros; parcelas, faturas, competência mensal.
- Importação única e explícita dos dados do HTML antigo, sem que o arquivo seja lido por ferramentas de IA.

## Fora de escopo (Fase 1)

- Multiusuário, sincronização, backup em nuvem, open finance, importação de OFX/CSV de bancos.
- Recuperação de senha (D7): esquecer a senha significa perder o banco, e a interface avisa.
- Alterar, mover ou versionar `Planejamento_Financeiro.html`.

## Capabilities

- `protecao-de-dados-locais`: dados pessoais e segredos fora do Git, do grafo e do índice; branch por tarefa.

## Riscos

- Ler o HTML antigo com ferramenta de IA exporia dados pessoais: mitigado por exclusão no `.gitignore`, `.graphifyignore` e índice do context-mode, conferido pela Cibersegurança.
- Stack do backend em revisão (Go + TypeScript): as tarefas B01+ param até o plano do CTO ser atualizado.
