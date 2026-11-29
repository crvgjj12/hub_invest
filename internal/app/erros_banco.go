package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// Mapeamento de erro do banco para erro de aplicação.
//
// Duas coisas importam aqui:
//
//  1. Violação de chave estrangeira é erro do CLIENTE (ele mandou um id que não
//     serve), não falha do servidor. Vira 400, nunca 500.
//  2. A mensagem NÃO pode dizer se o item existe e é de outra pessoa. "Conta
//     não encontrada" e "conta de outro usuário" precisam ser a MESMA resposta:
//     senão a API vira um oráculo de existência, e alguém descobre que a conta
//     de outra pessoa existe só variando o id.

// ErroDeReferencia indica que uma referência informada não serve — sem dizer
// se é inexistente ou de outro usuário.
type ErroDeReferencia struct {
	// Campo é o nome do campo no contrato (accountId, cardId, ...).
	Campo string
}

func (e *ErroDeReferencia) Error() string {
	return fmt.Sprintf("%s não corresponde a um registro válido", e.Campo)
}

// Unwrap permite `errors.Is(err, ErrCampoInvalido)` continuar funcionando.
func (e *ErroDeReferencia) Unwrap() error { return ErrCampoInvalido }

// classificarErroBanco traduz erro do Postgres em erro de aplicação.
func classificarErroBanco(err error, campos map[string]string) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23503": // foreign_key_violation
		return &ErroDeReferencia{Campo: campoDaViolacao(pgErr.ConstraintName, campos)}
	case "23505": // unique_violation
		return fmt.Errorf("%w: registro duplicado", ErrConflito)
	case "23514": // check_violation
		return fmt.Errorf("%w: valor recusado pela regra do banco", ErrRegraDeNegocio)
	}
	return err
}

// campoDaViolacao traduz o nome da constraint para o campo do contrato.
//
// O nome da constraint segue o padrão `<tabela>_<campo>_same_user`
// (`transactions_account_same_user`, por exemplo). O trecho comparado é o nome
// da COLUNA como aparece ali — `account`, não `account_id` — e o mais longo
// vence, para `transfer_account` não ser confundido com `account`.
func campoDaViolacao(constraint string, campos map[string]string) string {
	melhor, tamanho := "referencia", 0
	for trecho, campo := range campos {
		if strings.Contains(constraint, trecho) && len(trecho) > tamanho {
			melhor, tamanho = campo, len(trecho)
		}
	}
	return melhor
}

// camposDeTransacao mapeia trecho da constraint para o campo do contrato.
func camposDeTransacao() map[string]string {
	return map[string]string{
		"account":    "accountId",
		"card":       "cardId",
		"category":   "categoryId",
		"invoice":    "invoiceId",
		"refund":     "refundOfId",
		"recurrence": "recurrenceId",
		"plan":       "installmentPlanId",
	}
}

// camposDeCategoria mapeia as referências de categoria.
func camposDeCategoria() map[string]string {
	return map[string]string{
		"parent": "parentId",
	}
}

// camposDeConta mapeia as referências de conta.
func camposDeConta() map[string]string {
	return map[string]string{
		"payment_account": "paymentAccountId",
	}
}
