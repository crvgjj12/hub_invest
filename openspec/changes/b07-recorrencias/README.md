# b07-recorrencias

API de recorrências mensais: cria a regra, gera a ocorrência prevista (`planned`) de cada competência de forma idempotente, mesmo com requisições concorrentes, e confirma a ocorrência (`planned` → `posted`).
