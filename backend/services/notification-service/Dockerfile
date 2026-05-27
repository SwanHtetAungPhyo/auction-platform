FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o notification-service ./cmd/

FROM alpine:latest
COPY --from=build /app/notification-service /notification-service
ENTRYPOINT ["/notification-service"]
