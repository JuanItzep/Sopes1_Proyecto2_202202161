FROM golang:1.24.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o go-grpc-server-kafka main.go

FROM scratch

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/go-grpc-server-kafka .

EXPOSE 50051

CMD ["./go-grpc-server-kafka"]

# docker build -f Dockerfile -t go-grpc-server-kafka .