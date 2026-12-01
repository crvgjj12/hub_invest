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
## Regra vigente (SPEC FINAL, 2FA, 30/11)
Quatro regras anteriores foram **revogadas**, cada uma por um furo real:
comparação por centavos; descartar só o texto igual; flag de **origem**
(furada pelo undo); e substring de 6+ caracteres.

Regra que vale, **só na transição para o modo ligado** (nunca durante a digitação):
1. extrai apenas os **dígitos** do texto atual do campo e os do saldo formatado
   do servidor;
2. se o campo tiver **3+ dígitos** e essa sequência estiver **contida** nos
   dígitos do saldo → `setSaldoDigitado(null)`: campo vazio e envio omite
   `openingBalance`;
3. 1–2 dígitos ficam (não identificam o saldo e podem ser valor autoral);
4. o `<input>` troca de nó na virada (`key={isDiscrete ? "oculto" : "visivel"}`),
   para o histórico de **Ctrl+Z** do navegador não sobreviver à mudança de modo;
5. nenhum estado carrega de um ciclo para o outro — sem `origem`, sem
   `selecaoTotalRef`. Só campo monetário, só em edição. Criação nunca descarta.

## Regra vigente: DERIVAÇÃO do saldo no instante de ligar (2FA, 30/11)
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
Verificado nos dois níveis:
- **jsdom** `web/src/features/accounts/DiscreteModeForm.test.tsx` (30 casos): vazamento em
todas as superfícies, alternar com o formulário aberto, os quatro casos da
Minúcia digitados **tecla por tecla** (os que ligam o modo usam valores que não
derivam do saldo, por causa do resíduo fail-closed), parcela parcial e valor
igual descartados, autoral mantido, **undo após apagar tudo → limpo**, segundo
ciclo ocultar/mostrar/parcial/ocultar → limpo, e PATCH sem `openingBalance` após
o descarte.
