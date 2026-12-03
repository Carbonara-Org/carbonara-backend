FROM golang:alpine AS builder

WORKDIR /app

# Install necessary build tools
RUN apk add --no-cache make gcc musl-dev

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o carbonara-backend main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Install tzdata, ca-certificates, and postgresql-client for seeding
RUN apk add --no-cache tzdata ca-certificates postgresql-client

# Application timezone. CGO_ENABLED=0 reads /usr/share/zoneinfo;
# without TZ explicitly set, Go silently falls back to UTC.
ENV TZ=Asia/Jakarta

# Copy the binary and necessary directories
COPY --from=builder /app/carbonara-backend .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/seeders ./seeders
COPY --from=builder /app/docs ./docs

# Ensure storage directories exist
RUN mkdir -p storage/uploads storage/default

# Copy entrypoint script
COPY entrypoint.sh .
RUN sed -i 's/\r$//' entrypoint.sh && chmod +x entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["./entrypoint.sh"]
CMD ["./carbonara-backend", "serve"]
