# #29 — Acessibilidade: valores ocultos, erros de campo, toasts e alvos
**Status:** implementada (Juninho Pixel, branch `juninho/a11y-task29`, de `ed6f3fb`) · **Revisão:** Dona Flexbox · **Gate:** Dona Minúcia
Laudo de origem: `Shared/hub_invest/VALIDACAO-UX-TASK29-A11Y.md` (Dudu).
Itens 1, 2, 4 e 5 são desta entrega; o item 3 (cores/contraste em `index.css` e
`fieldStyles.ts`) é da Dona Flexbox.
## 1. Valor oculto e indisponível
`aria-label` em `<span>` sem papel ARIA não é permitido e o leitor pode ignorar
(lia "R$ •••••" ou "—"). Agora o símbolo vai em `aria-hidden="true"` e o texto em
`.sr-only` ("Valor oculto pelo modo discreto" / "Valor ainda indisponível").
O valor continua fora do DOM no modo discreto.
## 2. Erros de campo
`Field` já gerava `id="<campo>-error"`, mas nenhum input o referenciava.
Agora cada input/select tem `aria-invalid` (explícito, `false` quando válido) e
`aria-describedby` com o id do erro (no saldo, somando a dica/aviso em
`account-opening-hint` — não substitui). Ao salvar com erro, o foco vai ao
**primeiro campo inválido** na ordem visual, inclusive quando o erro vem da API.
Vale para **Contas e Categorias**, pela função compartilhada
`fieldA11y.ts` (`describedBy` + `focarPrimeiroInvalido`). Os ids de campo vêm do
`htmlFor` do `Field`, não do nome do erro: `parentId` → `category-parent`. Isso
precisa ser usado **também no `aria-describedby`**, não só no foco — a primeira
versão montava `category-parentId-error` (id inexistente) e o `Field` gerava
`category-parent-error`. Um teste agora confere que **todo id referenciado em
`aria-describedby` existe no documento**, nos 5 campos de categoria e nos de
conta.
## 4. Toasts
- erro usa `AlertCircle`; sucesso continua com `CheckCircle2`;
- **um único container vivo** (`aria-live`), sempre montado; os itens perderam
  o `role="status"` próprio, que anunciava em dobro;
- **erro não some sozinho** (precisa ser lido e resolvido); sucesso sai em 4 s;
- botão fechar com `min-h-11 min-w-11` abaixo de `sm` e `sm:min-h-6 sm:min-w-6`
  acima (24 px, o mínimo AA).
## 5. Alvos no hero e no login
Botão de ocultar saldo (hero) e de mostrar senha (login) tinham ~32 px. Passam a
`min-h-11 min-w-11` no celular e `sm:min-h-9 sm:min-w-9` no desktop.
## Testes
Cada item com teste escrito antes (falhando). Novos arquivos:
`FieldErrors.test.tsx` (5), `CategoryFieldErrors.test.tsx` (7), `Toast.test.tsx`
(4), `TapTargets.test.tsx` (1), mais
casos em `MoneyValue.test.tsx`, `DashboardPage.test.tsx` e `LoginPage.test.tsx`.
Suíte 83/83, `typecheck`, `lint` e `build` limpos.
## O que não foi verificado
Não houve validação com NVDA, VoiceOver ou Safari — o comportamento de leitor de
tela foi inferido das regras ARIA, igual ao laudo de origem.
