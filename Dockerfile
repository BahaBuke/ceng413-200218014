# Build stage: full Go toolchain, never shipped.
FROM golang:1.26-alpine AS build
WORKDIR /src

# Module files first, so the download layer stays cached until dependencies change.
COPY go.mod go.sum ./
RUN go mod download

# Then the source. The binary embeds web/templates and web/static.
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

# Runtime stage: small pinned Alpine with only the binary.
FROM alpine:3.21
# Pick up security fixes for the base packages (ca-certificates, busybox, ...).
RUN apk upgrade --no-cache
COPY --from=build /out/server /server

# Non-root user (nobody-style UID, no shell, no home).
USER 65532
EXPOSE 8080
# The app listens on $PORT (default 8080); this check assumes the default.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/server"]
