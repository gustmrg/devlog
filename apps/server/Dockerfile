FROM node:24-alpine AS web
WORKDIR /web
COPY apps/web/package*.json ./
RUN npm ci
COPY apps/web ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY apps/server/go.mod apps/server/go.sum ./
RUN go mod download
COPY apps/server ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /devlog .
FROM alpine:3
RUN adduser -D -u 10001 devlog && mkdir /data && chown devlog /data
COPY --from=build /devlog /usr/local/bin/devlog-server
COPY --from=web /web/dist /web
ENV DEVLOG_WEB=/web
USER devlog
ENV DEVLOG_DB=/data/devlog.sqlite
ENTRYPOINT ["devlog-server"]
