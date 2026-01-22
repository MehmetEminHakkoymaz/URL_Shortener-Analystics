# URL Shortener & Analytics

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?style=for-the-badge&logo=docker)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A high-performance URL Shortener and Analytics service built with **Go (Golang)**, following **Clean Architecture** principles. Designed for scalability and maintainability.

## 🚀 Features

- **Short Core Generation**: Efficient Base62 encoding for unique short links.
- **Analytics**: Tracks click counts (extensible for geo/device data).
- **High Performance**: 
  - **Redis Caching**: Sub-millisecond redirect performance.
  - **PostgreSQL**: Durable storage for link data.
- **Architecture**:
  - **Clean Architecture**: Decoupled core logic from frameworks and drivers.
  - **Dependency Injection**: Highly testable components.
- **Observability**: Prometheus metrics exposed at `/metrics`.
- **DevOps**: Dockerized and ready for orchestration with Docker Compose.

## 🛠 Tech Stack

- **Language**: Go 1.21
- **Framework**: Echo v4 (High performance web framework)
- **Database**: PostgreSQL (with GORM)
- **Cache**: Redis
- **Metrics**: Prometheus
- **Containerization**: Docker & Docker Compose
- **CI/CD**: GitHub Actions

## 📂 Project Structure

```bash
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── core/
│   │   ├── domain/      # Business entities
│   │   ├── ports/       # Interfaces (Input/Output ports)
│   │   └── services/    # Business logic implementation
│   ├── adapters/
│   │   ├── handlers/    # HTTP handlers (Echo)
│   │   └── repository/  # DB & Cache implementations
│   └── config/          # Configuration headers
├── pkg/
│   └── base62/          # Shared encoding utility
├── docker-compose.yml   # Infrastructure setup
└── Dockerfile           # App container definition
```

## ⚡ Quick Start

### Prerequisites
- Docker & Docker Compose

### Run with Docker

1. **Clone the repository:**
   ```bash
   git clone https://github.com/YOUR_USERNAME/url-shortener.git
   cd url-shortener
   ```

2. **Start the services:**
   ```bash
   docker-compose up --build
   ```

3. **Access the application:**
   - **Create Short Link**: `POST http://localhost:8080/shorten`
     ```json
     { "url": "https://www.google.com" }
     ```
   - **Metrics**: `http://localhost:9090` (Prometheus)

## 🧪 Testing

Ran automatically via GitHub Actions on push. To run locally:

```bash
go test ./...
```

## 🏗 Architecture Decisions

- **Why Go?**: Go was chosen for its raw performance, concurrency support (Goroutines), and static typing, making it perfect for high-throughput services like a URL redirector.
- **Hexagonal Architecture**: We separated the domain logic (`internal/core`) from infrastructure (`internal/adapters`). This allows us to switch databases (e.g., from Postgres to MongoDB) or web frameworks without touching the business rules.
- **Redis + Postgres**: We use a "Write-Through" or "Cache-Aside" strategy where hot links live in Redis for speed, while Postgres ensures durability.

## License

MIT
