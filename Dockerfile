# Stage 1: Build Frontend (native on build host, static output is platform-independent)
FROM --platform=$BUILDPLATFORM node:22-alpine AS fe-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci --legacy-peer-deps
COPY web/ ./
RUN npm run build-only

# Stage 2: Build Go Binary (Pure Go, CGO_ENABLED=0, native cross-compile)
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS be-builder
ARG VERSION=dev
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/storage
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=fe-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w -X main.Version=${VERSION}" -o /app/bin/lifetime .

# Stage 3: Minimal Scratch Runtime (0 OS packages, 0 OS CVEs)
FROM scratch
WORKDIR /app
COPY --from=be-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=be-builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=be-builder /app/storage /app/storage
COPY --from=be-builder /app/bin/lifetime /app/bin/lifetime
EXPOSE 3000
VOLUME ["/app/storage"]
CMD ["/app/bin/lifetime"]
