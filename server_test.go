package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// TestRedirectServer tests that the server used for http redirects
// has timeouts set, and redirects to the host given.
func TestRedirectServer(t *testing.T) {
	server := redirectServer(":80", &redirectHandler{host: "https://example.com"})

	if server.Addr != ":80" {
		t.Errorf("redirectServer got addr %q want :80", server.Addr)
	}
	if server.ReadHeaderTimeout <= 0 || server.ReadTimeout <= 0 || server.WriteTimeout <= 0 || server.IdleTimeout <= 0 {
		t.Errorf("redirectServer has a timeout which is not set: header:%s read:%s write:%s idle:%s",
			server.ReadHeaderTimeout, server.ReadTimeout, server.WriteTimeout, server.IdleTimeout)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/users/1?page=2", nil)
	server.Handler.ServeHTTP(w, r)
	location := w.Header().Get("Location")
	if w.Code != http.StatusMovedPermanently || location != "https://example.com/users/1?page=2" {
		t.Errorf("redirectServer got code:%d location:%q", w.Code, location)
	}
}

// memoryCache is an autocert.Cache which stores certs in memory
type memoryCache struct {
	mu    sync.Mutex
	certs map[string][]byte
}

func (c *memoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.certs[key]
	if !ok {
		return nil, autocert.ErrCacheMiss
	}
	return data, nil
}

func (c *memoryCache) Put(ctx context.Context, key string, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.certs[key] = data
	return nil
}

func (c *memoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.certs, key)
	return nil
}

// testCertPEM returns a self-signed cert and key for domain in the format autocert caches
func testCertPEM(t *testing.T, domain string) []byte {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("error generating key:%s", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: domain},
		DNSNames:     []string{domain},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	cert, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("error creating cert:%s", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("error encoding key:%s", err)
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert})...)
}

// TestConfiguredTLSServerProtocols tests that the server accepts the protocol used
// for tls-alpn-01 ACME challenges, which it used to refuse, and still serves http,
// and that it refuses versions of TLS before 1.2.
func TestConfiguredTLSServerProtocols(t *testing.T) {
	domain := "example.com"
	certPEM := testCertPEM(t, domain)
	manager := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(domain),
		Cache: &memoryCache{certs: map[string][]byte{
			domain:            certPEM, // the cert for the domain
			domain + "+token": certPEM, // the cert for a tls-alpn-01 challenge
		}},
	}

	s := &Server{port: 443}
	server := s.ConfiguredTLSServer(manager)
	server.ErrorLog = log.New(io.Discard, "", 0) // the handshakes we expect to fail are logged

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("error listening:%s", err)
	}
	go server.ServeTLS(listener, "", "")
	defer server.Close()

	tests := []struct {
		protos  []string
		version uint16
		want    string
		ok      bool
	}{
		{[]string{acme.ALPNProto}, 0, acme.ALPNProto, true},
		{[]string{"h2", "http/1.1"}, 0, "h2", true},
		{[]string{"http/1.1"}, 0, "http/1.1", true},
		{nil, 0, "", true},
		{[]string{"unknown"}, 0, "", false},
		{[]string{"http/1.1"}, tls.VersionTLS12, "http/1.1", true},
		{[]string{"http/1.1"}, tls.VersionTLS11, "", false},
	}

	for _, tt := range tests {
		config := &tls.Config{
			ServerName:         domain,
			InsecureSkipVerify: true, // our test cert is self-signed
			NextProtos:         tt.protos,
			MaxVersion:         tt.version,
		}
		if tt.version != 0 {
			config.MinVersion = tt.version
		}
		conn, err := tls.Dial("tcp", listener.Addr().String(), config)
		if err != nil {
			if tt.ok {
				t.Errorf("handshake with protocols:%v version:%x got error:%s", tt.protos, tt.version, err)
			}
			continue
		}
		got := conn.ConnectionState().NegotiatedProtocol
		conn.Close()
		if !tt.ok {
			t.Errorf("handshake with protocols:%v version:%x got protocol:%q want error", tt.protos, tt.version, got)
		} else if got != tt.want {
			t.Errorf("handshake with protocols:%v got protocol:%q want:%q", tt.protos, got, tt.want)
		}
	}
}
