FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/notification-api ./cmd/api && go build -o /out/notification-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/notification-api /app/notification-api
COPY --from=build /out/notification-migrate /app/notification-migrate
EXPOSE 8080
ENTRYPOINT ["/app/notification-api"]
