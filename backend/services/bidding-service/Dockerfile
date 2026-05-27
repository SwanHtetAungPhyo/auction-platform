FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o bidding-service ./cmd/

FROM alpine:latest
COPY --from=build /app/bidding-service /bidding-service
ENTRYPOINT ["/bidding-service"]
