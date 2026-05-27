FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o hello-service .

FROM alpine:latest
COPY --from=build /app/hello-service /hello-service
ENTRYPOINT ["/hello-service"]
