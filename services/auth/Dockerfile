FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/auth-api ./cmd/api && go build -o /out/auth-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/auth-api /app/auth-api
COPY --from=build /out/auth-migrate /app/auth-migrate
EXPOSE 8080
ENTRYPOINT ["/app/auth-api"]
