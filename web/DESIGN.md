# DESIGN.md — hub_invest (Identidade Visual e Diretrizes)

## 1. Direção Estética: "Precision Ledger"

O `hub_invest` é um livro-razão pessoal de alta precisão. A interface prioriza legibilidade numérica, calma visual e hierarquia clara entre saldos, limites e ações do mês.

- **Referências de densidade e clareza:** Stripe Dashboard (alinhamento tabular e hierarquia de cartões), Linear (navegação enxuta e atalhos de teclado), Wise (clareza em valores monetários e estados de transação).
- **Proibições estéticas (Anti-Slop):**
  - Proibido usar gradientes roxos/índigo genéricos, *glassmorphism* decorativo ou sombras coloridas.
  - Proibido usar fontes externas (Google Fonts, CDNs) — usar exclusivamente a pilha nativa do sistema com `tabular-nums` para números.
  - Proibido usar valores hexadecimais (`#...`) ou `rgb()` soltos em componentes JSX; toda cor vem de tokens semânticos CSS.
  - Proibido encher a tela com *badges* decorativas ou grids simétricos de 3 cards idênticos sem propósito.

## 2. Tokens Semânticos

| Token | Papel | Claro (`:root`) | Escuro (`.dark`) |
|---|---|---|---|
| `--bg` | Fundo da página | `#F6F5F0` (papel quente) | `#0E1113` (ardósia profunda) |
| `--surface` | Cards e painéis | `#FFFFFF` | `#161A1D` |
| `--surface-elevated` | Hover, cabeçalhos e barras | `#EFECE4` | `#1E2428` |
| `--fg` | Texto principal | `#14171A` | `#F1F3F5` |
| `--muted` | Texto secundário / rótulos | `#57606A` | `#94A3B8` |
| `--border` | Divisores e bordas sutis | `#DDD9CE` | `#272E35` |
| `--accent` | Ação primária / positivo | `#0F766E` (verde-petróleo) | `#14B8A6` |
| `--accent-fg` | Texto sobre `--accent` | `#FFFFFF` | `#062420` |
| `--warning` | Alerta (70% / atenção) | `#B45309` | `#F59E0B` |
| `--destructive` | Erro / 90% / exclusão | `#B91C1C` | `#F87171` |

## 3. Tipografia, Espaçamento e Movimento

- **Fontes:** `system-ui, -apple-system, "Segoe UI", sans-serif` (UI) e `ui-monospace, "Cascadia Mono", Consolas, monospace` (códigos/valores quando necessário).
- **Números financeiros:** Sempre `font-variant-numeric: tabular-nums` e alinhamento consistente para facilitar leitura vertical.
- **Escala de espaçamento:** Múltiplos de `4px` (`0.25rem`). Áreas de toque mínimas de `44px` (`min-h-11`) em mobile.
- **Responsividade:** *Mobile-first* a partir de `360px` (navegação inferior/menu recolhível) até `1280px+` (sidebar fixa lateral), sem rolagem horizontal.
- **Acessibilidade:** Contraste mínimo WCAG AA, `:focus-visible` nítido com `--accent`, *skip link*, HTML semântico e respeito a `@media (prefers-reduced-motion: reduce)`.
