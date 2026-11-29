# Autenticação e segredos locais

Duas responsabilidades: decidir **de quem** é a requisição, e guardar a
credencial do banco sem que ninguém a leia.

## Validação do token

Toda rota `/api/v1` exige `Authorization: Bearer <JWT>`.

| Regra | Por quê |
|---|---|
| Só algoritmo assimétrico | `none` e `HS256` seriam porta de entrada para token forjado |
| `iss` e `aud` conferidos | Token de outro projeto não vale aqui |
| `exp` obrigatório | Token sem validade é token eterno |
| `aal2` exigido | MFA no painel sem exigir na API não protege |
| `sub` é o `user_id` | Corpo e URL nunca definem o sujeito |
| Sem verificador → 401 | Falta de configuração não pode virar porta aberta |

### Chaves (JWKS)

- Cache em memória, 10 minutos.
- `kid` desconhecido dispara recarga — rotação funciona sem reiniciar.
- Cooldown de 30s na recarga por `kid` desconhecido: `kid` aleatório não
  martela o provedor.
- Provedor fora do ar **não** derruba token de chave já em cache.

### Configuração

| Variável | Uso |
|---|---|
| `SUPABASE_URL` | base do projeto; sem ela, toda rota de dados responde 401 |
| `SUPABASE_AUDIENCE` | padrão `authenticated` |
| `SUPABASE_EXIGIR_MFA` | padrão `true` (P4); `false` desliga a exigência de `aal2` |

Emissor e JWKS derivam de `SUPABASE_URL`: `.../auth/v1` e
`.../auth/v1/.well-known/jwks.json`.

## Borda

| Defesa | Comportamento |
|---|---|
| Rate limit | 10 falhas por minuto por IP → 429; login válido zera |
| Host/Origin | só `127.0.0.1` e `localhost`; o resto é 403 |
| CORS | nenhum cabeçalho aberto |
| Cabeçalhos | `nosniff`, `DENY`, `no-referrer`, CSP restritiva |
| HSTS | só quando o servidor roda em HTTPS |
| Payload | 1 MiB, campo desconhecido recusado |
| `Idempotency-Key` | ausente ou curta → 400 citando o campo |
| Reautenticação | `DELETE /privacy/account` exige login dentro de 5 min |

**Ordem dos middlewares:** cabeçalhos → Host/Origin → auth → idempotência.
Auth antes da idempotência de propósito: sem token, a resposta é 401; quem não
se autenticou não deve receber 400 de contrato.

## Cofre local

A connection string do `hub_app` fica em
`%LOCALAPPDATA%\hub_invest\hub_app.dat`, cifrada por DPAPI.

- **DPAPI** com entropia do app: outro programa do mesmo usuário não decifra
  só com DPAPI.
- **DACL** do diretório e do arquivo: uma ACE efetiva, do SID do usuário atual,
  herança desligada.
- **Nunca** por argumento de linha de comando, variável de ambiente em
  produção ou arquivo em claro.

```bash
task config   # ou: hubctl config
```

Pede a DSN sem eco e grava cifrada.

**Detalhe da DACL:** uma ACE de diretório com `OI|CI` aparece duas vezes na
lista — uma para o próprio diretório e outra marcada `INHERIT_ONLY`, que só
vale para os filhos. O teste conta **ACEs efetivas** e ignora a de herança;
contar as duas faria o teste falhar sem haver vazamento.

## Migração

`hubctl migrate` e `status` usam o **mesmo** `parseConfig` da API:

1. DSN é validada; `sslmode` diferente de `verify-full` é recusado.
2. CA vai para arquivo temporário com permissão restrita.
3. DSN é reescrita para `verify-full` e `sslrootcert`.
4. A sessão é conferida em `pg_stat_ssl` **antes** de aplicar migration.

Antes, `sql.Open` aceitava a DSN crua e aplicava migration sem TLS. Ver
`banco-de-dados.md` para o uso.

## O que este item NÃO cobre

- Login real, MFA real e reset de senha: dependem do projeto Supabase (B-REAL).
- Função de exclusão de conta: depende do ADR SEG-1.
- Handlers de dados: B05 em diante.
