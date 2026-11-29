# Como sincronizar este Vault

## Quando atualizar

Na **mesma branch** da mudança, antes do commit, quando ela:

- muda arquitetura ou decisão;
- muda regra de segurança;
- cria, conclui ou bloqueia tarefa;
- muda status de fase ou portão.

## O que atualizar

| Se mudou | Atualize |
|---|---|
| decisão, nova ou revista | nota em `decisoes/` + linha em `decisoes/_indice.md` |
| tarefa criada/concluída/bloqueada | `tarefas.md` e `status-fases.md` |
| segurança, portão, condição | `seguranca.md` |
| arquitetura, peça nova, segredo novo | `02-arquitetura-v3.md` |
| nada disso, só detalhe de spec | **não** mexa no Vault; edite `openspec/` |

## Como

1. Abra o Vault no Obsidian com `docs/brain/` como pasta raiz.
2. Escreva Markdown puro; links internos são `[[nome-da-nota]]` (sem `.md`).
3. Rode `openspec validate --all` antes do commit.
4. Atualize o grafo: `graphify update .`
5. Commit na branch da tarefa.

## Proibido

- Plugin de comunidade, Obsidian Sync ou Publish.
- Copiar spec para dentro do Vault: resuma e aponte.
- Segredo, e-mail, dado pessoal ou valor do HTML antigo em qualquer nota.
- Versionar `docs/brain/.obsidian/workspace*`, cache ou plugins.

## Estado padrão do Obsidian no Git

O `.gitignore` cobre `docs/brain/.obsidian/workspace*` e caches. Configuração que vale compartilhar (ex.: `app.json` sem dados de sessão) pode ser versionada; na dúvida, não versione.
