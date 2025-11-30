# Ganipedia Microservices Infrastructure

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)

Microservices infrastructure built with Go Fiber, featuring JWT authentication, product management, gRPC communication, RabbitMQ messaging, and centralized logging with Loki & Grafana.

## ✨ Features

- 🔐 **JWT Authentication** - Access & refresh tokens
- 📦 **Product Management** - Full CRUD operations
- 🚪 **API Gateway** - Single entry point with rate limiting & CORS
- 📊 **Distributed Logging** - Loki + Grafana monitoring
- 🐰 **Message Queue** - Event-driven with RabbitMQ
- ⚡ **gRPC** - High-performance inter-service communication
- 🗄️ **Multi-Database** - PostgreSQL per service
- 🐳 **Docker Ready** - One-command deployment

## 🛠️ Tech Stack

**Backend:** Go 1.21+, Fiber v2, GORM, gRPC, Protocol Buffers  
**Infrastructure:** Docker, PostgreSQL 15, RabbitMQ, Loki, Grafana  
**Security:** JWT, UUID, Rate Limiting, CORS

## 📁 Project Structure

```
go-infra/
├── auth-service/       # JWT authentication & user management
├── product-service/    # Product catalog with gRPC auth
├── gateway/            # API gateway with rate limiting
├── log-service/        # Centralized logging to Loki
├── docker-compose.yml  # Service orchestration
└── Makefile           # Build automation
```

## 🚀 Quick Start

```bash
# Clone repository
git clone https://github.com/yourusername/go-infra.git
cd go-infra

# Copy environment files (optional - already configured for Docker)
cp auth-service/envs/.env.example auth-service/envs/.env.dev
cp product-service/envs/.env.example product-service/envs/.env.dev
cp gateway/envs/.env.example gateway/envs/.env.dev
cp log-service/envs/.env.example log-service/envs/.env.dev

# Start all services
make up

# View logs
make logs

# Stop services
make down
```

## 🌐 Service URLs

| Service | URL | Credentials |
|---------|-----|-------------|
| **Gateway** | http://localhost:8000 | - |
| **Auth API** | http://localhost:8001 | - |
| **Product API** | http://localhost:8002 | - |
| **Grafana** | http://localhost:3000 | admin / admin |
| **RabbitMQ** | http://localhost:15672 | admin / admin |
| **Auth Swagger** | http://localhost:8001/swagger | - |
| **Product Swagger** | http://localhost:8002/swagger | - |

**Quick commands:**
```bash
make urls              # Show all URLs
make open-grafana      # Open Grafana
make open-rabbitmq     # Open RabbitMQ
make status            # Container status
make rebuild           # Rebuild all
```


## 📊 Monitoring

**Grafana (Loki):** http://localhost:3000 → Explore → Query logs:
```logql
{service="product-service"} |= "level=error"
{service="auth-service"} |= "user.login"
```

**RabbitMQ:** http://localhost:15672 → View queues & message rates

## 🔧 Development

```bash
# Build
make build-all
make docker-build

# Test
make test
make fmt
make vet

# Logs
make logs
make docker-logs-auth
make docker-logs-product

# Proto & Swagger
make proto             # Generate proto files
make swagger           # Generate swagger docs
```

## 📝 License

MIT License - See [LICENSE](LICENSE) file

---

**Built with ❤️ using Go & Cloud-Native technologies**
