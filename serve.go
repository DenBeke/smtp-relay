package smtprelay

import (
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/evalphobia/logrus_sentry"
	"github.com/gopistolet/smtp/mta"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
)

// Serve runs the actual SMTP server and handles all the mails
func (r *SMTPRelay) Serve() {

	// Validate config
	err := r.config.Validate()
	if err != nil {
		log.Fatalf("Config file is not valid: %v", err)
	}

	// Error logging with Sentry
	if r.config.SentryDSN != "" {
		hook, err := logrus_sentry.NewSentryHook(r.config.SentryDSN, []logrus.Level{
			logrus.PanicLevel,
			logrus.FatalLevel,
			logrus.ErrorLevel,
		})

		if err == nil {
			hook.StacktraceConfiguration.Enable = true
			log.AddHook(hook)
		} else {
			log.Errorf("couldn't set up Sentry: %v", err)
		}

		defer func() {
			if err := recover(); err != nil {
				log.WithField("stacktrace", string(debug.Stack())).Fatalf("panic: %s", err)
			}
		}()
	}

	// Never log the config itself: it holds the remote SMTP password.
	log.WithField("config", fmt.Sprintf("%+v", r.config.Redacted())).Println("Starting SMTP Relay ✉️")

	if r.config.HandleAsync {
		log.Warnln("Async mail handling is enabled. Mails might 'disappear' silently on crashes or errors.")
	}
	if r.config.RemoteSMTP.DisableTLS {
		log.Warnln("TLS to the remote SMTP server is disabled: mails and the login are sent unencrypted.")
	}

	// Configure and start GoPistolet SMTP server
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)

	// create new MTA with SMTP config and SMTP Relay as the email handler
	mta := mta.NewDefault(r.mtaConfig(), r)
	go func() {
		<-sigc
		mta.Stop()
	}()
	err = mta.ListenAndServe()
	if err != nil {
		log.Fatalln(err)
	}
}

// mtaConfig translates the SMTP part of the config for the GoPistolet SMTP server.
func (r *SMTPRelay) mtaConfig() mta.Config {
	ip := r.config.SMTP.Host
	if ip == "0.0.0.0" {
		// all interfaces, IPv6 included
		ip = ""
	}
	return mta.Config{
		Hostname: "localhost",
		Ip:       ip,
		Port:     uint32(r.config.SMTP.Port),
	}
}
