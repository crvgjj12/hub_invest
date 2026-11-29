# Spec: base-app (F01)

## ADDED Requirements

### Requirement: Design System e Privacidade de Rede
O frontend SHALL utilizar Tailwind CSS e primitivos acessíveis com tokens semânticos próprios em `web/src/index.css` e documentados em `web/DESIGN.md`, suportando modo claro e modo escuro sem valores hexadecimais soltos no JSX.
O frontend SHALL NOT carregar fontes externas, scripts externos ou ferramentas de analytics.

#### Scenario: Zero requisições externas de assets
- **WHEN** a aplicação é carregada no navegador
- **THEN** `index.html`, CSS e bundle JS não referenciam CDNs, Google Fonts ou scripts de rastreamento externos

### Requirement: Modo Discreto e Zero PII em Storage
O frontend SHALL oferecer um controle global de modo discreto que oculta valores monetários exibidos na interface.
O frontend SHALL NOT armazenar tokens, segredos, dados financeiros ou PII em `localStorage`, `sessionStorage`, `IndexedDB` ou cookies.

#### Scenario: Alternar modo discreto
- **WHEN** o usuário ativa o modo discreto na barra superior
- **THEN** os valores monetários são mascarados visualmente (ex.: `R$ •••••`) mantendo a estrutura da tela intacta

### Requirement: App Shell Responsivo e Acessível
O App Shell SHALL funcionar em larguras a partir de `360px` (mobile) até desktop sem rolagem horizontal, com navegação por teclado, *skip link* para o conteúdo principal, *landmarks* HTML semânticos e suporte a `prefers-reduced-motion`.

#### Scenario: Navegação em 360px e Desktop
- **WHEN** a tela é redimensionada para `360px` ou `1280px`
- **THEN** o menu de navegação adapta-se sem corte de texto ou rolagem horizontal

### Requirement: Rotas Navegáveis e Estados da Interface
O frontend SHALL prover rotas navegáveis com *code-splitting* para Dashboard (`/`), Transações (`/transacoes`), Recorrências (`/recorrencias`), Cartões (`/cartoes`), Contas (`/contas`), Importar (`/importar`) e fallback `404`.
Cada rota SHALL exibir estados consistentes de carregando, vazio orientativo e erro com ação de tentar novamente, além de `ErrorBoundary` global.

#### Scenario: Rota inexistente
- **WHEN** o usuário acessa uma URL não mapeada
- **THEN** a página `404` é exibida com link funcional para retornar ao Dashboard

### Requirement: Cliente OpenAPI e Formatação BRL
O cliente HTTP SHALL usar `openapi-fetch` tipado com `src/api/schema.gen.ts` e `@tanstack/react-query`, consumindo `/api` via proxy do Vite em desenvolvimento.
O utilitário `money.ts` SHALL converter centavos inteiros para string `pt-BR` e parsear entradas como `"1.234,56"` para centavos inteiros sem aritmética de ponto flutuante imprecisa, sem implementar outras regras financeiras.

#### Scenario: Conversão BRL para centavos
- **WHEN** `"1.234,56"` é passado para `parseBRL`
- **THEN** retorna `123456` como inteiro seguro, e `formatBRL(123456)` retorna `"R$\u00a01.234,56"`
