FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/webhook-api ./cmd/api && go build -o /out/webhook-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/webhook-api /app/webhook-api
COPY --from=build /out/webhook-migrate /app/webhook-migrate
EXPOSE 8080
ENTRYPOINT ["/app/webhook-api"]
