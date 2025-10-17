FROM golang:1.24.2-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o scheduler .

FROM alpine:latest

RUN apk add --no-cache ca-certificates sqlite

WORKDIR /app

COPY --from=builder /app/scheduler .
COPY --from=builder /app/web ./web

EXPOSE ${TODO_PORT}

ENV TODO_PORT=7540
ENV TODO_DBFILE=/db/scheduler.db
ENV TODO_PASSWORD=12345

CMD ["./scheduler"]