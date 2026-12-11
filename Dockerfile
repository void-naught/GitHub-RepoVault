FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/repovault ./cmd/repovault
FROM alpine:3.21
RUN apk add --no-cache ca-certificates git && addgroup -S -g 1000 repovault && adduser -S -u 1000 -G repovault repovault
WORKDIR /app
COPY --from=build /out/repovault /usr/local/bin/repovault
COPY web /app/web
RUN mkdir -p /data && chown -R repovault:repovault /data /app
USER repovault
ENV REPOVAULT_DATA_DIR=/data REPOVAULT_WEB_DIR=/app/web
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/repovault"]
