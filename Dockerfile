# Stage 1: Build Frontend
FROM node:22-alpine AS fe-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci --legacy-peer-deps
COPY web/ ./
RUN npm run build

# Stage 2: Build Go Binary (Pure Go, CGO_ENABLED=0)
FROM golang:1.27-alpine AS be-builder
ARG VERSION=dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=fe-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X main.Version=${VERSION}" -o /app/bin/lifetime .

# Stage 3: Minimal Runtime
FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/bin /app/storage
COPY --from=be-builder /app/bin/lifetime /app/bin/lifetime
EXPOSE 3000
VOLUME ["/app/storage"]
CMD ["/app/bin/lifetime"]
