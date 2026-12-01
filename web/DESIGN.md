# DESIGN.md — hub_invest (Identidade Visual e Diretrizes)

## 1. Direção Estética: "Digital Bank & Wealth Ledger"

Inspirado em **Kinvo**, antiga **RealValor** e **apps de bancos digitais** (referências visuais locais em `inspiracao/`, não versionadas): estética limpa, moderna, com contraste claro entre fundo neutro e cards, alta legibilidade para números financeiros, cartões, faturas, fluxo de caixa e patrimônio.

- **Pilares:**
  - **Hierarquia numérica clara:** valores principais em destaque (`tabular-nums`, peso semibold, tracking ajustado), rótulos curtos acima e contexto discreto abaixo.
  - **Card Hero de Saldo / Cartão:** superfície escura esmeralda-carbono (`--hero`) destacando o saldo disponível com acesso rápido ao modo discreto, contrastando com cards limpos (`--surface`) de receitas e despesas.
  - **Proibições estéticas (Anti-Slop):**
    - Proibido usar gradientes roxos/índigo genéricos ou *glassmorphism* decorativo.
    - Proibido usar fontes externas (Google Fonts, CDNs) — usar exclusivamente a pilha nativa do sistema com `tabular-nums`.
    - Proibido usar valores hexadecimais (`#...`) ou `rgb()` soltos em componentes JSX; toda cor vem de tokens semânticos CSS.

## 2. Tokens Semânticos

| Token | Papel | Claro (`:root`) | Escuro (`.dark`) |
|---|---|---|---|
| `--bg` | Fundo da página | `#F4F5F7` | `#0B0E11` |
| `--surface` | Cards e painéis | `#FFFFFF` | `#14191F` |
| `--surface-elevated` | Hover, cabeçalhos e barras | `#EAEDF1` | `#1C232B` |
| `--hero` | Card destaque de saldo/cartão | `#0F3D36` | `#113832` |
| `--hero-fg` | Texto sobre `--hero` | `#F8FAFC` | `#F8FAFC` |
| `--fg` | Texto principal | `#0F172A` | `#F1F5F9` |
| `--muted` | Texto secundário / rótulos | `#526076` | `#94A3B8` |
| `--border` | Divisores e bordas sutis | `#E2E8F0` | `#222933` |
| `--border-control` | Contorno de campos (mín. 3:1) | `#748195` | `#657182` |
| `--accent` | Ação primária / positivo | `#0F766E` | `#10B981` |
| `--accent-soft` | Realce suave de navegação/tag | `#CCFBF1` | `#064E3B` |
| `--accent-fg` | Texto sobre `--accent` | `#FFFFFF` | `#052E24` |
| `--warning` | Alerta (70% / atenção) | `#92400E` | `#F59E0B` |
| `--destructive` | Erro / 90% / exclusão | `#B91C1C` | `#F87171` |

## 3. Tipografia, Espaçamento e Movimento

- **Fontes:** `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif` (UI) e `ui-monospace, "Cascadia Mono", Consolas, monospace` (identificadores).
- **Números financeiros:** Sempre `font-variant-numeric: tabular-nums`.
- **Raios e ritmo:** Cards em `rounded-2xl` (`1rem`), controles em `rounded-lg` (`0.5rem`), escala de espaçamento em múltiplos de `4px`, toque mínimo de `44px` em mobile (`360px`+).
- **Acessibilidade:** Contraste WCAG AA, `:focus-visible` nítido com `--accent`, *skip link*, HTML semântico e `@media (prefers-reduced-motion: reduce)`.
