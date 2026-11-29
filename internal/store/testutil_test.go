package store_test

import (
	"crypto/tls"
	"net"
	"time"
)

// tlsDialInseguro abre uma conexão TLS sem validar, só para ler o certificado
// que o servidor de teste apresenta. Nunca usado em produção.
func tlsDialInseguro(host, port string) (*tls.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", host+":"+port, &tls.Config{
		// Teste: o objetivo é capturar o certificado autoassinado do container.
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	})
	if err != nil {
		return nil, err
	}
	return conn, nil
}
