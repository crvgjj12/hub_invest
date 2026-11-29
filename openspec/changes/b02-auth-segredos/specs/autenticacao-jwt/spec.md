# Spec Delta

## Purpose

Garante que toda requisição de dados tenha um sujeito confiável, validado criptograficamente e com MFA, e que a credencial do banco viva cifrada no PC sem nunca aparecer em claro — nem em log, nem em disco, nem em linha de comando.

## ADDED Requirements

### Requirement: Toda rota de dados exige token válido

Toda rota `/api/v1` SHALL exigir JWT válido no cabeçalho `Authorization: Bearer`. Ausência, invalidade ou expiração SHALL resultar em 401.

#### Scenario: Sem token

- **WHEN** uma rota `/api/v1` é chamada sem `Authorization`
- **THEN** a resposta é 401

#### Scenario: Token expirado

- **WHEN** o token tem `exp` no passado
- **THEN** a resposta é 401

#### Scenario: Token adulterado

- **WHEN** o payload do token é trocado mantendo a assinatura original
- **THEN** a resposta é 401

### Requirement: Token em query string é ignorado

O token SHALL ser lido apenas do cabeçalho. Token em query string SHALL NOT autenticar.

#### Scenario: Token na URL

- **WHEN** a requisição traz `?access_token=...` em vez do cabeçalho
- **THEN** a resposta é 401

### Requirement: Só algoritmo assimétrico é aceito

O sistema SHALL aceitar apenas RS256, ES256 e variantes assimétricas. `none` e `HS256` SHALL ser recusados.

#### Scenario: Token alg none

- **WHEN** o token declara `alg: none`
- **THEN** a validação falha com algoritmo não permitido

#### Scenario: Token HS256

- **WHEN** o token é assinado com HMAC
- **THEN** a validação falha com algoritmo não permitido

### Requirement: Emissor e audiência são conferidos

O token SHALL ter `iss` igual ao projeto configurado e `aud` igual ao esperado.

#### Scenario: Token de outro projeto

- **WHEN** o `iss` é de outro projeto
- **THEN** a resposta é 401

#### Scenario: Audiência errada

- **WHEN** o `aud` não é o esperado
- **THEN** a resposta é 401

### Requirement: MFA é exigido

O token SHALL ter `aal: "aal2"`. Token `aal1` ausente de segundo fator SHALL ser recusado.

#### Scenario: Senha sem MFA

- **WHEN** o token tem `aal: "aal1"`
- **THEN** a resposta é 401

#### Scenario: Token sem claim de nível

- **WHEN** o token não declara `aal`
- **THEN** a resposta é 401

### Requirement: O sujeito vem só do token

O `user_id` da requisição SHALL ser o `sub` do token validado. Corpo e URL SHALL NOT influenciar o sujeito.

#### Scenario: Corpo tenta outro usuário

- **WHEN** o token é de A e o corpo traz `userId` de B
- **THEN** o sujeito da requisição continua sendo A

#### Scenario: Query tenta outro usuário

- **WHEN** o token é de A e a URL traz `?userId=B`
- **THEN** o sujeito da requisição continua sendo A

### Requirement: Sem verificador configurado, nada é acessível

Se a verificação não estiver configurada, toda rota `/api/v1` SHALL responder 401.

#### Scenario: Configuração ausente

- **WHEN** o servidor sobe sem `SUPABASE_URL`
- **THEN** toda rota de dados responde 401, mesmo com token

### Requirement: Troca de chave não derruba a API

Um `kid` desconhecido SHALL disparar recarga do JWKS, com limite de frequência para não martelar o provedor.

#### Scenario: Chave rotacionada

- **WHEN** o provedor publica uma chave nova e chega um token assinado por ela
- **THEN** o JWKS é recarregado e o token é aceito, sem reiniciar a API

#### Scenario: Provedor fora do ar

- **WHEN** o JWKS está indisponível e a chave já estava em cache
- **THEN** o token que já era válido continua sendo aceito

#### Scenario: Abuso de kid desconhecido

- **WHEN** chegam vários tokens com `kid` aleatório em sequência
- **THEN** a recarga não acontece a cada requisição

### Requirement: O segredo local é cifrado e ilegível em claro

A connection string do app SHALL ser gravada cifrada por DPAPI. O arquivo SHALL NOT conter o segredo legível.

#### Scenario: Cofre em disco

- **WHEN** o arquivo do cofre é aberto como texto
- **THEN** não é possível ler a senha, o usuário, o host nem a DSN

#### Scenario: Leitura

- **WHEN** o app carrega o segredo
- **THEN** o valor decifrado é idêntico ao gravado

### Requirement: O diretório do cofre é só do usuário

O diretório de dados SHALL ter uma ACE efetiva única, do SID do usuário atual, com herança desligada.

#### Scenario: DACL do diretório

