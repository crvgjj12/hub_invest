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
## Regra vigente: ORIGEM do texto (2FA via Minúcia/Flex, 30/11)
Duas regras anteriores foram **revogadas**:
1. comparar em centavos e descartar a digitação "igual ao servidor" — apagava o
   que estava sendo escrito (`5,00` oculto + `50,00` virava `""` e salvava 0) e
   revelava o saldo quando o texto coincidia;
2. descartar apenas o texto igual — insuficiente: apagar o último dígito de
   `R$ 1.234,56` e ocultar deixava `R$ 1.234,5` no DOM, quase todo o saldo.

Regra que vale: o formulário guarda a **origem** do texto.
- `servidor`: o campo abriu pré-preenchido com o modo desligado. Edição
  **parcial não muda a origem**. Ao **ligar** o modo → descartar
  (`setSaldoDigitado(null)`, campo vazio e envio omite).
- `usuario`: a pessoa esvaziou o campo, **substituiu tudo** (seleção total
  antes da mudança) ou digitou com o modo **ligado**. Ao ligar → preservar.
- Nunca se compara valor; nada é descartado **durante** a digitação.
- Criação de conta (sem pré-preenchido) nunca descarta.
- `substituiu tudo` é detectado pela seleção **antes** do evento
  (`selectionStart === 0 && selectionEnd === value.length`), guardada em ref.
- O descarte acontece no render (ajuste de estado quando `isDiscrete` muda), não
  num `useEffect`: setState síncrono em effect dispara outra renderização.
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
`web/src/features/accounts/DiscreteModeForm.test.tsx` (22 casos): vazamento em
todas as superfícies, alternar com o formulário aberto, os quatro casos da Minúcia
digitados **tecla por tecla** (`5,00`→`50,00` salva 5000; `1,00`→`1000` salva
100000; `0`→`0,50` salva 50; acertar o valor oculto não faz o campo sumir), a
regra por origem (parcial descartado, autoral preservado), e os extras: modo off
sem editar → vazio; digitar com ON, desligar, editar e ocultar → mantém; após
descartar e desligar volta o valor do servidor e o PATCH não envia
`openingBalance`.
