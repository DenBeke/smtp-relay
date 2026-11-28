# SMTP Relay

SMTP Relay is a very simple SMTP server that will relay all incoming emails to a remote mail service.  
I use as a single entrypoint to relay all mails from my Docker containers to Mailgun.

[![Build Status](https://app.travis-ci.com/DenBeke/smtp-relay.svg?branch=master)](https://app.travis-ci.com/DenBeke/smtp-relay)
[![Go Report Card](https://goreportcard.com/badge/github.com/DenBeke/smtp-relay)](https://goreportcard.com/report/github.com/DenBeke/smtp-relay)
[![Docker Image Size (latest by date)](https://img.shields.io/docker/image-size/denbeke/smtp-relay?sort=date)](https://hub.docker.com/r/denbeke/smtp-relay)


## Usage (Docker)

### Docker-compose

The easiest way to run SMTP Relay is with docker-compose.
Edit the `.env` file with your settings,  download the [docker-compose.yml](./docker-compose.yml) file and run it with:

```bash
docker-compose up -d
```


### Docker run

If you don't want to use Docker compose, you can always run the command manually:

```bash
docker run -it\
    -e REMOTE_SMTP_HOST=${REMOTE_SMTP_HOST} \
    -e REMOTE_SMTP_PORT=${REMOTE_SMTP_PORT} \
    -e REMOTE_SMTP_DISABLE_TLS=${REMOTE_SMTP_DISABLE_TLS} \
    -e REMOTE_SMTP_USER=${REMOTE_SMTP_USER} \
    -e REMOTE_SMTP_PASSWORD=${REMOTE_SMTP_PASSWORD} \
    -p 25:25 \
    denbeke/smtp-relay
```



## Settings

All settings are environment variables.

| Variable | Default | Meaning |
|---|---|---|
| `REMOTE_SMTP_HOST` | (required) | The mail service that receives all mails |
| `REMOTE_SMTP_PORT` | (required) | Its port, usually 587 |
| `REMOTE_SMTP_USER` | | Login at the mail service; no login is attempted when empty |
| `REMOTE_SMTP_PASSWORD` | | Password for that login |
| `REMOTE_SMTP_DISABLE_TLS` | `0` | `1` sends mails and the login unencrypted. With `0` the mail service must offer STARTTLS with a valid certificate, otherwise nothing is sent |
| `SMTP_HOST` | `0.0.0.0` | Address to listen on |
| `SMTP_PORT` | `25` | Port to listen on |
| `LOG_LEVEL` | `info` | `debug` logs every SMTP command |
| `HANDLE_ASYNC` | `0` | `1` answers the client before the mail is relayed; a mail that cannot be relayed is then lost silently |
| `SENTRY_DSN` | | Report errors to Sentry |

SMTP Relay accepts mail from everybody who can connect to it and asks for no login: only expose it to hosts you trust.
There is no queue: when the mail service cannot be reached the client gets an error and has to try again itself.

The Docker image runs as an unprivileged user (65534).


## Usage (binary)

Download the latest SMTP Relay from the [releases page](https://github.com/DenBeke/smtprelay/releases).

Configure your settings in the `.env` and run the SMTP Relay with:

```bash
./smtprelay
```


## Development

Run it manually with Go:

```bash
go run ./cmd/smtprelay
```

Run the tests:

```bash
go test ./...
```

To test the email functionality, you can send the `test.txt` SMTP mail with a tool like netcat:

```bash
nc localhost 25 -i 1 < mail.txt
```


## Acknowledgments

- [gopistolet/smtp](https://github.com/gopistolet/smtp)
- [sirupsen/logrus](https://github.com/sirupsen/logrus)
- [evalphobia/logrus_sentry](https://github.com/evalphobia/logrus_sentry)
- [emersion/go-smtp](https://github.com/emersion/go-smtp)



## Author

[Mathias Beke](https://denbeke.be)

