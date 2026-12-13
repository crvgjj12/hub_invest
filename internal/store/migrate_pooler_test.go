package store

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

func TestOpenSQLComTLSPooler(t *testing.T) {
	const poolerHost = "aws-0-sa-east-1.pooler.supabase.com"
	caPEM, srvCert := gerarCertificadosPooler(t, poolerHost)
	outraCA, _ := gerarCertificadosPooler(t, "outro.example.com")

	addr, fechar := iniciarMockPostgresTLS(t, srvCert)
	defer fechar()

	t.Run("sem aceitar-pooler recusa pg_stat_ssl false", func(t *testing.T) {
		_, hostPort, _ := net.SplitHostPort(addr)
		dsn := "postgres://u:s@127.0.0.1:" + hostPort + "/hub?sslmode=verify-full"
		_, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      caPEM,
		})
		if limpar != nil {
			limpar()
		}
		if !errors.Is(err, ErrTLSRequired) {
			t.Fatalf("erro = %v, quer ErrTLSRequired", err)
		}
	})

	t.Run("com aceitar-pooler e host comum recusa", func(t *testing.T) {
		_, hostPort, _ := net.SplitHostPort(addr)
		dsn := "postgres://u:s@127.0.0.1:" + hostPort + "/hub?sslmode=verify-full"
		_, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      caPEM,
			AceitarPooler:    true,
		})
		if limpar != nil {
			limpar()
		}
		if err == nil || !strings.Contains(err.Error(), ".pooler.supabase.com") {
			t.Fatalf("esperava recusa de host comum, veio: %v", err)
		}
	})

	t.Run("com aceitar-pooler e sslmode diferente de verify-full recusa", func(t *testing.T) {
		dsn := "postgres://u:s@" + poolerHost + ":5432/hub?sslmode=verify-ca"
		_, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      caPEM,
			AceitarPooler:    true,
		})
		if limpar != nil {
			limpar()
		}
		if !errors.Is(err, ErrTLSRequired) {
			t.Fatalf("erro = %v, quer ErrTLSRequired", err)
		}
	})

	t.Run("com aceitar-pooler e porta 6543 recusa", func(t *testing.T) {
		dsn := "postgres://u:s@" + poolerHost + ":6543/hub?sslmode=verify-full"
		_, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      caPEM,
			AceitarPooler:    true,
		})
		if limpar != nil {
			limpar()
		}
		if err == nil || !strings.Contains(err.Error(), "6543") {
			t.Fatalf("esperava recusa da porta 6543, veio: %v", err)
		}
	})

	t.Run("com aceitar-pooler e CA errada recusa", func(t *testing.T) {
		orig := dialPoolerFunc
		dialPoolerFunc = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		}
		t.Cleanup(func() { dialPoolerFunc = orig })

		dsn := "postgres://u:s@" + poolerHost + ":5432/hub?sslmode=verify-full"
		_, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      outraCA,
			AceitarPooler:    true,
		})
		if limpar != nil {
			limpar()
		}
		if err == nil {
			t.Fatal("aceitou CA errada")
		}
	})

	t.Run("caso feliz com servidor TLS local e host pooler", func(t *testing.T) {
		orig := dialPoolerFunc
		dialPoolerFunc = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		}
		t.Cleanup(func() { dialPoolerFunc = orig })

		dsn := "postgres://u:s@" + poolerHost + ":5432/hub?sslmode=verify-full"
		db, limpar, err := openSQLComTLS(context.Background(), Config{
			ConnectionString: dsn,
			RootCertPEM:      caPEM,
			AceitarPooler:    true,
		})
		if err != nil {
			t.Fatalf("caso feliz falhou: %v", err)
		}
		defer limpar()
		defer db.Close()
	})
}

func gerarCertificadosPooler(t *testing.T, dnsName string) ([]byte, tls.Certificate) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "pooler-test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})

	srvKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	srvTpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: dnsName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{dnsName},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	srvDER, err := x509.CreateCertificate(rand.Reader, srvTpl, caCert, &srvKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	srvKeyDER, err := x509.MarshalECPrivateKey(srvKey)
	if err != nil {
		t.Fatal(err)
	}
	srvCertPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srvDER})
	srvKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: srvKeyDER})
	pair, err := tls.X509KeyPair(srvCertPEM, srvKeyPEM)
	if err != nil {
		t.Fatal(err)
	}
	return caPEM, pair
}

func iniciarMockPostgresTLS(t *testing.T, cert tls.Certificate) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tlsCfg := &tls.Config{Certificates: []tls.Certificate{cert}}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go atenderMockPostgres(conn, tlsCfg)
		}
	}()

	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

