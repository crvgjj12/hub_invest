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
## Regra vigente (2FA + Dona Minúcia, 30/11 — liberada)
Cinco regras anteriores foram **revogadas**, cada uma por um furo real:
comparação por centavos; descartar só o texto igual; flag de **origem** (furada
pelo undo); substring de 6+ caracteres; e comparação por **dígitos** (acrescentar
um `0` ou trocar o último dígito passava).

Regra que vale — **sem comparar valor nenhum**:
- `doPreenchido` é ligada no **primeiro** `onChange` quando ainda não havia
  digitação e o campo veio pré-preenchido com o modo desligado;
- ao **LIGAR** o modo com a edição aberta, se `doPreenchido`: descarta
  (`setSaldoDigitado(null)`), zera a flag e mostra o **aviso**; rascunho nascido
  com o modo ligado fica;
- nada é descartado durante a digitação;
- `<input key={isDiscrete ? "oculto" : "visivel"}>` faz remount real na virada,
  para o histórico de Ctrl+Z não sobreviver.

## Aviso de descarte (INSTRUCAO-UX-AVISO-DESCARTE, Dudu)
Texto: "O novo saldo que você digitava foi apagado ao ocultar os valores. O
saldo salvo não mudou. Digite de novo para alterar."
- fica logo abaixo do campo, **no lugar** da dica (nunca os dois);
- aparece só na virada para oculto **e** quando algo foi de fato apagado; nunca
  ao digitar, ao criar conta ou ao ocultar sem edição;
- some no primeiro caractere digitado, ao mostrar os valores ou ao fechar;
- contêiner `role="status"` **sempre montado** (só o texto entra — região criada
  já com texto pode não ser anunciada) e **fora** do input com `key`;
- `aria-describedby` do campo aponta para o texto visível;
- `text-xs text-fg` com ícone Lucide `Info` (`aria-hidden`); a dica também passa
  a `text-fg` — `text-muted` no claro dá ~4,1:1 (mínimo 4,5).
- **Placeholder do campo**: em edição com o modo ligado é `Valor oculto` (nunca
  `••••`, que sugere valor mascarado); criação de conta e modo visível mantêm
  `R$ 0,00`.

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
- **jsdom** `web/src/features/accounts/DiscreteModeForm.test.tsx` (38 casos): vazamento em
todas as superfícies, alternar com o formulário aberto, os quatro casos da
Minúcia digitados **tecla por tecla** (os que ligam o modo usam valores que não
derivam do saldo, por causa do resíduo fail-closed), parcela parcial e valor
igual descartados, autoral mantido, **undo após apagar tudo → limpo**, segundo
ciclo ocultar/mostrar/parcial/ocultar → limpo, e PATCH sem `openingBalance` após
o descarte.
