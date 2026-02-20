# Addis-Stream

A high-performance telemetry ingestion engine designed to handle massive spikes in data using Go's concurrency primitives.

## 🏗 Architecture
This project follows **Clean Architecture** (Hexagonal Architecture) principles to ensure high maintainability and decoupling of business logic from infrastructure.

- **Domain:** Core entities and repository interfaces.
- **Usecase:** Business logic and Worker Pool implementation.
- **Infrastructure:** Persistence (Console/Postgres) and configuration management.
- **Delivery:** HTTP transport layer.

## ⚡ Technical Highlights
- **High-Throughput Ingestion:** Utilizes a **Worker Pool pattern** with buffered channels to decouple API response time from data persistence.
- **Concurrency Control:** Configurable background workers to manage backpressure.
- **Containerized Deployment:** Fully dockerized environment with multi-stage builds.
- **Clean Architecture:** Standardized folder structure for enterprise-grade scalability.

## 🚀 Getting Started
### Prerequisites
- Docker & Docker Compose
- Go 1.24+

### Installation
1. Clone the repo:
   ```bash
   git clone https://github.com/bereke1t2/addis-stream.git