func atenderMockPostgres(raw net.Conn, tlsCfg *tls.Config) {
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(5 * time.Second))

	// 1. Ler SSLRequest (8 bytes)
	var hdr [8]byte
	if _, err := io.ReadFull(raw, hdr[:]); err != nil {
		return
	}
	if binary.BigEndian.Uint32(hdr[4:8]) != 80877103 {
		return
	}
	if _, err := raw.Write([]byte{'S'}); err != nil {
		return
	}

	// 2. Handshake TLS
	tc := tls.Server(raw, tlsCfg)
	if err := tc.Handshake(); err != nil {
		return
	}
	defer tc.Close()

	// 3. Ler StartupMessage
	var lenBuf [4]byte
	if _, err := io.ReadFull(tc, lenBuf[:]); err != nil {
		return
	}
	msgLen := int(binary.BigEndian.Uint32(lenBuf[:]))
	if msgLen < 4 || msgLen > 4096 {
		return
	}
	payload := make([]byte, msgLen-4)
	if _, err := io.ReadFull(tc, payload); err != nil {
		return
	}

	// 4. AuthenticationOk + ParameterStatus + ReadyForQuery
	var out []byte
	out = append(out, 'R', 0, 0, 0, 8, 0, 0, 0, 0)
	out = appendParamStatus(out, "server_version", "16.0")
	out = appendParamStatus(out, "client_encoding", "UTF8")
	out = append(out, 'Z', 0, 0, 0, 5, 'I')
	if _, err := tc.Write(out); err != nil {
		return
	}

	// 5. Loop simples de mensagens até Terminate ('X') ou EOF
	for {
		var tag [1]byte
		if _, err := io.ReadFull(tc, tag[:]); err != nil {
			return
		}
		if tag[0] == 'X' {
			return
		}
		if _, err := io.ReadFull(tc, lenBuf[:]); err != nil {
			return
		}
		l := int(binary.BigEndian.Uint32(lenBuf[:]))
		if l < 4 || l > 65536 {
			return
		}
		body := make([]byte, l-4)
		if _, err := io.ReadFull(tc, body); err != nil {
			return
		}

		switch tag[0] {
		case 'Q':
			// Responde SELECT false (simula pg_stat_ssl = false).
			if err := escreverRespostaBoolFalse(tc); err != nil {
				return
			}
		case 'P':
			// ParseComplete ('1')
			_, _ = tc.Write([]byte{'1', 0, 0, 0, 4})
		case 'B':
			// BindComplete ('2')
			_, _ = tc.Write([]byte{'2', 0, 0, 0, 4})
		case 'D':
			// RowDescription para bool
			_, _ = tc.Write(rowDescBool())
		case 'E':
			// DataRow ("f") + CommandComplete ("SELECT 1")
			_, _ = tc.Write(dataRowFalse())
			_, _ = tc.Write(cmdComplete("SELECT 1"))
		case 'S':
			// ReadyForQuery ('I')
			_, _ = tc.Write([]byte{'Z', 0, 0, 0, 5, 'I'})
		}
	}
}

func appendParamStatus(dst []byte, k, v string) []byte {
	n := 4 + len(k) + 1 + len(v) + 1
	dst = append(dst, 'S')
	dst = binary.BigEndian.AppendUint32(dst, uint32(n))
	dst = append(dst, k...)
	dst = append(dst, 0)
	dst = append(dst, v...)
	dst = append(dst, 0)
	return dst
}

func rowDescBool() []byte {
	name := "coalesce\x00"
	// 2 (num cols) + len(name) + 4(tableOID) + 2(attr) + 4(typeOID=16) + 2(size=1) + 4(mod=-1) + 2(fmt=0)
	n := 4 + 2 + len(name) + 4 + 2 + 4 + 2 + 4 + 2
	b := make([]byte, 0, n+1)
	b = append(b, 'T')
	b = binary.BigEndian.AppendUint32(b, uint32(n))
	b = binary.BigEndian.AppendUint16(b, 1)
	b = append(b, name...)
	b = binary.BigEndian.AppendUint32(b, 0)
	b = binary.BigEndian.AppendUint16(b, 0)
	b = binary.BigEndian.AppendUint32(b, 16) // bool OID
	b = binary.BigEndian.AppendUint16(b, 1)
	b = binary.BigEndian.AppendUint32(b, 0xffffffff)
	b = binary.BigEndian.AppendUint16(b, 0) // text format
	return b
}

func dataRowFalse() []byte {
	b := make([]byte, 0, 12)
	b = append(b, 'D')
	b = binary.BigEndian.AppendUint32(b, 4+2+4+1)
	b = binary.BigEndian.AppendUint16(b, 1)
	b = binary.BigEndian.AppendUint32(b, 1)
	b = append(b, 'f')
	return b
}

func cmdComplete(tag string) []byte {
	n := 4 + len(tag) + 1
	b := make([]byte, 0, n+1)
	b = append(b, 'C')
	b = binary.BigEndian.AppendUint32(b, uint32(n))
	b = append(b, tag...)
	b = append(b, 0)
	return b
}

func escreverRespostaBoolFalse(w io.Writer) error {
	var out []byte
	out = append(out, rowDescBool()...)
	out = append(out, dataRowFalse()...)
	out = append(out, cmdComplete("SELECT 1")...)
	out = append(out, 'Z', 0, 0, 0, 5, 'I')
	_, err := w.Write(out)
	return err
}
