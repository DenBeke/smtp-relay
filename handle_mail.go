package smtprelay

import (
	"bytes"
	"fmt"
	"net"
	"runtime/debug"
	"strconv"

	"github.com/emersion/go-sasl"
	gosmtp "github.com/emersion/go-smtp"
	"github.com/gopistolet/smtp/smtp"
	log "github.com/sirupsen/logrus"
)

// Handle implements the GoPistolet SMTP Handler interface
func (r *SMTPRelay) Handle(s *smtp.State) error {

	if r.config.HandleAsync {
		log.Debugln("handling incoming mail async")
		state := *s
		go func() {
			err := r.handleMail(&state)
			if err != nil {
				log.Errorf("couldn't handle incoming mail: %v", err)
			}
		}()
	} else {
		log.Debugln("handling incoming mail sync")
		err := r.handleMail(s)
		if err != nil {
			log.Errorf("couldn't handle incoming mail: %v", err)
			return err
		}
	}

	return nil

}

func (r *SMTPRelay) handleMail(s *smtp.State) error {

	// Recover from panics
	if r.config.SentryDSN != "" {
		defer func() {
			if err := recover(); err != nil {
				log.WithField("stacktrace", string(debug.Stack())).Fatalf("panic: %s", err)
			}
		}()
	}

	if s.From == nil {
		return fmt.Errorf("mail without a sender")
	}
	from := s.From.Address
	to := make([]string, 0, len(s.To))
	for _, address := range s.To {
		to = append(to, address.Address)
	}

	err := r.send(from, to, s.Data)
	if err != nil {
		return fmt.Errorf("couldn't send email: %w", err)
	}

	log.WithFields(log.Fields{"from": from, "recipients": len(to), "bytes": len(s.Data)}).Println("Relayed email to the remote SMTP server.")

	return nil
}

// send delivers one mail to the remote SMTP server.
//
// Unless TLS is disabled in the config, the connection must be upgraded with STARTTLS and the server's
// certificate must be valid for its hostname, before the login or the mail is sent. Versions before 2026 used
// TLS only when the server offered it, so anybody on the path could strip the offer and read the password.
func (r *SMTPRelay) send(from string, to []string, data []byte) error {
	addr := net.JoinHostPort(r.config.RemoteSMTP.Host, strconv.Itoa(r.config.RemoteSMTP.Port))

	var (
		client *gosmtp.Client
		err    error
	)
	if r.config.RemoteSMTP.DisableTLS {
		client, err = gosmtp.Dial(addr)
	} else {
		client, err = gosmtp.DialStartTLS(addr, nil)
	}
	if err != nil {
		return fmt.Errorf("couldn't connect to %s: %w", addr, err)
	}
	defer client.Close()

	if r.config.RemoteSMTP.User != "" {
		auth := sasl.NewPlainClient("", r.config.RemoteSMTP.User, r.config.RemoteSMTP.Password)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("login at %s failed: %w", addr, err)
		}
	}

	if err := client.SendMail(from, to, bytes.NewReader(data)); err != nil {
		return err
	}

	// The mail is accepted at this point; a failing QUIT does not change that.
	if err := client.Quit(); err != nil {
		log.Debugf("QUIT failed: %v", err)
	}
	return nil
}
