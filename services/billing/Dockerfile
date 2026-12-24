FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/billing-api ./cmd/api && go build -o /out/billing-migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/billing-api /app/billing-api
COPY --from=build /out/billing-migrate /app/billing-migrate
EXPOSE 8080
ENTRYPOINT ["/app/billing-api"]
