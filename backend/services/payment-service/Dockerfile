FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o payment-service ./cmd/

FROM alpine:latest
COPY --from=build /app/payment-service /payment-service
ENTRYPOINT ["/payment-service"]
