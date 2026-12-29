FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/shop ./cmd/shop

FROM alpine:3.23
LABEL org.opencontainers.image.source="https://github.com/thanoslabs/shop"
RUN addgroup -S shop && adduser -S -G shop shop && mkdir -p /data && chown shop:shop /data
COPY --from=build /out/shop /usr/local/bin/shop
USER shop
ENV PORT=8080 DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/shop"]
