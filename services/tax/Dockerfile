FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/tax-api ./cmd/api && go build -o /out/tax-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/tax-api /app/tax-api
COPY --from=build /out/tax-migrate /app/tax-migrate
EXPOSE 8090
ENTRYPOINT ["/app/tax-api"]
