FROM --platform=$BUILDPLATFORM golang:1.27 AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

# first download dependencies
COPY go.mod go.sum ./
RUN go mod download

# then copy source code
COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /smtprelay ./cmd/smtprelay


# The final image holds the binary and the CA certificates it needs to verify the remote SMTP server, nothing else.
FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /smtprelay /smtprelay

USER 65534:65534

EXPOSE 25

ENTRYPOINT ["/smtprelay"]
