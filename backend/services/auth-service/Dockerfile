FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o auth-checker .

FROM alpine:latest
COPY --from=build /app/auth-checker /auth-checker
ENTRYPOINT ["/auth-checker"]
