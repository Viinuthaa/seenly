FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seenly ./cmd/server

FROM alpine:3.20
RUN addgroup -S seenly && adduser -S -G seenly seenly && apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/seenly /app/seenly
COPY migrations /app/migrations
ENV MIGRATIONS_DIR=/app/migrations
USER seenly
EXPOSE 8080
ENTRYPOINT ["/app/seenly"]
