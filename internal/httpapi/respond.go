package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// writeJSON responde JSON com status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError responde no formato único de erro do contrato.
func WriteError(w http.ResponseWriter, status int, code, msg string) {
	var e Error
	e.Error.Code = code
	e.Error.Message = msg
	writeJSON(w, status, e)
}

// codigoCorpoInvalido é o único lugar do pacote com o literal: o teste-guarda
// em corpo_invalido_test.go recusa o código repetido fora daqui.
const codigoCorpoInvalido = "corpo_invalido"

// responderCorpoInvalido loga o erro do decoder no servidor e responde 400 com
// mensagem fixa. O texto do decoder (err.Error()) nunca vai para o cliente.
func responderCorpoInvalido(w http.ResponseWriter, r *http.Request, err error) {
	slog.Warn("corpo JSON inválido",
		slog.String("metodo", r.Method),
		slog.String("rota", r.URL.Path),
		slog.String("erro", err.Error()),
	)
	WriteError(w, http.StatusBadRequest, codigoCorpoInvalido, "corpo JSON inválido")
}

// WriteErrorComCampos responde erro com a lista de campos inválidos.
//
// O tipo do campo vem do código gerado do contrato; por isso montamos o valor
// no formato que ele espera em vez de inventar um tipo paralelo.
func WriteErrorComCampos(w http.ResponseWriter, status int, code, msg string, campos []struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}) {
	var e Error
	e.Error.Code = code
	e.Error.Message = msg
	e.Error.Fields = &campos
	writeJSON(w, status, e)
}

// CampoInvalido diz qual campo falhou e por quê.
type CampoInvalido struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// DecodificarCorpo lê JSON com as regras de borda:
//
//   - limite de tamanho (1 MiB por padrão): corpo enorme não consome memória;
//   - campo desconhecido é recusado, não ignorado: isso fecha a porta do
//     mass assignment, em que o cliente manda `userId` e o servidor descarta
//     em silêncio;
//   - erro de sintaxe vira 400 com mensagem clara, não 500.
func DecodificarCorpo(r *http.Request, destino any, limite int64) error {
	if limite <= 0 {
		limite = 1 << 20
	}
	r.Body = http.MaxBytesReader(nil, r.Body, limite)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	// Recusa conteúdo extra depois do objeto: `{}` seguido de `{"x":1}` não
	// pode passar como um objeto só.
	if dec.More() {
		return ErrCorpoComLixo
	}
	return nil
}

// ErrCorpoComLixo indica conteúdo depois do JSON.
var ErrCorpoComLixo = erroCorpoComLixo{}

type erroCorpoComLixo struct{}

func (erroCorpoComLixo) Error() string { return "conteúdo extra depois do JSON" }

// time e http ficam referenciados para os helpers abaixo.
var _ = time.Now
