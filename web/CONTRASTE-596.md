# Contraste das paletas (#596)

Critério: WCAG AA, texto normal >= 4,5:1; componente de interface e borda de controle >= 3:1. Medido sobre os tokens de `web/src/index.css` e sobre as classes que os componentes realmente usam (`web/src/components`, `web/src/features`).

## Pares usados (nenhuma cor alterada; só o hover do botão primário passou de opacity 90 para 95, retrabalho #1)

| Tema | Uso | Par | Razão |
|---|---|---|---|
| claro | Botão primário | `accent-fg` sobre `accent` | 5,47 |
| claro | Botão primário em hover (opacity 95) | `accent-fg` sobre `accent` | 4,96 (menor, sobre superfície) |
| claro | Botão destrutivo | `accent-fg` sobre `destructive` | 6,47 |
| claro | Texto secundário em superfície | `muted` sobre `surface-elevated` | 5,43 |
| claro | Ativo da navegação | `fg` sobre `accent-soft` | 15,84 |
| claro | Texto do card de saldo | `hero-fg` a 75% sobre `hero` | 7,23 |
| claro | Texto do card de saldo (80%) | `hero-fg` a 80% sobre `hero` | 7,96 |
| claro | Link/ícone ativo | `accent` sobre `surface` | 5,47 |
| escuro | Botão primário | `accent-fg` sobre `accent` | 5,82 |
| escuro | Botão primário em hover (opacity 95) | `accent-fg` sobre `accent` | 5,28 (menor, sobre superfície) |
| escuro | Botão destrutivo | `accent-fg` sobre `destructive` | 5,34 |
| escuro | Texto secundário em superfície | `muted` sobre `surface-elevated` | 6,18 |
| escuro | Ativo da navegação | `fg` sobre `accent-soft` | 8,87 |
| escuro | Texto do card de saldo | `hero-fg` a 75% sobre `hero` | 7,64 |
| escuro | Link/ícone ativo | `accent` sobre `surface` | 6,97 |

As bordas de controle (`border-control`) passam em 3:1 sobre `bg`, `surface` e `surface-elevated` nos dois temas.

## Pares de tokens não usados por nenhuma tela (não alterados)

| Tema | Par | Razão | Situação |
|---|---|---|---|
| escuro | `accent` sobre `accent-soft` | 3,83 | falha; nenhuma tela usa `text-accent` sobre `accent-soft` |
| claro | `muted` sobre `hero` | 1,89 | falha; nenhuma tela usa `text-muted` dentro de `bg-hero` (o card de saldo sobrescreve para `hero-fg`) |
| claro | `fg` sobre `accent` | 3,26 | falha; nenhuma tela usa `text-fg` sobre `bg-accent` |

Corrigir o escuro `accent`/`accent-soft` mexe na cor de marca do tema escuro, então foi deixado para decisão do CEO. Os dois pares de `hero` ficam como regra de uso: texto dentro de `bg-hero` deve usar `text-hero-fg`.

## Alterações

Nenhuma cor de token foi alterada. Este arquivo registra a medição.
