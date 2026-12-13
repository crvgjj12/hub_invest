package httpapi

import (
	"context"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Version é informada pelo main no build.
var Version = "dev"

// Server implementa ServerInterface gerada de api/openapi.yaml.
type Server struct {
	// Serviços. Nil significa "ainda não ligado": as rotas respondem 501 em
	// vez de fingir sucesso.
	contas           ServicoDeContas
	categorias       ServicoDeCategorias
	transacoes       ServicoDeTransacoes
	recorrencias     ServicoDeRecorrencias
	privacidade      ServicoDePrivacidade
	loginRemoval     bool
	cartoes          ServicoDeCartoes
	faturas          ServicoDeFaturas
	orcamento        ServicoDeOrcamento
	sazonais         ServicoDeSazonais
	metas            ServicoDeMetas
	regrasCategoria  ServicoDeRegrasCategoria
	centros          ServicoDeCentros
	perfisImportacao ServicoDePerfisImportacao
	anexos           AnexoStore
	lotesImportacao  ServicoDeLotesImportacao
	importacaoLegado ServicoDeImportacaoLegado
	parcelamentos    ServicoDeParcelamentos
	historico        ServicoDeHistorico
	dashboard        ServicoDeDashboard
	relatorios       ServicoDeRelatorios
}

// ServicoDeParcelamentos é o contrato do serviço de parcelamentos (B09).
type ServicoDeParcelamentos interface {
	Previa(total int64, count, startNumber int, firstDate time.Time) ([]app.Parcela, error)
	Criar(ctx context.Context, userID string, in app.ParcelamentoEntrada) (*app.Parcelamento, error)
	Cancelar(ctx context.Context, userID string, planID uuid.UUID) error
}

// ServicoDePerfisImportacao e o contrato dos perfis de importacao de CSV (HX12-03).
type ServicoDePerfisImportacao interface {
	Listar(ctx context.Context, userID string) ([]app.PerfilImportacao, error)
	Criar(ctx context.Context, userID string, in app.PerfilEntrada) (*app.PerfilImportacao, error)
	Editar(ctx context.Context, userID string, id uuid.UUID, in app.PerfilEdicao) (*app.PerfilImportacao, error)
	Apagar(ctx context.Context, userID string, id uuid.UUID) error
}

// ServicoDeLotesImportacao e o contrato dos lotes de importacao (HX12-04).
type ServicoDeLotesImportacao interface {
	Previa(ctx context.Context, userID string, in app.EntradaPrevia) (*app.PreviaImportacao, error)
	Confirmar(ctx context.Context, userID string, in app.EntradaConfirmacao) (*app.LoteImportacao, error)
	ListarLotes(ctx context.Context, userID string, pagina app.Pagina) ([]app.LoteImportacao, *app.ProximoCursor, error)
	DesfazerLote(ctx context.Context, userID string, id uuid.UUID) (*app.LoteImportacao, error)
}

// ServicoDeDashboard é o contrato do resumo do mês (B10).
type ServicoDeDashboard interface {
	Resumo(ctx context.Context, userID, competencia string) (*app.ResumoDashboard, error)
}

// ServicoDeMetas é o contrato do serviço de metas (HX6-03/HX6-04).
type ServicoDeMetas interface {
	Listar(ctx context.Context, userID string) ([]app.Meta, error)
	Criar(ctx context.Context, userID string, in app.MetaEntrada) (*app.Meta, error)
	Atualizar(ctx context.Context, userID string, id uuid.UUID, in app.MetaEdicao) (*app.Meta, error)
	Excluir(ctx context.Context, userID string, id uuid.UUID) error
	ListarContribuicoes(ctx context.Context, userID string, id uuid.UUID) ([]app.Contribuicao, error)
	RegistrarContribuicao(ctx context.Context, userID string, id uuid.UUID, in app.ContribuicaoEntrada) (*app.Contribuicao, error)
	ObterReserva(ctx context.Context, userID string) (*app.ReservaView, error)
	ConfigurarReserva(ctx context.Context, userID string, meses int, contaID *uuid.UUID) (*app.ReservaView, error)
	SugestoesMes(ctx context.Context, userID, competencia string) (*app.SugestoesMetas, error)
}

// ServicoDeOrcamento é o contrato do serviço de orçamento (HX3-03/HX3-04).
type ServicoDeOrcamento interface {
	Mes(ctx context.Context, userID, competencia string) (*app.OrcamentoMes, error)
	Gravar(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, valor int64, rollover bool) error
	Excluir(ctx context.Context, userID, competencia string, categoriaID uuid.UUID) error
	Ack(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, limiar int) error
	Ano(ctx context.Context, userID string, ano int) (*app.OrcamentoAno, error)
	Preencher(ctx context.Context, userID string, categoriaID uuid.UUID, ano int, valor int64, rollover bool) error
	Modelo503020(ctx context.Context, userID, competencia string) (*app.ModeloOrcamento, error)
}

// ServicoDeSazonais é o contrato do CRUD de despesas sazonais (HX3-05).
type ServicoDeSazonais interface {
	ListarSazonais(ctx context.Context, userID string, pagina app.Pagina) ([]app.DespesaSazonal, *app.ProximoCursor, error)
	ObterSazonal(ctx context.Context, userID string, id uuid.UUID) (*app.DespesaSazonal, error)
	CriarSazonal(ctx context.Context, userID string, in app.DespesaSazonalEntrada) (*app.DespesaSazonal, error)
	EditarSazonal(ctx context.Context, userID string, id uuid.UUID, in app.DespesaSazonalEdicao) (*app.DespesaSazonal, error)
	ExcluirSazonal(ctx context.Context, userID string, id uuid.UUID) error
}

// ServicoDeCartoes é o contrato do serviço de cartões (B08).
type ServicoDeCartoes interface {
	ListarCartoes(ctx context.Context, userID string, pagina app.Pagina) ([]app.Cartao, *app.ProximoCursor, error)
	ObterCartao(ctx context.Context, userID string, id uuid.UUID) (*app.Cartao, error)
	CriarCartao(ctx context.Context, userID string, in app.CartaoEntrada) (*app.Cartao, error)
	EditarCartao(ctx context.Context, userID string, id uuid.UUID, in app.CartaoEdicao) (*app.Cartao, error)
	ExcluirCartao(ctx context.Context, userID string, id uuid.UUID) error
	MelhorDiaDeCompra(ctx context.Context, userID string, id uuid.UUID, hoje domain.Calendar) (app.MelhorDia, error)
	ListarAlertasFechamento(ctx context.Context, userID string, hoje time.Time) ([]app.AlertaFechamento, error)
}

// ServicoDeFaturas é o contrato do serviço de faturas (B08, ADR-003).
type ServicoDeFaturas interface {
	ListarFaturas(ctx context.Context, userID string, cartaoID uuid.UUID, pagina app.Pagina, filtro app.FiltroFaturas) ([]app.Fatura, *app.ProximoCursor, error)
	PagarFatura(ctx context.Context, userID string, cartaoID uuid.UUID, competencia string, in app.PagamentoFatura) (*app.Fatura, error)
	SimularFatura(ctx context.Context, userID string, cartaoID uuid.UUID, competencia string, in app.SimulacaoFatura) (*app.SimulacaoFaturaResultado, error)
}

// ServicoDeRecorrencias é o contrato do serviço de recorrências (B07).
type ServicoDeRecorrencias interface {
	CriarRecorrencia(ctx context.Context, userID string, in app.RecorrenciaEntrada) (*app.Recorrencia, error)
	ObterRecorrencia(ctx context.Context, userID string, id uuid.UUID) (*app.Recorrencia, error)
	ListarRecorrencias(ctx context.Context, userID string, pagina app.Pagina) ([]app.Recorrencia, *app.ProximoCursor, error)
	EditarRecorrencia(ctx context.Context, userID string, id uuid.UUID, in app.RecorrenciaEdicao) (*app.Recorrencia, error)
	ExcluirRecorrencia(ctx context.Context, userID string, id uuid.UUID) error
	ConfirmarOcorrencia(ctx context.Context, userID string, id uuid.UUID, competencia string) (*app.Transacao, error)
	DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error
}

// ServicoDePrivacidade é o contrato do serviço de exportação e exclusão LGPD.
type ServicoDePrivacidade interface {
	ExportarDados(ctx context.Context, userID string) (*app.ExportacaoDados, error)
	ExcluirConta(ctx context.Context, userID string, confirmacao string) error
}

// ServicoDeTransacoes é o contrato do serviço de transações.
type ServicoDeTransacoes interface {
	ListarTransacoes(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosTransacao) ([]app.Transacao, *app.ProximoCursor, error)
	ObterTransacao(ctx context.Context, userID string, id uuid.UUID) (*app.Transacao, error)
	CriarTransacao(ctx context.Context, userID string, in app.TransacaoEntrada) (*app.Transacao, error)
	EditarTransacao(ctx context.Context, userID string, id uuid.UUID, in app.TransacaoEdicao) (*app.Transacao, error)
	ExcluirTransacao(ctx context.Context, userID string, id uuid.UUID) error
	AlterarEmLote(ctx context.Context, userID string, lote app.Lote) error
}

// ServicoDeRelatorios é o contrato da projeção de caixa (HX9-02).
type ServicoDeRelatorios interface {
	FluxoProjetado(ctx context.Context, userID string, meses int) (*app.FluxoProjetado, error)
}

// ServicoDeContas é o contrato que o handler precisa.
type ServicoDeContas interface {
	ListarContas(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosConta) ([]app.Conta, *app.ProximoCursor, error)
	ObterConta(ctx context.Context, userID string, id uuid.UUID) (*app.Conta, error)
	CriarConta(ctx context.Context, userID string, in app.ContaEntrada) (*app.Conta, error)
	EditarConta(ctx context.Context, userID string, id uuid.UUID, in app.ContaEdicao) (*app.Conta, error)
	ExcluirConta(ctx context.Context, userID string, id uuid.UUID) error
	// Calendário de contas a pagar/receber (HX4).
	Mes(ctx context.Context, userID, competencia string) (*app.BillMonth, error)
	Pagar(ctx context.Context, userID string, id uuid.UUID, paidOn time.Time, encargos *int64) (*app.Transacao, error)
	Agendar(ctx context.Context, userID string, id uuid.UUID, scheduledFor time.Time) error
	Desagendar(ctx context.Context, userID string, id uuid.UUID) error
	DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error
}

// ServicoDeCentros é o contrato de centros de custo e tags (HX1-04a).
type ServicoDeCentros interface {
	ListarCentros(ctx context.Context, userID string) ([]app.CentroDeCusto, error)
	CriarCentro(ctx context.Context, userID, nome string) (*app.CentroDeCusto, error)
	RenomearCentro(ctx context.Context, userID string, id uuid.UUID, nome string) (*app.CentroDeCusto, error)
	ArquivarCentro(ctx context.Context, userID string, id uuid.UUID) error
	ListarTags(ctx context.Context, userID string) ([]app.TagDeLancamento, error)
}

// ComCentros anexa centros de custo e tags. Sem ele, as rotas respondem 501.
func (s *Server) ComCentros(centros ServicoDeCentros) *Server {
	s.centros = centros
	return s
}

// ServicoDeCategorias é o contrato do serviço de categorias.
type ServicoDeCategorias interface {
	ListarCategorias(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosCategoria) ([]app.Categoria, *app.ProximoCursor, error)
	ObterCategoria(ctx context.Context, userID string, id uuid.UUID) (*app.Categoria, error)
	CriarCategoria(ctx context.Context, userID string, in app.CategoriaEntrada) (*app.Categoria, error)
	EditarCategoria(ctx context.Context, userID string, id uuid.UUID, in app.CategoriaEdicao) (*app.Categoria, error)
	ExcluirCategoria(ctx context.Context, userID string, id uuid.UUID) error
}

// New devolve o servidor sem serviços: todas as rotas de dados respondem 501.
func New() *Server { return &Server{} }

// NewComContas devolve o servidor com o serviço de contas ligado.
func NewComContas(contas ServicoDeContas) *Server {
	return &Server{contas: contas}
}

// NewComServicos liga contas e categorias.
func NewComServicos(contas ServicoDeContas, categorias ServicoDeCategorias) *Server {
	return &Server{contas: contas, categorias: categorias}
}

// NewComTresServicos liga contas, categorias e transações.
func NewComTresServicos(contas ServicoDeContas, categorias ServicoDeCategorias, transacoes ServicoDeTransacoes) *Server {
	return &Server{contas: contas, categorias: categorias, transacoes: transacoes}
}

// NewComQuatroServicos liga contas, categorias, transações e recorrências.
func NewComQuatroServicos(contas ServicoDeContas, categorias ServicoDeCategorias, transacoes ServicoDeTransacoes, recorrencias ServicoDeRecorrencias) *Server {
	return &Server{contas: contas, categorias: categorias, transacoes: transacoes, recorrencias: recorrencias}
}

// WithPrivacidade anexa o serviço de privacidade (LGPD) ao servidor.
func (s *Server) WithPrivacidade(privacidade ServicoDePrivacidade) *Server {
	s.privacidade = privacidade
	return s
}

// ComRemocaoDeLogin informa ao /public-config se o servidor apaga auth.users
// (D39-A). Só é true quando o removedor está configurado.
func (s *Server) ComRemocaoDeLogin(ativo bool) *Server {
	s.loginRemoval = ativo
	return s
}

// ComCartoes anexa o serviço de cartões (B08). Sem ele, as rotas de cartão
// respondem 501.
func (s *Server) ComCartoes(cartoes ServicoDeCartoes) *Server {
	s.cartoes = cartoes
	return s
}

// ComFaturas anexa o serviço de faturas (B08). Sem ele, as rotas de fatura
// respondem 501.
func (s *Server) ComFaturas(faturas ServicoDeFaturas) *Server {
	s.faturas = faturas
	return s
}

// ComParcelamentos anexa o serviço de parcelamentos (B09). Sem ele, as rotas
// de parcelamento respondem 501.
func (s *Server) ComParcelamentos(parcelamentos ServicoDeParcelamentos) *Server {
	s.parcelamentos = parcelamentos
	return s
}

// ComMetas anexa o serviço de metas e reserva (HX6). Sem ele, as rotas de
// meta respondem 501.
func (s *Server) ComMetas(metas ServicoDeMetas) *Server {
	s.metas = metas
	return s
}

// ComOrcamento anexa o serviço de orçamento (HX3). Sem ele, as rotas de
// orçamento respondem 501.
func (s *Server) ComOrcamento(orcamento ServicoDeOrcamento) *Server {
	s.orcamento = orcamento
	return s
}

// ComAnexos anexa o store de anexos de comprovante (HX1-06).
func (s *Server) ComAnexos(anexos AnexoStore) *Server {
	s.anexos = anexos
	return s
}

// ComSazonais anexa o serviço de despesas sazonais (HX3-05). Sem ele, as
// rotas de sazonais respondem 501.
func (s *Server) ComSazonais(sazonais ServicoDeSazonais) *Server {
	s.sazonais = sazonais
	return s
}

// ServicoDeRegrasCategoria é o contrato das regras de categorização (HX2).
type ServicoDeRegrasCategoria interface {
	Listar(ctx context.Context, userID string) ([]app.RegraCategoria, error)
	Criar(ctx context.Context, userID string, in app.RegraEntrada) (*app.RegraCategoria, error)
	Editar(ctx context.Context, userID string, id uuid.UUID, in app.RegraEdicao) (*app.RegraCategoria, error)
	Apagar(ctx context.Context, userID string, id uuid.UUID) error
	Sugestoes(ctx context.Context, userID string) ([]app.SugestaoRegra, error)
	Dispensar(ctx context.Context, userID, padrao string, categoriaID uuid.UUID) error
	VerificarDuplicadas(ctx context.Context, userID string, cand app.CandidatoDuplicado) ([]app.Transacao, error)
}

// ComRegrasCategoria anexa o serviço de regras (HX2). Sem ele, as rotas de
// regra respondem 501.
func (s *Server) ComRegrasCategoria(regras ServicoDeRegrasCategoria) *Server {
	s.regrasCategoria = regras
	return s
}

// ComPerfisImportacao liga os perfis de importacao de CSV (HX12-03).
func (s *Server) ComPerfisImportacao(perfis ServicoDePerfisImportacao) *Server {
	s.perfisImportacao = perfis
	return s
}

// ComLotesImportacao liga a previa/confirmacao/undo dos extratos (HX12-04).
func (s *Server) ComLotesImportacao(lotes ServicoDeLotesImportacao) *Server {
	s.lotesImportacao = lotes
	return s
}

// ServicoDeHistorico e o contrato do historico mensal (HX12-07).
type ServicoDeHistorico interface {
	LinhaDoTempo(ctx context.Context, userID, de, ate string, contaID, cartaoID *uuid.UUID) ([]app.MesHistorico, error)
	ResumoDoMes(ctx context.Context, userID, competencia string) (*app.ResumoMes, error)
}

// ComHistorico liga a linha do tempo e o resumo do mes. Sem ele, 501.
func (s *Server) ComHistorico(historico ServicoDeHistorico) *Server {
	s.historico = historico
	return s
}

// ComRelatorios anexa o serviço de relatórios (HX9-02). Sem ele, as rotas de
// relatório respondem 501.
func (s *Server) ComRelatorios(relatorios ServicoDeRelatorios) *Server {
	s.relatorios = relatorios
	return s
}

// ComDashboard anexa o serviço de resumo do mês (B10). Sem ele, a rota do
// dashboard responde 501.
func (s *Server) ComDashboard(dashboard ServicoDeDashboard) *Server {
	s.dashboard = dashboard
	return s
}

// ServicoDeImportacaoLegado é o contrato da prévia da planilha antiga (H33).
type ServicoDeImportacaoLegado interface {
	Previa(ctx context.Context, userID string, in app.EntradaPreviaLegado) (*app.PreviaLegado, error)
}

// ComImportacaoLegado liga a prévia da planilha antiga (H33).
func (s *Server) ComImportacaoLegado(servico ServicoDeImportacaoLegado) *Server {
	s.importacaoLegado = servico
	return s
}

func (s *Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Health{Status: Ok})
}

