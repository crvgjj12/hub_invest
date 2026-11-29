# Design: Fase 1 (MVP) do hub_invest

## Contexto

Substituir o HTML de controle financeiro por um app local. Dados financeiros pessoais: nada sai da máquina, e nenhuma ferramenta de IA lê o arquivo antigo.

## Decisões

- **Local e sem nuvem.** API escuta apenas em `127.0.0.1`; sem remoto Git; sem telemetria.
- **Banco** em SQLite com cifra (`better-sqlite3-multiple-ciphers`, compatível com SQLCipher), arquivo em `%LOCALAPPDATA%\hub_invest\`, fora do repositório.
- **Chave** aleatória, protegida pela senha (Argon2id) e por DPAPI; nunca em arquivo do repositório.
- **Dinheiro** só em centavos inteiros (INTEGER). Nenhum float em valor monetário.
- **Sessão** local: cookie `HttpOnly` + `SameSite=Strict`, validação de `Host`/`Origin`, limite de tentativas, auto-lock por inatividade.
- **Privacidade de ferramentas.** `.gitignore`, `.graphifyignore` e exclusões do context-mode cobrem HTML antigo, bancos, exportações e `.env*`.

## Pendências que travam o código

- Stack do backend em revisão: o usuário pediu **Go + TypeScript**; o plano do CTO/Tech Lead precisa ser atualizado antes de B01.
- S0 (Cibersegurança) precisa aprovar D5–D7 e o desenho de sessão antes de B02.
- D7 precisa do aceite do usuário (sem recuperação de senha).

## Riscos

- Ler o HTML antigo em qualquer ferramenta de IA expõe dados pessoais irreversivelmente. A mitigação é por exclusão de arquivo, conferida pela Cibersegurança.
- Chave perdida = banco perdido. A interface avisa; não há segundo caminho por decisão.
