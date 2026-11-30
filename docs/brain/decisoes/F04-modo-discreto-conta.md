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
## Regra vigente: DERIVAÇÃO do saldo no instante de ligar (2FA, 30/11)
Três regras anteriores foram **revogadas**, cada uma por um furo real:
1. comparar em centavos e descartar a digitação "igual ao servidor" — apagava o
   que estava sendo escrito e revelava o saldo quando o texto coincidia;
2. descartar só o texto igual — apagar o último dígito deixava `R$ 1.234,5` no
   DOM (quase todo o saldo);
3. flag de **origem** (`servidor`/`usuario`) — o **undo** do navegador restaura
   o texto depois do `onChange` e a flag ficava `usuario` com conteúdo derivado
   do saldo; o segundo ciclo (ocultar → mostrar → parcial → ocultar) também
   furada.

Regra que vale: **no instante de LIGAR** o modo, com a edição aberta, olha o
texto atual do campo e o saldo formatado do servidor:
- se o texto inteiro **ou qualquer pedaço de 6+ caracteres dele** aparece dentro
  do saldo → descarta (`setSaldoDigitado(null)`), o campo fica vazio e o envio
  omite `openingBalance`;
- senão, mantém.
- Só na transição para ligado: nada é descartado durante a digitação nem com o
  modo já ligado. Criação de conta (sem pré-preenchido) nunca descarta.
- **Resíduo aceito (fail-closed):** texto autoral que por acaso contenha o
  saldo é apagado a mais — custo de um campo vazio, a favor da privacidade.
- O descarte roda no render (ajuste quando `isDiscrete` muda), não em
  `useEffect`: `setState` síncrono em effect dispara outra renderização.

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
`web/src/features/accounts/DiscreteModeForm.test.tsx` (26 casos): vazamento em
todas as superfícies, alternar com o formulário aberto, os quatro casos da
Minúcia digitados **tecla por tecla** (os que ligam o modo usam valores que não
derivam do saldo, por causa do resíduo fail-closed), parcela parcial e valor
igual descartados, autoral mantido, **undo após apagar tudo → limpo**, segundo
ciclo ocultar/mostrar/parcial/ocultar → limpo, e PATCH sem `openingBalance` após
o descarte.
