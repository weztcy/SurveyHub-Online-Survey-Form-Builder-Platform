FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /surveyhub ./cmd/server
FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 surveyhub
WORKDIR /app
COPY --from=build /surveyhub /app/surveyhub
RUN mkdir /app/data && chown surveyhub:surveyhub /app/data
USER surveyhub
ENV ADDR=0.0.0.0:8080 DATA_DIR=/app/data
EXPOSE 8080
ENTRYPOINT ["/app/surveyhub"]
