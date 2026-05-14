# Estágio 1: Build
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o convert main.go

# Estágio 2: Execução (Imagem Final Leve)
FROM alpine:latest
WORKDIR /root/
# Copia o binário e o JSON do estágio de build
COPY --from=builder /app/convert .
COPY --from=builder /app/rates.json .

# Define como o binário será chamado
ENTRYPOINT ["./convert"]
