FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/reconciliation-api ./cmd/api && go build -o /out/reconciliation-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/reconciliation-api /app/reconciliation-api
COPY --from=build /out/reconciliation-migrate /app/reconciliation-migrate
EXPOSE 8080
ENTRYPOINT ["/app/reconciliation-api"]
