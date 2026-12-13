package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/importacao/legado"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Prévia da importação da planilha antiga (H33 / B12).
//
// Nada aqui grava: conta, cartão, categoria e lote só nascem na H34. O banco é
// lido apenas para saber se o item já foi importado antes.

// ItemPreviaLegado é um item da planilha com o destino e a ação final.
type ItemPreviaLegado struct {
	Origem      string
	Acao        string // criar | ignorar | problema
	Tipo        domain.Kind
	Valor       domain.Cents
	Competencia string
	Descricao   string
	Detalhe     string
}

// TotalPreviaLegado é a soma de uma origem. `Valor` soma só o que será criado.
type TotalPreviaLegado struct {
	Origem   string
	Criar    int
	Ignorar  int
	Problema int
	Valor    domain.Cents
}

// PreviaLegado é a resposta da prévia.
type PreviaLegado struct {
	Itens  []ItemPreviaLegado
	Totais []TotalPreviaLegado
}

// CartaoLegado é a configuração de um cartão (Inter ou Mercado Pago). Sem ID,
// o cartão seria criado na gravação, então limit/closing/due são obrigatórios.
type CartaoLegado struct {
	Fonte      string
	ID         *uuid.UUID
	Limite     *domain.Cents
	Fechamento *int
	Vencimento *int
}

// EntradaPreviaLegado é o pedido da prévia.
type EntradaPreviaLegado struct {
	Referencia string
	ContaID    uuid.UUID
	Legacy     map[string]interface{}
	Cartoes    []CartaoLegado
}

// ImportacaoLegadoService lê a planilha antiga e planeja os lançamentos.
type ImportacaoLegadoService struct {
	pool *pgxpool.Pool
}

// NovoImportacaoLegadoService cria o serviço com o pool do banco.
func NovoImportacaoLegadoService(pool *pgxpool.Pool) *ImportacaoLegadoService {
	return &ImportacaoLegadoService{pool: pool}
}

// Previa devolve o que seria criado, ignorado ou tem problema, sem gravar nada.
func (s *ImportacaoLegadoService) Previa(ctx context.Context, userID string, in EntradaPreviaLegado) (*PreviaLegado, error) {
	if !competenciaValida(in.Referencia) {
		return nil, fmt.Errorf("%w: referencia deve ser YYYY-MM", ErrCampoInvalido)
	}
	config, err := conferirCartoes(in.Cartoes)
	if err != nil {
		return nil, err
	}
	itens, err := legado.Ler(in.Referencia, in.Legacy)
	if err != nil {
		if errors.Is(err, legado.ErrFormato) {
			return nil, fmt.Errorf("%w: %s", ErrCampoInvalido, err)
		}
		return nil, err
	}
	if err := conferirCartoesDoArquivo(itens, config); err != nil {
		return nil, err
	}

	jaImportados, err := s.lerJaImportados(ctx, userID, in, itens)
	if err != nil {
		return nil, err
	}
	return planejarLegado(in.Referencia, itens, config, jaImportados), nil
}

// configCartoes é o que a prévia sabe dos cartões; nil = não informado.
type configCartoes struct {
	inter, mp *CartaoLegado
}

func conferirCartoes(cartoes []CartaoLegado) (*configCartoes, error) {
	config := &configCartoes{}
	for i := range cartoes {
		c := cartoes[i]
		switch c.Fonte {
		case "inter":
			if config.inter != nil {
				return nil, fmt.Errorf("%w: cartão inter repetido", ErrCampoInvalido)
			}
			config.inter = &c
		case "mp":
			if config.mp != nil {
				return nil, fmt.Errorf("%w: cartão mp repetido", ErrCampoInvalido)
			}
			config.mp = &c
		default:
			return nil, fmt.Errorf("%w: cartão %q desconhecido", ErrCampoInvalido, c.Fonte)
		}
		if c.ID == nil && (c.Limite == nil || c.Fechamento == nil || c.Vencimento == nil) {
			return nil, fmt.Errorf("%w: cartão %s sem cardId exige limite, fechamento e vencimento", ErrCampoInvalido, c.Fonte)
		}
	}
	return config, nil
}

// conferirCartoesDoArquivo exige o cartão de quem tem item: sem ele não há destino.
func conferirCartoesDoArquivo(itens []legado.Item, config *configCartoes) error {
	for _, it := range itens {
		switch it.Origem {
		case "inter", "fuel", "market", "naofixos":
			if config.inter == nil {
				return fmt.Errorf("%w: informe o cartão Inter", ErrCampoInvalido)
			}
		case "mp":
			if config.mp == nil {
				return fmt.Errorf("%w: informe o cartão Mercado Pago", ErrCampoInvalido)
			}
		}
	}
	return nil
}

