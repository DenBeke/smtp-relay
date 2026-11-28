package smtprelay

import (
	"fmt"
	"os"
	"strconv"
)

var (
	defaultMetricsAddress = ":9090"
	// The address to listen on. Empty or 0.0.0.0 means all interfaces, which is also what versions before 2026
	// did whatever SMTP_HOST said.
	defaultSMTPHost = "0.0.0.0"
	defaultSMTPPort = "25"
	defaultLogLevel = "info"
)

// Config contains all the config for serving SMTP Relay
type Config struct {
	MetricsAddress string
	AccessLog      bool
	HandleAsync    bool
	SentryDSN      string
	// LogLevel is a logrus level name: debug logs every SMTP command, info one or two lines per mail.
	LogLevel string

	// SMTP server config for SMTP Relay
	SMTP struct {
		Host string
		Port int
	}

	// Remote SMTP to which emails will be relayed
	RemoteSMTP struct {
		Host       string
		Port       int
		User       string
		Password   string
		DisableTLS bool
	}
}

// BuildConfigFromEnv populates a config from env variables
func BuildConfigFromEnv() *Config {
	config := &Config{}

	// SMTP Relay SMTP settings
	config.SMTP.Host = getEnv("SMTP_HOST", defaultSMTPHost)

	port, err := strconv.Atoi(getEnv("SMTP_PORT", defaultSMTPPort))
	if err != nil {
		config.SMTP.Port = 0
	} else {
		config.SMTP.Port = port
	}

	// Remote SMTP server settings
	config.RemoteSMTP.Host = getEnv("REMOTE_SMTP_HOST", "")

	port, err = strconv.Atoi(getEnv("REMOTE_SMTP_PORT", "0"))
	if err != nil {
		config.RemoteSMTP.Port = 0
	} else {
		config.RemoteSMTP.Port = port
	}

	config.RemoteSMTP.User = getEnv("REMOTE_SMTP_USER", "")
	config.RemoteSMTP.Password = getEnv("REMOTE_SMTP_PASSWORD", "")
	if getEnv("REMOTE_SMTP_DISABLE_TLS", "0") == "1" {
		config.RemoteSMTP.DisableTLS = true
	}

	// Access log
	accessLog := getEnv("ACCESS_LOG", "1")
	if accessLog == "0" {
		config.AccessLog = false
	} else {
		config.AccessLog = true
	}

	// Handle Async
	handleAsync := getEnv("HANDLE_ASYNC", "0")
	if handleAsync == "1" {
		config.HandleAsync = true
	} else {
		config.HandleAsync = false
	}

	// Metrics
	config.MetricsAddress = getEnv("METRICS_ADDRESS", defaultMetricsAddress)

	// Sentry DSN
	config.SentryDSN = getEnv("SENTRY_DSN", "")

	// Log level
	config.LogLevel = getEnv("LOG_LEVEL", defaultLogLevel)

	return config
}

// redacted is what gets printed for a secret that is set.
const redacted = "[redacted]"

// Redacted returns a copy of the config that is safe to log: the remote SMTP password and the Sentry DSN (which
// contains a key) are replaced when they are set.
func (config *Config) Redacted() Config {
	c := *config
	if c.RemoteSMTP.Password != "" {
		c.RemoteSMTP.Password = redacted
	}
	if c.SentryDSN != "" {
		c.SentryDSN = redacted
	}
	return c
}

// Validate validates whether all config is set and valid
func (config *Config) Validate() error {

	// SMTP config
	if config.SMTP.Port <= 0 || config.SMTP.Port > 65535 {
		return fmt.Errorf("SMTP_PORT must be a port number")
	}

	// Remote SMTP config
	if config.RemoteSMTP.Host == "" {
		return fmt.Errorf("REMOTE_SMTP_HOST must be set")
	}
	if config.RemoteSMTP.Port == 0 {
		return fmt.Errorf("REMOTE_SMTP_PORT must be set")
	}

	// Metrics
	if config.MetricsAddress == "" {
		return fmt.Errorf("METRICS_ADDRESS cannot be empty")
	}

	return nil
}

// getEnv gets the env variable with the given key if the key exists
// else it falls back to the fallback value
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		return fallback
	}
	return value
}
