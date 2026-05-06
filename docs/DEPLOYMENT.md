# Deployment Guide

## Table of Contents

1. [Development Deployment](#development-deployment)
2. [Docker Deployment](#docker-deployment)
3. [Production Deployment](#production-deployment)
4. [Kubernetes Deployment](#kubernetes-deployment)
5. [Monitoring Setup](#monitoring-setup)
6. [Troubleshooting](#troubleshooting)

---

## Development Deployment

### Prerequisites

- Go 1.25+
- PostgreSQL 17+
- Docker & Docker Compose (optional)

### Quick Start

1. **Setup environment:**

   ```bash
   make setup
   ```

2. **Run locally:**

   ```bash
   make run
   ```

3. **Run with hot reload:**
   ```bash
   make install-tools
   make dev
   ```

### Manual Setup

1. **Start PostgreSQL:**

   ```bash
   docker run -d \
     --name notification-postgres \
     -e POSTGRES_USER=notification \
     -e POSTGRES_PASSWORD=notification \
     -e POSTGRES_DB=notification_system \
     -p 5432:5432 \
     postgres:17-alpine
   ```

2. **Run migrations:**

   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=notification
   export DB_PASSWORD=notification
   export DB_NAME=notification_system

   for file in migrations/*.up.sql; do
     psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f $file
   done
   ```

3. **Configure environment:**

   ```bash
   cp .env.example .env
   # Edit .env with your settings
   ```

4. **Run application:**
   ```bash
   go run cmd/server/main.go
   ```

---

## Docker Deployment

### Using Docker Compose (Recommended for Development)

1. **Start all services:**

   ```bash
   docker compose up -d
   ```

2. **View logs:**

   ```bash
   docker compose logs -f notification-api
   ```

3. **Run migrations:**

   ```bash
   make migrate-up
   ```

4. **Stop services:**
   ```bash
   docker compose down
   ```

### Using Docker Only

1. **Build image:**

   ```bash
   docker build -t notification-system:latest .
   ```

2. **Run container:**
   ```bash
   docker run -d \
     --name notification-api \
     -p 8080:8080 \
     -e DB_HOST=host.docker.internal \
     -e DB_USER=notification \
     -e DB_PASSWORD=notification \
     -e DB_NAME=notification_system \
     -e LOG_LEVEL=info \
     notification-system:latest
   ```

---

## Production Deployment

### Environment Configuration

**Required Environment Variables:**

```bash
# Server
export SERVER_PORT=8080

# Database
export DB_HOST=your-postgres-host
export DB_PORT=5432
export DB_USER=notification_user
export DB_PASSWORD=your-secure-password
export DB_NAME=notification_system
export DB_SSLMODE=require
export DB_MAX_CONNS=50
export DB_MIN_CONNS=10

# Auth
export AUTH_MODE=jwt
export AUTH_JWKS_URL=https://your-auth-server/.well-known/jwks.json
export AUTH_ISSUER=https://your-auth-server/

# Dispatcher
export DISPATCHER_NUM_WORKERS=200
export DISPATCHER_QUEUE_SIZE=20000

# Logging
export LOG_LEVEL=info
export LOG_FORMAT=json
```

### Systemd Service

Create `/etc/systemd/system/notification-system.service`:

```ini
[Unit]
Description=Event Notification System
After=network.target postgresql.service

[Service]
Type=simple
User=notification
WorkingDirectory=/opt/notification-system
EnvironmentFile=/opt/notification-system/.env
ExecStart=/opt/notification-system/bin/server
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/notification-system/logs

[Install]
WantedBy=multi-user.target
```

**Enable and start:**

```bash
sudo systemctl enable notification-system
sudo systemctl start notification-system
sudo systemctl status notification-system
```

### Database Setup

1. **Create database and user:**

   ```sql
   CREATE USER notification_user WITH PASSWORD 'your-secure-password';
   CREATE DATABASE notification_system OWNER notification_user;
   GRANT ALL PRIVILEGES ON DATABASE notification_system TO notification_user;
   ```

2. **Run migrations:**

   ```bash
   psql -h your-postgres-host -U notification_user -d notification_system < migrations/001_create_extensions.up.sql
   psql -h your-postgres-host -U notification_user -d notification_system < migrations/002_create_webhooks.up.sql
   psql -h your-postgres-host -U notification_user -d notification_system < migrations/003_create_events.up.sql
   psql -h your-postgres-host -U notification_user -d notification_system < migrations/004_create_deliveries.up.sql
   ```

3. **Verify tables:**
   ```sql
   \dt
   \di
   ```

### Nginx Reverse Proxy

Create `/etc/nginx/sites-available/notification-system`:

```nginx
upstream notification_backend {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name notifications.yourdomain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name notifications.yourdomain.com;

    ssl_certificate /etc/ssl/certs/your-cert.pem;
    ssl_certificate_key /etc/ssl/private/your-key.pem;

    access_log /var/log/nginx/notification-access.log;
    error_log /var/log/nginx/notification-error.log;

    location / {
        proxy_pass http://notification_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }

    location /health/ {
        proxy_pass http://notification_backend;
        access_log off;
    }

    location /metrics {
        proxy_pass http://notification_backend;
        allow 10.0.0.0/8;  # Allow only internal network
        deny all;
    }
}
```

**Enable site:**

```bash
sudo ln -s /etc/nginx/sites-available/notification-system /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

---

## Kubernetes Deployment

### ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: notification-config
data:
  SERVER_PORT: "8080"
  DB_HOST: "postgres-service"
  DB_PORT: "5432"
  DB_NAME: "notification_system"
  DB_SSLMODE: "require"
  LOG_LEVEL: "info"
  LOG_FORMAT: "json"
  DISPATCHER_NUM_WORKERS: "200"
  DISPATCHER_QUEUE_SIZE: "20000"
```

### Secret

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: notification-secrets
type: Opaque
stringData:
  DB_USER: "notification_user"
  DB_PASSWORD: "your-secure-password"
  AUTH_JWKS_URL: "https://your-auth-server/.well-known/jwks.json"
  AUTH_ISSUER: "https://your-auth-server/"
```

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notification-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: notification-system
  template:
    metadata:
      labels:
        app: notification-system
    spec:
      containers:
        - name: notification-api
          image: your-registry/notification-system:latest
          ports:
            - containerPort: 8080
          envFrom:
            - configMapRef:
                name: notification-config
            - secretRef:
                name: notification-secrets
          livenessProbe:
            httpGet:
              path: /health/live
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 30
          readinessProbe:
            httpGet:
              path: /health/ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
```

### Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: notification-service
spec:
  selector:
    app: notification-system
  ports:
    - protocol: TCP
      port: 80
      targetPort: 8080
  type: ClusterIP
```

### Ingress

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: notification-ingress
  annotations:
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  tls:
    - hosts:
        - notifications.yourdomain.com
      secretName: notification-tls
  rules:
    - host: notifications.yourdomain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: notification-service
                port:
                  number: 80
```

### HorizontalPodAutoscaler

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: notification-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: notification-system
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

---

## Monitoring Setup

### Prometheus Configuration

Add to `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: "notification-system"
    scrape_interval: 15s
    static_configs:
      - targets: ["notification-api:8080"]
    metrics_path: /metrics
```

### Grafana Dashboard

Import dashboard JSON from `docs/grafana-dashboard.json` or create custom panels:

**Key Metrics:**

- HTTP Request Rate
- HTTP Error Rate
- Request Duration (p50, p95, p99)
- Webhook Delivery Success Rate
- Webhook Retry Rate
- Queue Size
- Active Workers
- Database Connection Pool Usage

### Alerting Rules

Example Prometheus alerting rules:

```yaml
groups:
  - name: notification-system
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status="5xx"}[5m]) > 0.05
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"

      - alert: WebhookDeliveryFailure
        expr: rate(webhook_deliveries_total{status="failed"}[5m]) > 0.1
        for: 10m
        labels:
          severity: critical
        annotations:
          summary: "High webhook delivery failure rate"

      - alert: HighQueueSize
        expr: event_delivery_queue_size > 5000
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Event delivery queue is growing"

      - alert: DatabaseDown
        expr: up{job="notification-system"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Notification system is down"
```

---

## Troubleshooting

### Common Issues

**1. Cannot connect to database**

```bash
# Check database connectivity
psql -h $DB_HOST -U $DB_USER -d $DB_NAME

# Check logs
docker compose logs notification-postgres
kubectl logs -l app=notification-system
```

**2. High memory usage**

```bash
# Reduce worker pool size
export DISPATCHER_NUM_WORKERS=50

# Reduce queue size
export DISPATCHER_QUEUE_SIZE=5000

# Check for memory leaks in logs
```

**3. Slow webhook deliveries**

```bash
# Increase worker pool
export DISPATCHER_NUM_WORKERS=200

# Check webhook endpoint response times in deliveries table
psql -c "SELECT webhook_id, AVG(duration_ms), COUNT(*) FROM deliveries GROUP BY webhook_id ORDER BY AVG(duration_ms) DESC LIMIT 10;"
```

**4. Migrations failed**

```bash
# Check current migration status
psql -c "SELECT * FROM schema_migrations;"

# Rollback and retry
make migrate-down
make migrate-up
```

### Logs Analysis

**View application logs:**

```bash
# Docker
docker compose logs -f notification-api

# Kubernetes
kubectl logs -f -l app=notification-system

# Systemd
journalctl -u notification-system -f
```

**Filter for errors:**

```bash
# Docker
docker compose logs notification-api | grep '"level":"error"'

# Kubernetes
kubectl logs -l app=notification-system | jq 'select(.level=="error")'
```

### Performance Tuning

**Database Connection Pool:**

```bash
export DB_MAX_CONNS=50
export DB_MIN_CONNS=10
export DB_MAX_CONN_LIFETIME=1h
export DB_MAX_CONN_IDLE_TIME=10m
```

**Worker Pool:**

```bash
# For high throughput
export DISPATCHER_NUM_WORKERS=200
export DISPATCHER_QUEUE_SIZE=20000

# For low memory
export DISPATCHER_NUM_WORKERS=50
export DISPATCHER_QUEUE_SIZE=5000
```

**HTTP Timeouts:**

```bash
export SERVER_READ_TIMEOUT=30s
export SERVER_WRITE_TIMEOUT=30s
export DISPATCHER_DEFAULT_TIMEOUT=30s
```

---

For additional support, consult the [API Documentation](API.md) or open an issue on GitHub.
