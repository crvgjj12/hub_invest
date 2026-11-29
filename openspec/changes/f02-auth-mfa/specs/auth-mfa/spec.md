# Spec: auth-mfa (F02)

## ADDED Requirements

### Requirement: Sessão Exclusivamente em Memória e Zero Cadastro Público
O frontend SHALL inicializar `@supabase/supabase-js` usando `supabaseUrl` e `supabaseAnonKey` obtidos de `/api/config/public` com `persistSession: false` e `detectSessionInUrl: false`.
O frontend SHALL NOT armazenar tokens, sessões ou PII em `localStorage`, `sessionStorage`, `IndexedDB` ou cookies.
O frontend SHALL NOT exibir tela ou link de cadastro público.

#### Scenario: Inicialização sem persistência local
- **WHEN** o usuário realiza login
- **THEN** o token permanece apenas em memória e nenhuma chave de sessão é gravada em `localStorage` ou `sessionStorage`

### Requirement: MFA TOTP Obrigatório (aal2)
O frontend SHALL exigir nível `aal2` (TOTP verificado) antes de liberar o acesso às rotas protegidas.
Quando o usuário ainda não possuir fator TOTP verificado, o frontend SHALL conduzir o cadastro de TOTP exibindo lembrete claro para salvar os códigos de recuperação do Supabase.

#### Scenario: Usuário com senha válida e MFA pendente
- **WHEN** o usuário autentica com e-mail e senha e possui fator TOTP ativo (`nextLevel === "aal2"`)
- **THEN** o app solicita o código TOTP de 6 dígitos antes de redirecionar para a rota desejada

### Requirement: Auto-Lock, Bloqueio Manual e Limpeza de Cache
O frontend SHALL oferecer botão "Sair / Bloquear" e bloqueio automático por inatividade com padrão de 15 minutos, configurável entre 5 e 60 minutos.
Ao bloquear ou receber `401`, o frontend SHALL encerrar a sessão, limpar o cache do TanStack Query, desmontar formulários e redirecionar para `/login` substituindo a entrada de histórico.

#### Scenario: Inatividade atinge o tempo configurado
- **WHEN** o usuário permanece inativo pelo tempo configurado de auto-lock
- **THEN** a sessão é encerrada, o cache é limpo e a tela volta para `/login` sem expor dados ao usar "Voltar"

### Requirement: Recuperação de Senha e Mensagens Seguras
O frontend SHALL remover imediatamente tokens ou códigos de recuperação da URL ao processar `/redefinir-senha`.
Erros de login e solicitações de recuperação SHALL NOT revelar se o e-mail existe, e falhas de rede ou projeto pausado SHALL exibir mensagens claras em `pt-BR`.

#### Scenario: Link de recuperação com token na URL
- **WHEN** o usuário abre `/redefinir-senha#access_token=...&type=recovery`
- **THEN** o token é removido da URL via `history.replaceState` antes da renderização do formulário

### Requirement: Token Restrito à API Própria e ErrorBoundary Seguro
O cliente `openapi-fetch` SHALL enviar o header `Authorization: Bearer` apenas para requisições à própria origem `/api/`.
O `ErrorBoundary` SHALL exibir apenas mensagem amigável ao usuário, nunca *stack trace* ou detalhes internos de erro.

#### Scenario: Exceção em componente filho
- **WHEN** um componente lança erro em tempo de execução
- **THEN** o `ErrorBoundary` exibe mensagem genérica amigável sem mostrar `error.message` ou `error.stack`
