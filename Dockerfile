# 1. Build Stage
FROM golang:1.26.0 AS builder 
# ^ Se o erro persistir, mude para 1.26.0 aqui

WORKDIR /app

# Força o Go a baixar as dependências mesmo se a versão local for diferente
ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o crud .

# 2. Final Stage
FROM alpine:3.19 AS runner

RUN adduser -D martineoficial
WORKDIR /app

COPY --from=builder /app/crud .
# Copie também o seu arquivo .env se for rodar o container puro
# COPY --from=builder /app/.env . 

RUN chown -R martineoficial:martineoficial /app && \
    chmod +x /app/crud

EXPOSE 8080
USER martineoficial

CMD [ "./crud" ]