FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/redirect-service ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/redirect-service /redirect-service
EXPOSE 8081
ENTRYPOINT ["/redirect-service"]
