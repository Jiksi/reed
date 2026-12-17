FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/reed ./cmd/reed

FROM alpine:latest
RUN mkdir -p /app/data

WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/reed /usr/local/bin/reed

ENV TZ=UTC
ENTRYPOINT ["/usr/local/bin/reed"]
CMD ["run", "-config", "/app/config.yaml"]
