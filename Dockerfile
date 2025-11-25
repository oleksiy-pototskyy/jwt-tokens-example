# ============================
# 1) Build Go API
# ============================
FROM golang:1.22 AS builder

WORKDIR /app

COPY api/go.mod api/go.sum ./
RUN go mod download

COPY api/*.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# ============================
# 2) Final image with Nginx + API
# ============================
FROM nginx:1.25

# Copy frontend
COPY web /usr/share/nginx/html

# Copy custom nginx config
COPY nginx.conf /etc/nginx/nginx.conf

# Copy Go binary
COPY --from=builder /app/server /usr/local/bin/server

# Start both Nginx and Go API
CMD /usr/local/bin/server & nginx -g 'daemon off;'
