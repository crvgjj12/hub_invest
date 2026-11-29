# Spec Delta

## Purpose

Garante que cada usuário só enxerga e altera os próprios dados no Postgres, que as migrations são repetíveis e seguras, e que a conexão recusa qualquer coisa diferente de TLS verificado.

## ADDED Requirements

### Requirement: Toda tabela tem RLS ligado e forçado

Toda tabela do schema `app` SHALL ter `ROW LEVEL SECURITY` habilitado **e** `FORCE ROW LEVEL SECURITY`, e SHALL ter política de select, insert e update por `user_id`.

#### Scenario: Tabela sem RLS

- **WHEN** uma tabela de `app` existe sem RLS habilitado
- **THEN** o teste de esquema falha apontando a tabela

#### Scenario: Tabela sem FORCE

- **WHEN** uma tabela tem RLS mas não tem `FORCE`
- **THEN** o teste de esquema falha, porque o dono da tabela passaria por cima da política

### Requirement: Usuário não lê dado de outro usuário

Com `app.user_id` definido para um usuário, o banco SHALL devolver apenas linhas daquele usuário.

#### Scenario: Leitura cruzada

- **WHEN** existem contas de A e de B e a sessão é de A
- **THEN** a consulta devolve só a conta de A
- **AND** filtrar pelo nome da conta de B devolve zero linhas

#### Scenario: Alteração cruzada

- **WHEN** a sessão é de A e o `UPDATE` mira a conta de B
- **THEN** nenhuma linha é alterada
- **AND** o registro de B permanece com o valor original

### Requirement: Sem usuário definido, nada é acessível

Sem `app.user_id` na transação, o banco SHALL NOT devolver nem aceitar linha alguma.

#### Scenario: Consulta sem sujeito

- **WHEN** uma consulta roda sem `app.user_id`
- **THEN** o resultado tem zero linhas, mesmo com dados no banco

### Requirement: O sujeito não vaza entre requisições

O `app.user_id` SHALL valer apenas para a transação corrente e SHALL NOT sobreviver na próxima requisição que reutilizar a mesma conexão do pool.

#### Scenario: Conexão reutilizada

- **WHEN** uma requisição define o usuário A, e a seguinte usa a mesma conexão sem definir usuário
- **THEN** a segunda requisição vê zero linhas

### Requirement: Chave estrangeira composta impede referência cruzada

Toda referência entre tabelas SHALL usar FK composta com `user_id`, de modo que a linha referenciada seja do mesmo usuário.

#### Scenario: Transação de A com conta de B

- **WHEN** a sessão é de A e o insert informa `user_id` de A com `account_id` de B
- **THEN** o banco recusa por violação de chave estrangeira

### Requirement: Papéis têm o mínimo de privilégio

`hub_app` SHALL ter apenas `SELECT`, `INSERT` e `UPDATE` nas tabelas de `app`, sem `DELETE`, sem DDL, sem `SUPERUSER` e sem `BYPASSRLS`. `anon` e `authenticated` SHALL NOT ter acesso ao schema `app`.

#### Scenario: Papel do app tenta DDL

- **WHEN** `hub_app` tenta criar tabela ou apagar linha
- **THEN** o banco recusa por falta de privilégio

#### Scenario: Papel anônimo tenta ler

- **WHEN** `anon` ou `authenticated` tenta acessar o schema `app`
- **THEN** o acesso é negado, porque não há `USAGE` nem privilégio de tabela

### Requirement: Migrations sobem em banco vazio e são repetíveis

As migrations SHALL aplicar em banco vazio e, executadas de novo, SHALL NOT alterar o esquema.

#### Scenario: Primeira aplicação

- **WHEN** as migrations rodam em banco vazio
- **THEN** as tabelas de `app` existem e nenhuma migration fica pendente

#### Scenario: Reaplicação

- **WHEN** as migrations rodam novamente
- **THEN** o esquema é idêntico ao anterior e nada é recriado

### Requirement: A conexão exige TLS verificado

Toda conexão com o banco SHALL usar `sslmode=verify-full` com a CA do servidor. Conexão sem TLS, com CA ausente, CA errada ou CA malformada SHALL ser recusada antes de qualquer consulta.

#### Scenario: CA correta

- **WHEN** a conexão usa a CA do servidor
- **THEN** a conexão é aceita

#### Scenario: Sem CA

- **WHEN** a configuração não traz CA
- **THEN** a conexão é recusada com erro de CA ausente

#### Scenario: CA de outro servidor

- **WHEN** a CA é válida em formato mas não é a do servidor
- **THEN** a conexão é recusada

#### Scenario: CA malformada

- **WHEN** a CA não é um certificado
- **THEN** a conexão é recusada com erro de CA inválida

#### Scenario: sslmode desativado

- **WHEN** a connection string pede `sslmode=disable`
- **THEN** a conexão é recusada com erro de TLS obrigatório

### Requirement: Erro de conexão não vaza segredo

Mensagem de erro de conexão SHALL NOT conter senha, usuário, host, porta nem nome do banco.

#### Scenario: Falha de conexão

- **WHEN** a conexão falha por endereço inexistente
- **THEN** a mensagem de erro não contém a senha, o usuário, o host nem a porta da connection string

### Requirement: Nenhuma senha de papel vai para o repositório

O SQL de criação de papéis SHALL NOT definir senha, e nenhum arquivo versionado SHALL conter connection string com credenciais.

#### Scenario: Migration de papéis

- **WHEN** a migration de base cria os papéis
- **THEN** nenhum deles recebe senha no banco

#### Scenario: Varredura do repositório

- **WHEN** o teste procura DSN com credenciais e `password=` em arquivos versionados
- **THEN** não encontra nada fora de arquivos de teste

### Requirement: A credencial de migração não fica guardada

`hubctl migrate` SHALL obter a credencial do migrator de variável de ambiente ou de digitação sem eco, nunca de argumento de linha de comando.

#### Scenario: Sem origem de credencial

- **WHEN** `hubctl migrate` roda sem `--dsn-env` e sem terminal
- **THEN** o comando falha com erro claro, em vez de travar esperando entrada

#### Scenario: Credencial por ambiente

- **WHEN** `hubctl migrate --dsn-env HUB_MIGRATOR_DSN` roda com a variável preenchida
- **THEN** as migrations pendentes são aplicadas

#### Scenario: Segunda execução

- **WHEN** `hubctl migrate` roda de novo
- **THEN** informa que não há migration pendente
