FROM golang:1.24.2 AS builder

WORKDIR /app

COPY . .

RUN go mod tidy && go build -o scheduler .

FROM ubuntu:latest

RUN apt-get update && apt-get install -y ca-certificates sqlite3 && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/scheduler .
COPY --from=builder /app/web ./web

EXPOSE 7540

ENV TODO_PORT=7540
ENV TODO_DBFILE=/db/scheduler.db
ENV TODO_PASSWORD=12345

CMD ["./scheduler"]