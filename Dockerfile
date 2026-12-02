# Stage 1: Build the static Go binary
FROM --platform=$BUILDPLATFORM golang:alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

ENV GOTOOLCHAIN=auto

WORKDIR /app

# Install ca-certificates and tzdata
RUN apk add --no-cache ca-certificates tzdata

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build statically linked binary (pure Go, CGO disabled)
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-w -s" -o linkding-go .

# Stage 2: Minimal runtime image
FROM alpine:3.21

WORKDIR /app

# Install ca-certificates for HTTPS scraping and tzdata for timezones
RUN apk add --no-cache ca-certificates tzdata && \
    mkdir -p /data && \
    addgroup -g 1000 -S linkding && \
    adduser -u 1000 -S linkding -G linkding && \
    chown -R linkding:linkding /data /app

# Copy binary from builder
COPY --from=builder /app/linkding-go /app/linkding-go

USER linkding

ENV LD_SERVER_HOST=0.0.0.0
ENV LD_SERVER_PORT=9090
ENV LD_DATA_DIR=/data

EXPOSE 9090
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:9090/health || exit 1

ENTRYPOINT ["/app/linkding-go"]

