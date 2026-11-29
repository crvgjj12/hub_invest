# Design: B02-local — Autenticação, isolamento e segredos locais

## Contexto

Este item é o que transforma "rota publicada" em "rota que funciona para o dono certo". A decisão central: o sujeito vem do token, e o middleware que o extrai é a única fonte — corpo e URL nunca influenciam.

## Decisões

- **Algoritmo escolhido por nós.** `jwt.WithValidMethods` fixa a lista, e a função de chave confere de novo. Aceitar o `alg` do token é o erro clássico: `none` ou `HS256` assinado com a chave pública viraria administrador.
- **`aal2` conferido no claim.** O painel do Supabase com MFA ligado, mas a API aceitando `aal1`, é segurança de fachada. P4 aprovado → `RequireAAL2` ligado.
- **Sem verificador, nega tudo.** Um `withAuth` que libera quando falta configuração transforma erro de setup em porta aberta. O padrão é fechar.
- **Recarga de JWKS com cooldown.** `kid` desconhecido recarrega (rotação), mas não a cada requisição: um atacante com `kid` aleatório martelaria o provedor. Cooldown de 30s, e chave em cache sobrevive a provedor fora do ar.
- **Cache em memória, não em disco.** Chave pública não é segredo, mas manter um cache em disco cria um arquivo a mais para o usuário não entender. 10 minutos de TTL.
- **DPAPI com entropia fixa.** Além do escopo do usuário, amarrar o blob ao app: outro programa do mesmo usuário não decifra só com DPAPI.
- **DACL protegida, uma ACE efetiva.** A complicação real: uma ACE de diretório com `OI|CI` aparece duas vezes na DACL (uma para o objeto, uma `INHERIT_ONLY` para os filhos). O teste conta **ACEs efetivas**, ignorando as `INHERIT_ONLY` — senão falha sem haver vazamento.
- **`database/sql` do migrator passa por `parseConfig`.** O furo: `sql.Open` com DSN crua aceitava `sslmode=disable`. Agora a DSN é reescrita para `verify-full`, a CA vai para arquivo temporário restrito, e a sessão é conferida em `pg_stat_ssl` antes de aplicar migration.
- **Auth antes de idempotência.** Sem token, 401 sempre. Se a checagem de `Idempotency-Key` viesse primeiro, quem não se autenticou descobriria detalhes do contrato pela resposta 400.
- **`x/sys/windows` em vez de `unsafe` à mão.** O `go vet` recusa `uintptr → unsafe.Pointer`, e com razão. As funções tipadas da `x/sys/windows` evitam o problema e são testadas por muita gente.

## Trade-off

Exigir CA em `hubctl migrate` custa um argumento a mais em cada migração. A alternativa é aceitar conexão sem verificação justamente na operação que muda o esquema — pior.

## Riscos

- Rate limit por IP dentro de um processo: reiniciar zera a contagem. Aceitável para app de uma máquina; a fase hospedada precisa de armazenamento compartilhado.
- DPAPI amarra o cofre ao usuário e à máquina: trocar de máquina exige reconfigurar o segredo. É o comportamento desejado, mas precisa estar no README.
- A claim `auth_time` nem sempre vem no token do Supabase; o código cai para `iat`. Se o provedor mudar, a janela de reautenticação passa a contar do `iat`, que é conservador.
