# ---------- STAGE 1: build ----------
FROM golang:1.22-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

# Copia dependências primeiro (melhor cache)
COPY go.mod go.sum ./
RUN go mod download

# Copia o código
COPY . .

# Build da aplicação
RUN go build -o api ./cmd/api

# ---------- STAGE 2: runtime ----------
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copia o binário
COPY --from=builder /app/api .

# Porta da API
EXPOSE 9000

# Usuário não-root (segurança)
USER nonroot:nonroot

# Start da API
CMD ["./api"]
