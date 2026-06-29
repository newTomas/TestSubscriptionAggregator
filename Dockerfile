# --- Stage 1: Build the binary ---
FROM golang:1.26-alpine AS builder

RUN addgroup -g 10001 -S appgroup && \
    adduser -u 10001 -S -G appgroup -h /home/appuser appuser

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Compile the application as a statically linked binary
# - CGO_ENABLED=0 removes dynamic library dependencies
# - -ldflags="-s -w" strips debugging symbols to drastically reduce file size
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/app

# --- Stage 2: Create final minimal image ---
FROM scratch

COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

USER 10001:10001

COPY --from=builder /app/main /main

EXPOSE 8080

CMD ["/main"]
