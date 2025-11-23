FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download


COPY . .


RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest


RUN go build -o pr-reviewer ./cmd/app/main.go


FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY --from=builder /app/pr-reviewer .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080


CMD ["./pr-reviewer"]
