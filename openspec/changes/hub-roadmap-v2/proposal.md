# Proposta: hub-roadmap-v2 — do esqueleto ao controle financeiro completo

## Por quê
O hub_invest tem base forte (JWT/JWKS com `aal2`, RLS forçada, DPAPI, contrato OpenAPI, 153 testes Go e 78 de web), mas 22 das 39 operações são 501 e 4 telas são placeholder. O usuário ainda usa a planilha HTML. Este roadmap ordena as frentes (ADR-001) e fecha os riscos de segurança (ADR-002).

## Fases
- Fase 0 — Estabilizar (fila atual): #32/#33 (D23), #36/#37, #135, #136/#148, #138/#149, #139, #140; escolha da linha B07 (#34).
- Fase 1 — Recorrências e cartões: B07 (#35), B08 cartões/faturas (API + tela), testes de store com Docker, gate.
- Fase 2 — Visão geral: B10 dashboard (API + tela), B09 parcelamentos.
- Fase 3 — Privacidade e banco real: LGPD export/delete (#137 + auth.users), `b08-supabase-endurecimento` (#101), validação no Supabase real.
- Fase 4 — Sair da planilha: importação do legado B11–B13 com prévia e desfazer.
- Fase 5 — Acessível e bonito: `d79-login-h1`, `a11y-task29`, estados vazio/erro/carregando em todas as telas, modo discreto completo.
- Fase 6 — Operação: backup/restore local, release empacotada, `docs/STATE.md` vivo, poda de branches.

## Sucesso
0 operações 501 no fim da Fase 4; usuário migra da planilha para o app.
