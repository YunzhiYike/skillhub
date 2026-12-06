FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/skillhub-server ./apps/server

FROM alpine:3.23
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 skillhub && mkdir /data && chown skillhub:skillhub /data
USER skillhub
WORKDIR /app
COPY --from=build /out/skillhub-server /app/skillhub-server
ENV SKILLHUB_SERVER_ADDR=0.0.0.0:8080 SKILLHUB_SERVER_DATA=/data
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/app/skillhub-server"]