// GetPublicConfig devolve só o que é público: URL e chave anon do Supabase.
// Lido em tempo de execução; nenhum valor fixo no código.
func (s *Server) GetPublicConfig(w http.ResponseWriter, r *http.Request) {
	url := os.Getenv("SUPABASE_URL")
	anon := os.Getenv("SUPABASE_ANON_KEY")
	if url == "" || anon == "" {
		WriteError(w, http.StatusServiceUnavailable, "config_ausente", "configuração do Supabase não definida")
		return
	}
	remocao := s.loginRemoval
	writeJSON(w, http.StatusOK, PublicConfig{
		SupabaseUrl:     url,
		SupabaseAnonKey: anon,
		LoginRemoval:    &remocao,
	})
}

// notImplemented responde a rota que existe no contrato mas ainda não tem
// comportamento. 501 é honesto: não finge sucesso nem devolve dado falso.
func notImplemented(w http.ResponseWriter) {
	WriteError(w, http.StatusNotImplemented, "nao_implementado", "rota publicada no contrato, sem implementação nesta etapa")
}

// Opcoes agrupa as dependências do handler HTTP.
type Opcoes struct {
	// Auth configura a validação de token.
	Auth AuthConfig
	// ReauthWindow é a janela para operações destrutivas.
	ReauthWindow time.Duration
	// HSTS só faz sentido em HTTPS; em localhost fica desligado.
	HSTS bool
}

