FROM golang:1.24 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
    -o /out/linearWebhook ./cmd/linearWebhook

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 appuser
WORKDIR /app

COPY --from=builder /out/linearWebhook /app/linearWebhook

EXPOSE 8080
USER appuser
ENTRYPOINT ["/app/linearWebhook"]
