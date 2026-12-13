#ビルド
FROM golang:1.27 AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /valo-api

#実行
FROM alpine:3
COPY --from=builder /valo-api /valo-api
EXPOSE 8080
CMD ["/valo-api"]