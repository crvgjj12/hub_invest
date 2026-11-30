# F04 — Modo discreto no formulário de conta
**Status:** implementada (Juninho Pixel, branch `juninho/modo-discreto`, de `ff7b3b3`) · **Revisão:** Dona Flexbox · **Gate:** Dona Minúcia
## Contexto
Com o modo discreto ligado, "Editar conta" preenchia o saldo inicial no `<input>`
(`AccountsSection.tsx`, estado `openingBalance` inicializado com `formatBRL`).
O valor real ficava em `input.value` — exposto a extensão, print do DOM e leitor de
tela. Isso contradiz a promessa do modo: **esconder o valor, não borrar a tela**.
## Decisão
- O saldo do servidor e o texto do usuário são **dois estados separados**:
  - `saldoDoServidor` é derivado de `editing.openingBalance` e **não vai ao DOM**
    enquanto o modo estiver ligado (`openingBalance = ""`);
  - `saldoDigitado` só existe depois que a pessoa digita, e sobrevive à troca de
    modo — a digitação é dela, apagar seria perda de trabalho.
- Com o modo ligado e sem digitação, o campo nasce vazio, com a dica visível
  `Valor oculto; digite para alterar.` ligada por `aria-describedby`.
- Desligar o modo sem ter digitado volta a mostrar o valor do servidor.
- O envio já omitia campo vazio; o teste agora prova que o PATCH **não carrega**
  `openingBalance` nesse caso (não zera o saldo).
- **Não** se mascara com `blur`/`opacity`: o texto continua no DOM e o teste
  reprova esse padrão explicitamente.
## Escopo
- Ocultar **somente valores monetários** (decisão do Padre Néon): o nome da conta
  e a instituição continuam visíveis.
- Superfícies cobertas pelo teste: `outerHTML`, **todos** os `input.value`,
  `aria-label`, `document.title` e texto sob classe de borrão.
- Fora desta entrega (branches dos donos): `DashboardPage` (hero/saldo), CSP,
  tokens de contraste e alvos de 44 px.
## Dívida registrada
- `document.title` e o `<title>` do SVG do gráfico não são gerados hoje; quando o
  dashboard passar a montá-los, precisam do mesmo `formatMoney` ciente do modo.
- A **geometria** do gráfico (altura de barra) também revela proporção; é decisão
  de produto ocultar as barras no modo discreto, não um bug a "consertar".
## Teste
`web/src/features/accounts/DiscreteModeForm.test.tsx` (5 casos): modo ligado antes
de abrir, alternar com o formulário aberto, digitação preservada, voltar ao valor
do servidor ao desligar, e o PATCH sem `openingBalance`.
