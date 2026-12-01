FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /devlog .
FROM alpine:3
RUN adduser -D -u 10001 devlog && mkdir /data && chown devlog /data
COPY --from=build /devlog /usr/local/bin/devlog-server
USER devlog
ENV DEVLOG_DB=/data/devlog.sqlite
ENTRYPOINT ["devlog-server"]