// NewHandler monta as rotas com todas as defesas de borda.
//
// Ordem: cabeçalhos → Host/Origin → auth → idempotência.
//
// Autenticação vem **antes** da idempotência de propósito: sem token, a
// resposta é 401, sempre. Se a checagem de `Idempotency-Key` viesse primeiro,
// uma rota protegida responderia 400 antes de negar o acesso — e o cliente
// sem credencial descobriria detalhes do contrato.
func NewHandler(si ServerInterface, op Opcoes) http.Handler {
	mux := http.NewServeMux()
	HandlerWithOptions(si, StdHTTPServerOptions{
		BaseRouter: mux,
		// O padrão do gerador devolve o erro de parse com o valor enviado (R8).
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			WriteError(w, http.StatusBadRequest, "campo_invalido", "parâmetro ou cabeçalho inválido")
		},
	})
	return MontarCompleto(op.Auth, op.ReauthWindow, op.HSTS, mux)
}

// withIdempotency exige `Idempotency-Key` nas rotas que o contrato marca como
// repetíveis. Ausente é 400, não 500: é erro do cliente, e a resposta precisa
// dizer qual campo falta.
func withIdempotency(next http.Handler) http.Handler {
	// Rotas que exigem a chave, do contrato de B04a.
	exigem := map[string]bool{
		"POST /api/v1/import/legacy":        true,
		"POST /api/v1/import/legacy/commit": true,
		"GET /api/v1/privacy/export":        true,
		"DELETE /api/v1/privacy/account":    true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if exigem[r.Method+" "+r.URL.Path] {
			chave := r.Header.Get("Idempotency-Key")
			if strings.TrimSpace(chave) == "" {
				var e Error
				e.Error.Code = "campo_obrigatorio"
				e.Error.Message = "cabeçalho Idempotency-Key é obrigatório nesta operação"
				f := []struct {
					Field   string `json:"field"`
					Message string `json:"message"`
				}{{Field: "Idempotency-Key", Message: "informe uma chave única (16 a 128 caracteres)"}}
				e.Error.Fields = &f
				writeJSON(w, http.StatusBadRequest, e)
				return
			}
			if len(chave) < 16 || len(chave) > 128 {
				WriteError(w, http.StatusBadRequest, "campo_invalido",
					"Idempotency-Key precisa ter entre 16 e 128 caracteres")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// withOriginCheck recusa Host/Origin estranhos: defesa contra páginas
// abertas no navegador da mesma máquina.
func withOriginCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowedHost(r.Host) {
			WriteError(w, http.StatusForbidden, "host_invalido", "host não permitido")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !allowedOrigin(origin) {
			WriteError(w, http.StatusForbidden, "origin_invalido", "origem não permitida")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func allowedHost(host string) bool {
	h := host
	if hostOnly, _, err := net.SplitHostPort(host); err == nil {
		h = hostOnly
	}
	return h == "127.0.0.1" || h == "localhost"
}

func allowedOrigin(origin string) bool {
	rest, ok := strings.CutPrefix(origin, "http://")
	if !ok {
		return false
	}
	return allowedHost(rest)
}
