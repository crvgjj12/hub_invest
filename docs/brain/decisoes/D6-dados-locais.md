# D6 — O que fica no disco local

**Status:** aceita · **Vale antes de:** B02

## Contexto

Com o banco na nuvem, o disco local passa a guardar só o necessário para o app abrir.

## Decisão

`%LOCALAPPDATA%\hub_invest\` guarda **apenas** config e segredos cifrados por DPAPI, com DACL restrita ao usuário atual e herança desligada. **Nenhum dado financeiro em disco.**

## Consequências

- Sem cache de transações, sem export local automático, sem log com valores.
- Diretório não pode estar em pasta sincronizada (OneDrive/Drive).
- Teste Go lê a DACL e falha com qualquer outra ACE ou herança.
