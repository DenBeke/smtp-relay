package smtprelay

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-sasl"
	gosmtp "github.com/emersion/go-smtp"
	"github.com/gopistolet/smtp/smtp"
)

// upstream is a fake remote SMTP server that records what it receives.
type upstream struct {
	mu       sync.Mutex
	logins   []string // "user:password"
	messages []message
}

type message struct {
	from string
	to   []string
	data string
}

type session struct {
	up  *upstream
	msg message
}

func (s *session) AuthMechanisms() []string { return []string{sasl.Plain} }

func (s *session) Auth(mech string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(identity, username, password string) error {
		s.up.mu.Lock()
		defer s.up.mu.Unlock()
		s.up.logins = append(s.up.logins, username+":"+password)
		return nil
	}), nil
}

func (s *session) Mail(from string, _ *gosmtp.MailOptions) error { s.msg.from = from; return nil }
func (s *session) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	s.msg.to = append(s.msg.to, to)
	return nil
}
func (s *session) Data(r io.Reader) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.msg.data = string(b)
	s.up.mu.Lock()
	defer s.up.mu.Unlock()
	s.up.messages = append(s.up.messages, s.msg)
	return nil
}
func (s *session) Reset()        { s.msg = message{} }
func (s *session) Logout() error { return nil }

// startUpstream starts the fake server on a free local port. With a TLS config it offers STARTTLS.
func startUpstream(t *testing.T, tlsConfig *tls.Config) (*upstream, int) {
	t.Helper()
	up := &upstream{}
	server := gosmtp.NewServer(gosmtp.BackendFunc(func(_ *gosmtp.Conn) (gosmtp.Session, error) {
		return &session{up: up}, nil
	}))
	server.Domain = "localhost"
	server.AllowInsecureAuth = true
	server.TLSConfig = tlsConfig
	server.ReadTimeout = 5 * time.Second
	server.WriteTimeout = 5 * time.Second

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("couldn't listen: %v", err)
	}
	go server.Serve(ln)
	t.Cleanup(func() { server.Close() })
	return up, ln.Addr().(*net.TCPAddr).Port
}

func relayTo(port int, disableTLS bool) *SMTPRelay {
	config := &Config{}
	config.RemoteSMTP.Host = "127.0.0.1"
	config.RemoteSMTP.Port = port
	config.RemoteSMTP.User = "relay-user"
	config.RemoteSMTP.Password = "relay-secret"
	config.RemoteSMTP.DisableTLS = disableTLS
	return &SMTPRelay{config: config}
}

func mail() *smtp.State {
	return &smtp.State{
		From: &smtp.MailAddress{Address: "sender@example.org"},
		To:   []*smtp.MailAddress{{Address: "one@example.net"}, {Address: "two@example.net"}},
		Data: []byte("Subject: test\r\n\r\nhello\r\n"),
	}
}

func selfSigned(t *testing.T) *tls.Config {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
}

func TestRelaysMailWithLogin(t *testing.T) {
	up, port := startUpstream(t, nil)

	if err := relayTo(port, true).Handle(mail()); err != nil {
		t.Fatalf("relaying failed: %v", err)
	}

	up.mu.Lock()
	defer up.mu.Unlock()
	if len(up.logins) != 1 || up.logins[0] != "relay-user:relay-secret" {
		t.Errorf("expected one login with the configured user, got %d", len(up.logins))
	}
	if len(up.messages) != 1 {
		t.Fatalf("expected one message at the remote server, got %d", len(up.messages))
	}
	got := up.messages[0]
	if got.from != "sender@example.org" || strings.Join(got.to, ",") != "one@example.net,two@example.net" {
		t.Errorf("envelope changed: from %q to %q", got.from, got.to)
	}
	if !strings.Contains(got.data, "hello") {
		t.Errorf("message body changed: %q", got.data)
	}
}

func TestNoLoginWithoutUser(t *testing.T) {
	up, port := startUpstream(t, nil)
	relay := relayTo(port, true)
	relay.config.RemoteSMTP.User = ""
	relay.config.RemoteSMTP.Password = ""

	if err := relay.Handle(mail()); err != nil {
		t.Fatalf("relaying failed: %v", err)
	}

	up.mu.Lock()
	defer up.mu.Unlock()
	if len(up.logins) != 0 || len(up.messages) != 1 {
		t.Errorf("expected no login and one message, got %d logins and %d messages", len(up.logins), len(up.messages))
	}
}

// A remote server that does not offer STARTTLS must not get the password or the mail when TLS is required.
func TestRefusesServerWithoutTLS(t *testing.T) {
	up, port := startUpstream(t, nil)

	if err := relayTo(port, false).Handle(mail()); err == nil {
		t.Fatal("expected an error: the remote server offers no STARTTLS")
	}

	up.mu.Lock()
	defer up.mu.Unlock()
	if len(up.logins) != 0 || len(up.messages) != 0 {
		t.Errorf("nothing may be sent without TLS, got %d logins and %d messages", len(up.logins), len(up.messages))
	}
}

// A certificate that cannot be verified must stop the relay before the login.
func TestRefusesUntrustedCertificate(t *testing.T) {
	up, port := startUpstream(t, selfSigned(t))

	err := relayTo(port, false).Handle(mail())
	if err == nil {
		t.Fatal("expected an error: the certificate of the remote server is self-signed")
	}

	up.mu.Lock()
	defer up.mu.Unlock()
	if len(up.logins) != 0 || len(up.messages) != 0 {
		t.Errorf("nothing may be sent to an unverified server, got %d logins and %d messages", len(up.logins), len(up.messages))
	}
}

func TestErrorWhenRemoteIsDown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	if err := relayTo(port, true).Handle(mail()); err == nil {
		t.Fatal("expected an error: nothing listens on the remote port")
	}
}

func TestRedactedConfigHidesSecrets(t *testing.T) {
	config := &Config{SentryDSN: "https://key@sentry.example/1"}
	config.RemoteSMTP.User = "relay-user"
	config.RemoteSMTP.Password = "relay-secret"

	printed := fmt.Sprintf("%+v", config.Redacted())
	if strings.Contains(printed, "relay-secret") || strings.Contains(printed, "key@sentry") {
		t.Errorf("secrets in the printed config: %s", printed)
	}
	if !strings.Contains(printed, "relay-user") {
		t.Errorf("the user name should still be printed: %s", printed)
	}
	if config.RemoteSMTP.Password != "relay-secret" {
		t.Error("Redacted must not change the config itself")
	}
}

func TestListenAddress(t *testing.T) {
	config := &Config{}
	config.SMTP.Host = "0.0.0.0"
	config.SMTP.Port = 2525
	got := (&SMTPRelay{config: config}).mtaConfig()
	if got.Ip != "" || got.Port != 2525 {
		t.Errorf("0.0.0.0:2525 should listen on all interfaces, port 2525; got %q:%d", got.Ip, got.Port)
	}

	config.SMTP.Host = "127.0.0.1"
	got = (&SMTPRelay{config: config}).mtaConfig()
	if got.Ip != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1, got %q", got.Ip)
	}
}
