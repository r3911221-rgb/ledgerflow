FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/payments-api ./cmd/api && go build -o /out/payments-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/payments-api /app/payments-api
COPY --from=build /out/payments-migrate /app/payments-migrate
EXPOSE 8080
ENTRYPOINT ["/app/payments-api"]
