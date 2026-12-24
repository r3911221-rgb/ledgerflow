FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/ledger-api ./cmd/api && go build -o /out/ledger-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/ledger-api /app/ledger-api
COPY --from=build /out/ledger-migrate /app/ledger-migrate
EXPOSE 8080
ENTRYPOINT ["/app/ledger-api"]
