FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o auction-service ./cmd/

FROM alpine:latest
COPY --from=build /app/auction-service /auction-service
ENTRYPOINT ["/auction-service"]
