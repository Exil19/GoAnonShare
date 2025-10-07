FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/app

FROM alpine:latest

WORKDIR /

RUN mkdir /files /logs

COPY --from=builder /app/server /server

COPY --from=builder /app/.env ./

EXPOSE 8080

CMD ["/server"]
