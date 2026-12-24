# Build stage
FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS builder

WORKDIR /build

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY main.go ./
COPY internal ./internal

# Build the application as a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o palworld-starter .

# Final stage
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

# Install ca-certificates for external Discord API calls, and create an
# unprivileged user (uid/gid 10001). The bundled compose files run the app as
# this user behind a Docker socket proxy. The image itself still defaults to
# root so existing deployments that mount /var/run/docker.sock directly keep
# working; see "Hardened deployment" in the README.
RUN apk --no-cache add ca-certificates 'busybox>=1.38.0-r13' 'busybox-binsh>=1.38.0-r13' 'ssl_client>=1.38.0-r13' &&     addgroup -S -g 10001 app &&     adduser -S -D -H -u 10001 -G app app

WORKDIR /app

# Copy the binary and frontend assets from builder and host
COPY --from=builder /build/palworld-starter .
COPY templates ./templates
COPY static ./static

# Expose port 5000
EXPOSE 5000

# busybox wget ships with alpine; /healthz may run a Docker inspect (5s timeout) when the status cache is stale
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:5000/healthz || exit 1

# Run the application
CMD ["./palworld-starter"]