- **WHEN** a DACL do diretório é lida
- **THEN** existe exatamente uma ACE efetiva, do usuário atual
- **AND** a DACL está protegida (sem herança do pai)

#### Scenario: DACL do arquivo

- **WHEN** a DACL do arquivo do cofre é lida
- **THEN** existe exatamente uma ACE efetiva, do usuário atual

### Requirement: O segredo não vai por linha de comando

A DSN SHALL NOT ser aceita como argumento de linha de comando nem ser exigida por variável de ambiente em produção.

#### Scenario: Sem origem de credencial

- **WHEN** `hubctl config` roda sem terminal interativo
- **THEN** falha com erro claro, em vez de travar

#### Scenario: Migração sem DSN

- **WHEN** `hubctl migrate` roda sem `--dsn-env` e sem terminal
- **THEN** falha com erro claro

### Requirement: Migração também exige TLS verificado

`hubctl migrate` e `hubctl status` SHALL usar a mesma validação de TLS da API: `verify-full` com a CA, recusando DSN fraca.

#### Scenario: Migração sem CA

- **WHEN** `hubctl migrate` roda sem `--ca-file` e sem `HUB_DB_CA_FILE`
- **THEN** falha citando a CA

#### Scenario: DSN com sslmode fraco

- **WHEN** a DSN de migração pede `sslmode=disable`
- **THEN** a operação é recusada antes de abrir conexão

#### Scenario: Sessão de migração sem TLS

- **WHEN** a conexão do migrator não está em TLS
- **THEN** a operação é recusada

### Requirement: Tentativa de autenticação falha é limitada

Falhas de autenticação SHALL ser contadas por IP, com bloqueio após o limite dentro da janela.

#### Scenario: Excesso de tentativas

- **WHEN** o mesmo IP acumula falhas até o limite
- **THEN** a próxima tentativa responde 429

#### Scenario: Login legítimo

- **WHEN** um token válido é apresentado
- **THEN** a contagem daquele IP é zerada

### Requirement: A borda responde com os cabeçalhos de segurança

Toda resposta SHALL trazer `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` e `Content-Security-Policy`. HSTS SHALL NOT ser enviado sobre HTTP local.

#### Scenario: Cabeçalhos presentes

- **WHEN** qualquer rota é chamada
- **THEN** os cabeçalhos de segurança estão na resposta

#### Scenario: HSTS em HTTP

- **WHEN** o servidor roda em `127.0.0.1` sem TLS
- **THEN** não envia `Strict-Transport-Security`

### Requirement: Origin estranha é recusada

Requisição com `Origin` fora de `127.0.0.1` ou `localhost` SHALL receber 403, sem CORS aberto.

#### Scenario: Origem externa

- **WHEN** a requisição traz `Origin: https://outro.site`
- **THEN** a resposta é 403
- **AND** não há `Access-Control-Allow-Origin: *`

### Requirement: Operação repetível exige chave de idempotência

Rota marcada como repetível SHALL responder 400 quando `Idempotency-Key` falta ou está fora do tamanho permitido.

#### Scenario: Chave ausente

- **WHEN** a importação é chamada sem `Idempotency-Key`
- **THEN** a resposta é 400 citando o campo

#### Scenario: Chave curta

- **WHEN** a chave tem menos de 16 caracteres
- **THEN** a resposta é 400

#### Scenario: Sem token e sem chave

- **WHEN** a rota é chamada sem token e sem chave
- **THEN** a resposta é 401, porque autenticação vem antes da checagem de contrato

### Requirement: Operação destrutiva exige reautenticação recente

`DELETE /api/v1/privacy/account` SHALL exigir login recente dentro da janela configurada.

#### Scenario: Login antigo

- **WHEN** o token foi emitido há mais tempo que a janela
- **THEN** a resposta é 401 com código `reauth_necessaria`

#### Scenario: Login recente

- **WHEN** o token foi emitido dentro da janela
- **THEN** a operação prossegue

### Requirement: O middleware tem teste anti-bypass

SHALL existir teste que falhe se o middleware de autenticação deixar de bloquear requisição sem token.

#### Scenario: Middleware substituído por um que libera

- **WHEN** o handler interno é chamado sem token
- **THEN** o teste falha, apontando bypass

#### Scenario: Rota pública continua pública

- **WHEN** uma rota de serviço como `/api/health` é chamada sem token
- **THEN** ela responde normalmente

### Requirement: Corpo é limitado e estrito

O corpo SHALL ter limite de tamanho e SHALL recusar campo desconhecido.

#### Scenario: Campo desconhecido

- **WHEN** o corpo traz um campo que não existe no contrato
- **THEN** a decodificação falha

#### Scenario: Corpo acima do limite

- **WHEN** o corpo excede o limite configurado
- **THEN** a requisição é recusada
