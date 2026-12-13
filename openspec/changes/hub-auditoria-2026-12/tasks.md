# Tarefas — hub-auditoria-2026-12

Relatório de origem: `C:\dev\Projetos\_orquestrador\relatorios\hub_invest\auditoria-2026-12-13.md`.

## Corretivas (Bugs e Acessibilidade)
- [ ] **HAUD-01 (backend)** Retornar `balance` calculado em `ListarContas` (`GET /api/v1/accounts`, `internal/app/contas.go:94-135`).
  - *Critério de aceite:* `go test ./internal/app/... ./internal/httpapi/...` com teste provando que `GET /api/v1/accounts` devolve `balance` igual a `openingBalance + transações efetivadas`, e `/contas` exibe o saldo na tela.
- [x] **HAUD-02 (frontend)** Corrigir navegação mobile de 1 linha, acesso a `/privacidade` e auto-lock no celular, e remover `<Link><Button>` aninhados (`AppShell.tsx:173,233-269`, `DashboardPage.tsx:106-111`, `NotFoundPage.tsx:13-15`).
  - *Critério de aceite:* em viewport `375x844`, a barra inferior tem 1 linha (`<= 68 px`) com até 5 itens + menu `Mais` contendo `Privacidade` e `Bloqueio automático`; zero `a button` ou `button a` no DOM; Vitest + guarda passam.
- [ ] **HAUD-03 (frontend)** Tratar rotas sem backend pronto sem 501 em loop e remover jargão de roadmap (`TaxPage.tsx`, `SubscriptionsPage.tsx`, `ImportPage.tsx:64`, `RecurrencesPage.tsx:38`).
  - *Critério de aceite:* enquanto a rota responder `501` (ou enquanto não estiver habilitada), não dispara retries em loop nem expõe `"etapa F05/F09"`, mostrando aviso honesto `"Em breve"`/`"Recurso em implementação"` ou ocultando do menu até entrega do backend; Vitest passa.
- [x] **HAUD-04 (frontend)** Corrigir toasts cobrindo formulários, validações silenciosas em `/importar` e `/orcamento`, label do checkbox `Envelope`, e explicação na reserva de emergência (`/metas`).
  - *Critério de aceite:* toast não intercepta clique em botões inferiores em `1425x900`; clicar `Ver prévia` sem conta/arquivo e `Criar orçamento` sem categoria exibe erro acessível vinculado ao campo; `Envelope` tem `<label>` associado; `/metas` informa quando o mês atual ainda não compõe os meses fechados; Vitest passa.
- [x] **HAUD-05 (frontend)** Endurecer validação cliente e UX do `/login` e MFA (`LoginPage.tsx:61-79,224,330-358`).
  - *Feito (#2541):* formato de e-mail conferido em `handleLogin`/`handleForgot` com `aria-invalid` + foco e sem chamada de rede; botão `Copiar chave` do TOTP; aviso fiel sobre recuperação; aviso de acesso restrito sem cadastro; skip-link e botão de tema. `pnpm --dir web test` 347 verdes, `build` ok.
  - *Critério de aceite:* enviar e-mail malformado em `/login` bloqueia no cliente com erro e `aria-invalid="true"` sem disparar `POST /auth/v1/token`; tela `mfa_enroll` tem botão `Copiar chave` e não promete códigos de recuperação que não exibe; tela de login explica como solicitar acesso; Vitest passa.

## Melhorias, Design Anti-Slop e Ideias
- [ ] **HAUD-06 (frontend)** Polimento de `/transacoes`, `/contas` e `/cartoes`: ações diretas (`Editar`/`Apagar`) visíveis na linha sem depender de checkbox, data em `DD/MM/AAAA`, filtro de categorias por tipo no formulário, color picker/placeholder `#RRGGBB` em categorias e ordem consistente de botões `Cancelar | Salvar`.
  - *Critério de aceite:* usuário edita/exclui transação em 1 clique na linha sem marcar checkbox; ao selecionar `Despesa`, `Categoria` lista apenas categorias de despesa; datas na listagem aparecem em `DD/MM/AAAA`; testes Vitest cobrindo cada comportamento passam.
- [ ] **HAUD-07 (frontend)** Anti-slop e onboarding: modo discreto desligado por padrão no 1º acesso (`DiscreteModeContext.tsx`), CTA inicial em `/` para criar primeira conta (`DashboardPage.tsx`), remover texto `API online (dev)` permanente e corrigir `"Dezembro De 2026"` para `"Dezembro de 2026"`.
  - *Critério de aceite:* no primeiro acesso sem `localStorage` prévio, `R$ 0,00` aparece visível sem `R$ •••••`; estado vazio de `/` oferece ação principal para `/contas`; `Dezembro de 2026` sem `De` maiúsculo; Vitest passa.

## Empacotamento Fácil (`.exe` sem terminal)
- [ ] **HAUD-08 (backend)** Empacotamento fácil `hub_invest.exe` duplo clique (`cmd/hub_invest`, `scripts/empacotar-release.ps1`).
  - *Critério de aceite:* compilar `hub_invest.exe` com interface embutida sem abrir janela de terminal (`-H=windowsgui`); ao dar duplo clique: (1) se já configurado em `%LOCALAPPDATA%\hub_invest` (lendo DSN cifrada em DPAPI + config Supabase), sobe API local e abre o navegador padrão automaticamente em `http://127.0.0.1:3333`; (2) se ainda não configurado, abre tela web local de configuração inicial para salvar as chaves em DPAPI sem terminal; (3) se a porta já estiver ativa, apenas abre a URL no navegador; (4) fluxo principal abre e funciona com custo zero de certificado/infra nova (`empacotar-release.ps1` + smoke automatizado passam).

## Ação Externa (CEO — fora da fila de código)
- [ ] **HAUD-EXT-01 (CEO)** No painel do Supabase (`fiwlyenxwdwrnvbiklmz`), desligar cadastro público (`disable_signup = true` conforme `P3-cadastro-fechado.md`) e criar/confirmar um usuário de teste para auditoria autenticada real.
