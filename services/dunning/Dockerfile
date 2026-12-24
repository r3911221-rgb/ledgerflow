FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/dunning-api ./cmd/api && go build -o /out/dunning-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/dunning-api /app/dunning-api
COPY --from=build /out/dunning-migrate /app/dunning-migrate
EXPOSE 8080
ENTRYPOINT ["/app/dunning-api"]
