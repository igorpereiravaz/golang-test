FROM golang:1.24.5-alpine3.22 AS builder

WORKDIR /app

COPY . .

RUN go mod download && go mod verify
RUN go build -o app main.go

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/config ./config
COPY --from=builder /app/repository ./repository
COPY --from=builder /app/internal ./internal
COPY --from=builder /app/docs ./docs


ENV HTTP_PORT=9000

EXPOSE 9000

CMD ["./app", "http"]