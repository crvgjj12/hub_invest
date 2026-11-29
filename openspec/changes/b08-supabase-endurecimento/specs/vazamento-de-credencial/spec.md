# Spec Delta

## Purpose

Garante que a connection string do `hub_app` nunca aparece em nenhuma saída do sistema, nem em caminho de erro, nem em log, nem em resposta HTTP.

## ADDED Requirements

### Requirement: A connection string não aparece em logs

O sistema SHALL NOT gravar a connection string, nem a senha nem o host nela contidos, em `slog` ou em `WithRequestLog`, mesmo quando a conexão falha.

#### Scenario: Erro de conexão com senha errada

- **WHEN** a conexão falha por senha errada, com a sentinela como senha
- **THEN** a sentinela não aparece em nenhuma linha de `slog` nem de `WithRequestLog`

#### Scenario: Falha de escrita no log

- **WHEN** a escrita do log falha durante um erro de conexão
- **THEN** a sentinela não aparece no stderr do processo

### Requirement: A connection string não aparece em respostas de erro

Toda resposta HTTP de erro SHALL NOT conter a connection string, nem em corpo nem em cabeçalho.

#### Scenario: Banco inexistente

- **WHEN** uma rota falha porque o banco não existe
- **THEN** o corpo e os cabeçalhos da resposta não contêm a sentinela

#### Scenario: Panic recuperado

- **WHEN** um panic ocorre no middleware com a conexão ativa
- **THEN** a resposta 500 não contém a sentinela

### Requirement: A connection string não aparece em `GET /api/health`

O corpo de `GET /api/health` SHALL NOT conter a connection string, mesmo quando o banco está inacessível.

#### Scenario: Banco inacessível

- **WHEN** `GET /api/health` é chamado com o host inexistente
- **THEN** o corpo não contém a sentinela nem o host

### Requirement: A connection string não aparece na saída do hubctl

Stdout e stderr de `hubctl` SHALL NOT conter a connection string, em nenhum subcomando.

#### Scenario: Configuração exibida

- **WHEN** `hubctl config` roda
- **THEN** a saída não contém a sentinela nem `password=`

#### Scenario: Migração com erro

- **WHEN** `hubctl migrate` falha com a sentinela na variável de ambiente
- **THEN** stdout e stderr não contêm a sentinela

### Requirement: Arquivos gerados não contêm a connection string em claro

Arquivos de configuração gerados pelo sistema SHALL NOT conter a connection string em claro.

#### Scenario: Arquivo gerado

- **WHEN** a configuração é gravada
- **THEN** nenhum arquivo gerado contém a sentinela nem `password=`

### Requirement: O teste falha se qualquer canal vazar

O teste de vazamento SHALL falhar se a sentinela aparecer em qualquer canal listado, inclusive em forma URL-encoded.

#### Scenario: Vazamento real

- **WHEN** um canal contém a sentinela
- **THEN** o teste falha, sem modo de aviso

### Requirement: Supabase exige confirmação de e-mail e limite de tentativas

Quando o projeto Supabase existir, o login SHALL exigir e-mail confirmado e SHALL aplicar limite de tentativas de cadastro e login.

#### Scenario: E-mail não confirmado

- **WHEN** um usuário sem e-mail confirmado tenta entrar
- **THEN** a resposta é 401

### Requirement: O PostgREST não expõe o schema app

O PostgREST SHALL NOT listar o schema `app` como exposto.

#### Scenario: Schemas expostos

- **WHEN** `GET /rest/v1/` é chamado com a anon key
- **THEN** `app` não aparece na lista de schemas
