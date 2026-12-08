# syntax=docker/dockerfile:1
FROM node:22-alpine AS web-builder
WORKDIR /src/web
ENV NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    --mount=type=bind,source=docker/npmrc,target=/root/.npmrc \
    npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=web-builder /src/web/dist ./web/dist
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/ringi ./cmd/ringi

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go-builder /out/ringi /ringi
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/ringi"]
