# Stage 1: Build the agent binary.
# Uses golang:1.25-alpine to keep the builder image small.
FROM golang:1.25-alpine AS builder

# Install ca-certificates so the binary can make TLS calls at runtime.
RUN apk --no-cache add ca-certificates git

WORKDIR /app

# Cache go module downloads separately from source code.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build.
COPY . .

ARG VERSION=dev
ARG GOOS=linux
ARG GOARCH=amd64

RUN CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} \
    go build \
    -ldflags="-w -s -X main.version=${VERSION}" \
    -trimpath \
    -o /bin/agent \
    ./cmd/agent

# Stage 2: Minimal runtime image.
# distroless/static-debian12:nonroot — no shell, no package manager, non-root by default.
FROM gcr.io/distroless/static-debian12:nonroot

# Copy TLS root certificates from builder.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary.
COPY --from=builder /bin/agent /agent

# Run as UID 65532 (nonroot) — matches the Helm chart pod security context.
USER 65532:65532

# No exposed ports — agent is outbound-only.
ENTRYPOINT ["/agent"]
