FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN cat internal/repo/store.go
RUN go mod tidy && go build -o user-service ./cmd/

FROM alpine:latest
COPY --from=build /app/user-service /user-service
ENTRYPOINT ["/user-service"]
