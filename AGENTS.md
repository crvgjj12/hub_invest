# hub_invest — instruções para agentes

App local de finanças pessoais. Roda só na máquina do usuário, em `127.0.0.1`, sem nuvem e sem telemetria.

## Regras obrigatórias (valem para todo agente)

### 1. Dinheiro, datas e entrada

1. Dinheiro SHALL ser tratado apenas em **centavos inteiros**; nenhum float em valor monetário.
2. Data SHALL ser `YYYY-MM-DD`; competência SHALL ser `YYYY-MM`.
3. Toda entrada SHALL ser validada com Zod na borda; todas as queries SHALL ser parametrizadas.
4. Logs SHALL NOT conter valores financeiros, descrições, nomes, senha, chave, cookie ou corpo de requisição/resposta.
5. Testes, fixtures, seeds e screenshots SHALL usar apenas dados fictícios. Nunca copiar valores ou nomes do HTML antigo.
6. `Planejamento_Financeiro.html` SHALL NOT ser alterado, movido nem versionado: contém dados pessoais.
7. Concluída = revisão aprovada de **Cibersegurança** e de **Auditor/QA**.
8. Falhou 2 vezes (nos critérios ou na revisão): parar e escalar ao CTO com a evidência.
9. `packages/shared` é do Backend; o Frontend pede mudança de contrato, não duplica regra nem schema.

### 2. Git e branches

- Uma branch por agente e tarefa: `backend/b05-contas`, `frontend/f03-contas`, `seguranca/<assunto>`, `qa/<assunto>`.
- Nenhum commit direto na `main`; entra só por merge, após aprovação de Cibersegurança e Auditor/QA.
- Exceção única: o commit inicial vazio que cria a `main` (B00).
- Trabalho em paralelo usa um `git worktree` por frente.

### 3. Ferramentas

| Ferramenta | Uso | Evidência na entrega |
|---|---|---|
| `/ponytail full` | ativo ao iniciar a sessão; solução mínima | declarado na entrega |
| OpenSpec (`openspec/`) | proposta antes do código; spec e tasks atualizadas | caminho da mudança e `openspec validate` passando |
| graphify | consultar o grafo antes de explorar; atualizar depois de mudar | grafo atualizado |
| context-mode | saídas grandes processadas por ele | declarado na entrega |
| caveman | comunicação curta entre agentes | relatório curto |

- Ferramenta que falhar ou não existir: avisar antes de seguir, nunca pular em silêncio.
- Nenhuma ferramenta SHALL ler, indexar ou enviar para fora o HTML antigo, o JSON exportado, o banco ou segredos.

## Estrutura

- `openspec/changes/fase-1-mvp/` — proposta, specs, design e tarefas da Fase 1.

## Estado atual

- B00 concluído.
- Stack do backend em revisão: usuário pediu **Go + TypeScript**. B01+ parados até o plano do CTO/Tech Lead ser atualizado.
- B02+ parados até S0 (Cibersegurança) aprovar D5–D7 e o desenho de sessão.
