FROM golang:1.26.4 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/todo ./cmd/app

FROM scratch
WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/todo /app/todo
COPY --from=builder /app/web /app/web
EXPOSE 7540
ENV TODO_PORT=7540 TODO_PASSWORD=100500 TODO_DBFILE=/app/scheduler.db SCHEDULER_DBFILE=/app/scheduler.db
ENTRYPOINT ["/app/todo"]