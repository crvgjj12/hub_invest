# Spec Delta

## Purpose

Mantém dados financeiros pessoais e segredos fora do controle de versão e fora de qualquer ferramenta que possa indexá-los ou enviá-los a terceiros, e garante que todo trabalho aconteça em branch própria.

## ADDED Requirements

### Requirement: Dados pessoais nunca entram no controle de versão

O repositório SHALL ignorar `Planejamento_Financeiro.html`, arquivos `.env*`, bancos SQLite (`*.db`, `*.db-*`, `*.sqlite`, `*.sqlite3`) e exportações JSON de dados, de modo que `git status` nunca os liste como rastreáveis.

#### Scenario: Arquivo HTML antigo ignorado

- **WHEN** `git status` é executado na raiz do repositório com o HTML antigo presente
- **THEN** o HTML não aparece como arquivo não rastreado nem modificado
- **AND** `git check-ignore -v Planejamento_Financeiro.html` retorna uma regra do `.gitignore`

#### Scenario: Banco e segredos ignorados

- **WHEN** um arquivo `data.db`, `data.db-wal`, `.env` ou `.env.local` é criado na raiz
- **THEN** `git check-ignore` confirma que cada um é ignorado

### Requirement: Ferramentas de análise não leem dados pessoais

O grafo do graphify e o índice do context-mode SHALL excluir o HTML antigo, bancos, exportações JSON e arquivos `.env*`.

#### Scenario: Grafo sem o HTML antigo

- **WHEN** o grafo do graphify é gerado na raiz do projeto
- **THEN** nenhum nó do grafo referencia `Planejamento_Financeiro.html` nem arquivos de banco ou `.env*`

#### Scenario: Índice sem dados pessoais

- **WHEN** um arquivo é indexado pelo context-mode a partir da raiz
- **THEN** `Planejamento_Financeiro.html`, bancos e `.env*` não entram no índice

### Requirement: Trabalho em branch própria

Nenhum commit SHALL ser feito diretamente na `main`, exceto o commit inicial vazio que cria o repositório.

#### Scenario: Branch de tarefa criada

- **WHEN** uma tarefa de backend começa
- **THEN** existe uma branch `backend/<id>-<assunto>` criada a partir da `main`
- **AND** o trabalho é commitado nela, não na `main`

### Requirement: Configuração de projeto validada pelo OpenSpec

O projeto SHALL manter as regras de trabalho (Definição de Pronto e protocolo de tools) documentadas nas instruções do projeto e uma mudança OpenSpec válida para a Fase 1.

#### Scenario: Validação do OpenSpec

- **WHEN** `openspec validate --all` é executado
- **THEN** a mudança `fase-1-mvp` passa sem erros
- **AND** as instruções do projeto citam as cinco ferramentas e a regra de branches
