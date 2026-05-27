FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o search-service ./cmd/

FROM alpine:latest
COPY --from=build /app/search-service /search-service
ENTRYPOINT ["/search-service"]
