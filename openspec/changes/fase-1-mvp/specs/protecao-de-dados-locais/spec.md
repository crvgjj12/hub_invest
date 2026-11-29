# Spec Delta

## Purpose

Mantém dados financeiros pessoais fora de qualquer ferramenta que possa indexá-los ou enviá-los a terceiros, garante que o disco local não guarde dado financeiro e que todo trabalho aconteça em branch própria.

## ADDED Requirements

### Requirement: Dados pessoais nunca entram no controle de versão

O repositório SHALL ignorar `Planejamento_Financeiro.html`, arquivos `.env*`, exportações JSON de dados e qualquer artefato local sensível, de modo que `git status` nunca os liste como rastreáveis.

#### Scenario: Arquivo HTML antigo ignorado

- **WHEN** `git status` é executado na raiz do repositório com o HTML antigo presente
- **THEN** o HTML não aparece como arquivo não rastreado nem modificado
- **AND** `git check-ignore -v Planejamento_Financeiro.html` retorna uma regra do `.gitignore`

#### Scenario: Segredos ignorados

- **WHEN** um arquivo `.env` ou `.env.local` é criado na raiz
- **THEN** `git check-ignore` confirma que cada um é ignorado

### Requirement: Ferramentas de análise não leem dados pessoais

O grafo do graphify, o índice do context-mode e o Vault Obsidian SHALL excluir o HTML antigo, exportações JSON e arquivos `.env*`.

#### Scenario: Grafo sem o HTML antigo

- **WHEN** o grafo do graphify é gerado na raiz do projeto
- **THEN** nenhum nó do grafo referencia `Planejamento_Financeiro.html` nem arquivos `.env*`

#### Scenario: Vault sem dado pessoal

- **WHEN** uma nota do Vault `docs/brain/` é revisada
- **THEN** ela não contém segredo, e-mail, dado pessoal nem valor oriundo do HTML antigo

### Requirement: Nenhum dado financeiro em disco local

O disco local SHALL conter apenas configuração e a connection string cifradas por DPAPI, dentro de `%LOCALAPPDATA%\hub_invest\` com DACL restrita ao usuário atual.

#### Scenario: Diretório local contém só configuração

- **WHEN** o diretório local do app é inspecionado após uso
- **THEN** existe apenas configuração e segredo cifrado
- **AND** nenhum valor de transação, saldo ou descrição aparece em arquivo

#### Scenario: Segredo ilegível em claro

- **WHEN** o arquivo de configuração local é aberto como texto
- **THEN** a connection string não é legível em claro

### Requirement: Trabalho em branch própria

Nenhum commit SHALL ser feito diretamente na `main`, exceto o commit inicial vazio que cria o repositório.

#### Scenario: Branch de tarefa criada

- **WHEN** uma tarefa de backend começa
- **THEN** existe uma branch `backend/<id>-<assunto>` criada a partir da `main`
- **AND** o trabalho é commitado nela, não na `main`

### Requirement: Configuração de projeto validada pelo OpenSpec

O projeto SHALL manter as regras de trabalho nas instruções e no Vault, e uma mudança OpenSpec válida para a Fase 1.

#### Scenario: Validação do OpenSpec

- **WHEN** `openspec validate --all` é executado
- **THEN** a mudança `fase-1-mvp` passa sem erros
- **AND** `AGENTS.md` aponta o Vault e cita as cinco ferramentas e a regra de branches

#### Scenario: Vault encontrado pelo AGENTS.md

- **WHEN** um agente lê `AGENTS.md` no início da tarefa
- **THEN** encontra o caminho do Vault `docs/brain/` e a instrução de consultá-lo antes de começar
