FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api

FROM alpine:3.22

WORKDIR /app
RUN adduser -D -H appuser
COPY --from=build /out/api /app/api
COPY migrations /app/migrations
USER appuser
EXPOSE 8080
ENV SERVER_ADDR=:8080
ENV MIGRATIONS_DIR=/app/migrations
CMD ["/app/api"]
