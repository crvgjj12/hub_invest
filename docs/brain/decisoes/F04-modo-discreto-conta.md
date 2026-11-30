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
- **O texto digitado manda SEMPRE**, no modo ligado ou desligado, inclusive
  quando coincide com o saldo do servidor. A regra anterior — descartar a
  digitação "igual ao servidor" comparando em centavos — foi **revogada**
  (Dona Minúcia, 30/11): ela apagava o que estava sendo escrito no meio da
  digitação (`5,00` oculto + `50,00` virava `""` e salvava 0; `1,00` + `1000`
  salvava 0; `0` + `0,50` não enviava) e revelava o saldo oculto quando o texto
  coincidia. Regra vigente: `openingBalance = isDiscrete && editing ?
  (saldoDigitado ?? "") : (saldoDigitado ?? saldoDoServidor)`.
- O que o modo discreto garante é que o valor **do servidor** não existe no DOM
  enquanto a pessoa não digitar; o que ela digita é dela e não é descartado.
- Com o modo **DESLIGADO**, o texto digitado também manda: reformatar por baixo
  de quem digita trava o backspace (apagar o último zero de `R$ 1.000,00`
  devolvia o valor formatado) e trava saldo redondo (`1` com `R$ 1,00`).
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
`web/src/features/accounts/DiscreteModeForm.test.tsx` (14 casos): modo ligado antes
de abrir, alternar com o formulário aberto, digitação preservada, voltar ao valor
do servidor ao desligar, PATCH sem `openingBalance`, vazamento em todas as
superfícies, texto digitado preservado mesmo igual ao servidor, backspace em conta
redonda, `1` sobre `R$ 1,00`, e os quatro casos da Minúcia digitados **tecla por
tecla**: `5,00`→`50,00` salva 5000, `1,00`→`1000` salva 100000, `0`→`0,50` salva
50, e acertar o valor oculto não faz o campo sumir.
