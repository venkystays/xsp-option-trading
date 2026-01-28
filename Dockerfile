# Simple runtime image using pre-built binary
FROM debian:bookworm-slim

# Install necessary runtime libraries
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libstdc++6 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the pre-built binary from the host
COPY server-linux ./server
RUN chmod +x ./server

COPY static/ static/
COPY templates/ templates/

# Create data directory for SQLite
RUN mkdir -p /data

EXPOSE 8080
CMD ["./server"]
