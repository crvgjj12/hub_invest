# Design: B08 — Endurecimento do Supabase

## Contexto

B02 cifra a connection string com DPAPI e grava o blob com DACL restrita (`internal/secure`). O b02 testa que o arquivo não contém o segredo em claro. Falta testar que o segredo não sai pelos canais de runtime: log, erro, health e saída do processo. Esse teste é o item 1.1 do rascunho do CTO.

## Decisões

- **Sentinela, não a senha real.** O teste usa uma DSN com senha `SENTINELA-b08-<uuid fixo>`, fictícia e rastreável. Nenhum projeto real usa esse valor, então um achado nunca é vazamento de produção, e a busca no texto é exata.
- **Forçar os caminhos de erro.** O teste provoca: host inexistente, senha errada, banco inexistente, `sslmode` inválido, panic recuperado no middleware e falha ao escrever log. Em cada caminho, captura os quatro canais e procura a sentinela.
- **Canais verificados:**
  1. `slog` e `WithRequestLog` (`internal/httpapi/requestlog.go`), com handler que grava em memória;
  2. corpo e cabeçalhos de toda resposta HTTP de erro;
  3. corpo de `GET /api/health`;
  4. stdout e stderr de `hubctl` (`hubctl config`, `hubctl migrate`, `hubctl status` e `hubctl check`), capturados por subprocesso;
  5. arquivos de configuração gerados pelo `hubctl`.
- **Procurar também fragmentos.** Além da sentinela inteira, o teste procura `password=`, o host e o usuário da sentinela, porque `sanitizeText` (`internal/store/db.go:53`) pode mascarar a senha e deixar o resto.
- **Sem sanitização como substituto.** Mascarar depois de vazar não conta. A regra é: a connection string não entra na mensagem de erro para começar.

## Trade-off

Capturar stdout e stderr do `hubctl` exige rodar o binário em subprocesso, o que torna o teste mais lento. Vale o custo: é o único canal que o teste de unidade não cobre.

## Riscos

- Um teste que só valida `sanitizeText` daria verde com vazamento real. Por isso cada caminho de erro é provocado de verdade, não simulado.
- Sentinela com caracteres especiais pode escapar de forma diferente em URL e em texto. O teste procura as duas formas.
