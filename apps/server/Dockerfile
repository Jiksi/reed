FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY apps/server/go.mod apps/server/go.sum ./
RUN go mod download

COPY apps/server ./
COPY package.json /tmp/package.json
ARG REED_VERSION=""
RUN version="${REED_VERSION:-$(sed -n 's/^  "version": *"\([^"]*\)".*/\1/p' /tmp/package.json | head -n 1)}" \
  && version="${version:-0.0.0-dev}" \
  && CGO_ENABLED=0 go build -tags timetzdata -trimpath \
    -ldflags="-s -w -X github.com/Jiksi/reed/apps/server/internal/version.Version=${version}" \
    -o /out/reed ./cmd/reed \
  && /out/reed version

FROM alpine:latest
RUN mkdir -p /app/data

WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/reed /usr/local/bin/reed

ENV TZ=UTC
ENTRYPOINT ["/usr/local/bin/reed"]
CMD ["run", "-config", "/app/config.yaml"]
