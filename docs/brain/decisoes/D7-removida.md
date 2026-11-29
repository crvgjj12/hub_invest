# D7 — Removida

**Status:** removida na v3 · **Vale antes de:** — (não se aplica)

## O que era

Na v2, o banco SQLite local era cifrado por uma senha própria do app, e **esquecer a senha significava perder o banco**. A tela avisava e o usuário precisava aceitar o risco.

## Por que saiu

Na v3 o banco é gerenciado pelo Supabase e o acesso é feito pelo Supabase Auth. Não existe mais chave local derivada de senha: a recuperação de senha volta a funcionar pelo fluxo do Supabase.

## O que substitui

- Autenticação: Supabase Auth (ver [[D5-supabase]]).
- Segredo local: connection string cifrada por DPAPI (ver [[D6-dados-locais]]).

**Ação:** requisitos, textos de interface e tarefas que ainda falem em "senha própria do banco" ou "sem recuperação de senha" estão desatualizados e devem ser corrigidos.