// lerJaImportados confere conta, cartões e devolve legacy_key -> item_hash.
// Tudo dentro de store.WithUser: quem filtra por usuário é a RLS.
func (s *ImportacaoLegadoService) lerJaImportados(ctx context.Context, userID string, in EntradaPreviaLegado, itens []legado.Item) (map[string]string, error) {
	jaImportados := map[string]string{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetAccount(ctx, in.ContaID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		for _, c := range in.Cartoes {
			if c.ID == nil {
				continue
			}
			if _, err := q.GetCard(ctx, *c.ID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrNaoEncontrado
				}
				return err
			}
		}
		chaves := make([]string, 0, len(itens))
		for _, it := range itens {
			if it.Chave != "" {
				chaves = append(chaves, it.Chave)
			}
		}
		if len(chaves) == 0 {
			return nil
		}
		linhas, err := q.ListLegacyImportedItems(ctx, chaves)
		if err != nil {
			return err
		}
		for _, l := range linhas {
			if l.LegacyKey.Valid {
				jaImportados[chaveImportada(l.Origem, l.LegacyKey.String)] = l.ItemHash
			}
		}
		return nil
	})
	return jaImportados, err
}

// chaveImportada junta origem e legacy_key sem depender de concatenação ambígua.
func chaveImportada(origem, legacyKey string) string {
	return origem + "\x1f" + legacyKey
}

// planejarLegado é a parte pura: decide ação, destino e totais.
func planejarLegado(referencia string, itens []legado.Item, config *configCartoes, jaImportados map[string]string) *PreviaLegado {
	saida := &PreviaLegado{Itens: make([]ItemPreviaLegado, 0, len(itens))}
	totais := map[string]*TotalPreviaLegado{}
	var ordem []string

	for _, it := range itens {
		ip := ItemPreviaLegado{
			Origem:      it.Origem,
			Acao:        acaoDoContrato(it.Acao),
			Tipo:        tipoDaOrigem(it.Origem),
			Valor:       domain.Cents(it.Centavos),
			Competencia: referencia,
			Descricao:   it.Descricao,
			Detalhe:     it.Detalhe,
		}
		if ip.Acao == "criar" {
			ip.Detalhe = destinoDoItem(it.Origem, config)
			if it.Chave != "" {
				if hash, ok := jaImportados[chaveImportada(it.Origem, it.Chave)]; ok {
					if hash == it.Hash {
						ip.Acao, ip.Detalhe = "ignorar", "já importado"
					} else {
						ip.Acao, ip.Detalhe = "problema", "mudou na planilha depois de importado"
					}
				}
			}
		}
		saida.Itens = append(saida.Itens, ip)

		t := totais[it.Origem]
		if t == nil {
			t = &TotalPreviaLegado{Origem: it.Origem}
			totais[it.Origem] = t
			ordem = append(ordem, it.Origem)
		}
		switch ip.Acao {
		case "criar":
			t.Criar++
			t.Valor += ip.Valor
		case "ignorar":
			t.Ignorar++
		default:
			t.Problema++
		}
	}

	saida.Totais = make([]TotalPreviaLegado, 0, len(ordem))
	for _, origem := range ordem {
		saida.Totais = append(saida.Totais, *totais[origem])
	}
	return saida
}

// acaoDoContrato traduz o vazio do leitor (importar) para o contrato.
func acaoDoContrato(acao string) string {
	if acao == "" {
		return "criar"
	}
	return acao
}

// tipoDaOrigem: salário é receita; todo o resto é despesa.
func tipoDaOrigem(origem string) domain.Kind {
	if origem == "salary" {
		return domain.KindIncome
	}
	return domain.KindExpense
}

// destinoDoItem diz em uma frase onde o item cai e o que será criado depois.
func destinoDoItem(origem string, config *configCartoes) string {
	switch origem {
	case "salary", "fixos", "geral":
		return "conta escolhida"
	case "inter", "fuel", "market", "naofixos":
		return destinoCartao("Inter", config.inter)
	case "mp":
		return destinoCartao("Mercado Pago", config.mp)
	}
	return ""
}

func destinoCartao(nome string, c *CartaoLegado) string {
	if c != nil && c.ID == nil {
		return "cartão " + nome + " (criado na gravação)"
	}
	return "cartão " + nome
}
