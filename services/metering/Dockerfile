FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/metering-api ./cmd/api && go build -o /out/metering-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/metering-api /app/metering-api
COPY --from=build /out/metering-migrate /app/metering-migrate
EXPOSE 8080
ENTRYPOINT ["/app/metering-api"]
