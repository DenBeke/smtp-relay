package main

import (
	log "github.com/sirupsen/logrus"

	smtprelay "github.com/DenBeke/smtp-relay"
)

func main() {

	config := smtprelay.BuildConfigFromEnv()

	level, err := log.ParseLevel(config.LogLevel)
	if err != nil {
		log.Fatalf("LOG_LEVEL is not valid: %v", err)
	}
	log.SetLevel(level)

	SMTPRelay, err := smtprelay.New(config)
	if err != nil {
		log.Fatalf("couldn't create SMTP Relay instance: %v", err)
	}

	SMTPRelay.Serve()

}
